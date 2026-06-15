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

func (k msgServer) CreateDepositBalance(ctx context.Context, msg *types.MsgCreateDepositBalance) (*types.MsgCreateDepositBalanceResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid address: %s", err))
	}
	if msg.BalanceId != types.BalanceID(msg.Owner, msg.Currency) {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "balanceId must be owner|currency")
	}
	if msg.Locked != 0 {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "newly issued deposits cannot start locked")
	}

	if _, err := k.IssueDeposit(ctx, msg.Creator, msg.Owner, msg.Currency, msg.Available, msg.UpdatedAt); err != nil {
		return nil, err
	}

	return &types.MsgCreateDepositBalanceResponse{}, nil
}

func (k msgServer) UpdateDepositBalance(ctx context.Context, msg *types.MsgUpdateDepositBalance) (*types.MsgUpdateDepositBalanceResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid signer address: %s", err))
	}

	// Check if the value exists
	val, err := k.DepositBalance.Get(ctx, msg.BalanceId)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, errorsmod.Wrap(sdkerrors.ErrKeyNotFound, "index not set")
		}

		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	// Checks if the msg creator is the same as the current owner
	if msg.Creator != val.Creator {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "incorrect owner")
	}
	if msg.Owner != val.Owner || types.NormalizeCurrency(msg.Currency) != val.Currency {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "owner and currency are immutable")
	}
	if msg.Locked != val.Locked {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "locked funds can only change through payment settlement")
	}
	if msg.Available > val.Available {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "use create-deposit-balance to issue additional deposits")
	}

	redeemAmount := val.Available - msg.Available
	if redeemAmount == 0 {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "redeem amount must be greater than zero")
	}

	if _, err := k.RedeemDeposit(ctx, msg.Owner, msg.Currency, redeemAmount, msg.UpdatedAt); err != nil {
		return nil, err
	}

	return &types.MsgUpdateDepositBalanceResponse{}, nil
}

func (k msgServer) DeleteDepositBalance(ctx context.Context, msg *types.MsgDeleteDepositBalance) (*types.MsgDeleteDepositBalanceResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid signer address: %s", err))
	}

	// Check if the value exists
	val, err := k.DepositBalance.Get(ctx, msg.BalanceId)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, errorsmod.Wrap(sdkerrors.ErrKeyNotFound, "index not set")
		}

		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	// Checks if the msg creator is the same as the current owner
	if msg.Creator != val.Creator {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "incorrect owner")
	}

	if err := k.DepositBalance.Remove(ctx, msg.BalanceId); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to remove depositBalance")
	}

	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(
		sdk.NewEvent(
			types.EventTypeDepositDeleted,
			sdk.NewAttribute(types.AttributeKeyCreator, val.Creator),
			sdk.NewAttribute(types.AttributeKeyBalanceID, val.BalanceId),
			sdk.NewAttribute(types.AttributeKeyOwner, val.Owner),
			sdk.NewAttribute(types.AttributeKeyCurrency, val.Currency),
		),
	)

	return &types.MsgDeleteDepositBalanceResponse{}, nil
}
