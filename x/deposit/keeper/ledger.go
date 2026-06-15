package keeper

import (
	"context"
	"errors"
	"fmt"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	"github.com/asharansari/finsettle-chain/x/deposit/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k Keeper) GetBalance(ctx context.Context, owner string, currency string) (types.DepositBalance, error) {
	return k.DepositBalance.Get(ctx, types.BalanceID(owner, currency))
}

func (k Keeper) IssueDeposit(ctx context.Context, creator string, owner string, currency string, amount uint64, updatedAt uint64) (types.DepositBalance, error) {
	if err := k.validateLedgerParty(ctx, owner, currency); err != nil {
		return types.DepositBalance{}, err
	}
	if amount == 0 {
		return types.DepositBalance{}, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "amount must be greater than zero")
	}

	balanceID := types.BalanceID(owner, currency)
	balance, err := k.DepositBalance.Get(ctx, balanceID)
	if err != nil {
		if !errors.Is(err, collections.ErrNotFound) {
			return types.DepositBalance{}, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
		}
		balance = types.DepositBalance{
			Creator:   creator,
			BalanceId: balanceID,
			Owner:     owner,
			Currency:  types.NormalizeCurrency(currency),
		}
	}
	balance.Available += amount
	balance.UpdatedAt = updatedAt

	if err := k.DepositBalance.Set(ctx, balance.BalanceId, balance); err != nil {
		return types.DepositBalance{}, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}
	k.emitDepositEvent(ctx, types.EventTypeDepositIssued, balance, amount, "")
	return balance, nil
}

func (k Keeper) RedeemDeposit(ctx context.Context, owner string, currency string, amount uint64, updatedAt uint64) (types.DepositBalance, error) {
	if err := k.validateLedgerParty(ctx, owner, currency); err != nil {
		return types.DepositBalance{}, err
	}
	if amount == 0 {
		return types.DepositBalance{}, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "amount must be greater than zero")
	}

	balance, err := k.GetBalance(ctx, owner, currency)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return types.DepositBalance{}, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "balance does not exist")
		}
		return types.DepositBalance{}, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}
	if balance.Available < amount {
		return types.DepositBalance{}, errorsmod.Wrap(sdkerrors.ErrInsufficientFunds, "insufficient available deposit balance")
	}

	balance.Available -= amount
	balance.UpdatedAt = updatedAt
	if err := k.DepositBalance.Set(ctx, balance.BalanceId, balance); err != nil {
		return types.DepositBalance{}, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}
	k.emitDepositEvent(ctx, types.EventTypeDepositRedeemed, balance, amount, "")
	return balance, nil
}

func (k Keeper) LockFunds(ctx context.Context, owner string, currency string, amount uint64, paymentID string, updatedAt uint64) error {
	if amount == 0 {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "amount must be greater than zero")
	}
	balance, err := k.GetBalance(ctx, owner, currency)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return errorsmod.Wrap(sdkerrors.ErrInsufficientFunds, "deposit balance does not exist")
		}
		return errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}
	if balance.Available < amount {
		return errorsmod.Wrap(sdkerrors.ErrInsufficientFunds, "insufficient available deposit balance")
	}

	balance.Available -= amount
	balance.Locked += amount
	balance.UpdatedAt = updatedAt
	if err := k.DepositBalance.Set(ctx, balance.BalanceId, balance); err != nil {
		return errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}
	k.emitDepositEvent(ctx, types.EventTypeDepositLocked, balance, amount, paymentID)
	return nil
}

func (k Keeper) ReleaseFunds(ctx context.Context, owner string, currency string, amount uint64, paymentID string, updatedAt uint64) error {
	balance, err := k.GetBalance(ctx, owner, currency)
	if err != nil {
		return errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}
	if balance.Locked < amount {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "insufficient locked deposit balance")
	}

	balance.Locked -= amount
	balance.Available += amount
	balance.UpdatedAt = updatedAt
	if err := k.DepositBalance.Set(ctx, balance.BalanceId, balance); err != nil {
		return errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}
	k.emitDepositEvent(ctx, types.EventTypeDepositReleased, balance, amount, paymentID)
	return nil
}

func (k Keeper) SettleLockedFunds(ctx context.Context, sender string, receiver string, currency string, amount uint64, paymentID string, updatedAt uint64) error {
	senderBalance, err := k.GetBalance(ctx, sender, currency)
	if err != nil {
		return errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}
	if senderBalance.Locked < amount {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "insufficient locked deposit balance")
	}

	receiverBalanceID := types.BalanceID(receiver, currency)
	receiverBalance, err := k.DepositBalance.Get(ctx, receiverBalanceID)
	if err != nil {
		if !errors.Is(err, collections.ErrNotFound) {
			return errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
		}
		receiverBalance = types.DepositBalance{
			Creator:   senderBalance.Creator,
			BalanceId: receiverBalanceID,
			Owner:     receiver,
			Currency:  types.NormalizeCurrency(currency),
		}
	}

	senderBalance.Locked -= amount
	senderBalance.UpdatedAt = updatedAt
	receiverBalance.Available += amount
	receiverBalance.UpdatedAt = updatedAt

	if err := k.DepositBalance.Set(ctx, senderBalance.BalanceId, senderBalance); err != nil {
		return errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}
	if err := k.DepositBalance.Set(ctx, receiverBalance.BalanceId, receiverBalance); err != nil {
		return errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	k.emitDepositEvent(ctx, types.EventTypeDepositSettled, senderBalance, amount, paymentID)
	k.emitDepositEvent(ctx, types.EventTypeDepositSettled, receiverBalance, amount, paymentID)
	return nil
}

func (k Keeper) validateLedgerParty(ctx context.Context, owner string, currency string) error {
	if _, err := k.addressCodec.StringToBytes(owner); err != nil {
		return errorsmod.Wrap(sdkerrors.ErrInvalidAddress, "invalid balance owner address")
	}
	currency = types.NormalizeCurrency(currency)
	if currency == "" {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "currency is required")
	}
	if k.complianceKeeper != nil {
		if err := k.complianceKeeper.IsAccountApproved(ctx, owner); err != nil {
			return err
		}
	}
	if k.participantKeeper != nil {
		if err := k.participantKeeper.IsParticipantActive(ctx, owner, currency); err != nil {
			return err
		}
	}
	return nil
}

func (k Keeper) emitDepositEvent(ctx context.Context, eventType string, balance types.DepositBalance, amount uint64, paymentID string) {
	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(
		sdk.NewEvent(
			eventType,
			sdk.NewAttribute(types.AttributeKeyCreator, balance.Creator),
			sdk.NewAttribute(types.AttributeKeyBalanceID, balance.BalanceId),
			sdk.NewAttribute(types.AttributeKeyOwner, balance.Owner),
			sdk.NewAttribute(types.AttributeKeyCurrency, balance.Currency),
			sdk.NewAttribute(types.AttributeKeyAvailable, fmt.Sprintf("%d", balance.Available)),
			sdk.NewAttribute(types.AttributeKeyLocked, fmt.Sprintf("%d", balance.Locked)),
			sdk.NewAttribute(types.AttributeKeyAmount, fmt.Sprintf("%d", amount)),
			sdk.NewAttribute(types.AttributeKeyPaymentID, paymentID),
			sdk.NewAttribute(types.AttributeKeyUpdatedAt, fmt.Sprintf("%d", balance.UpdatedAt)),
		),
	)
}
