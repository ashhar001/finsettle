package keeper

import (
	"context"

	errorsmod "cosmossdk.io/errors"
	"github.com/asharansari/finsettle-chain/x/payment/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k Keeper) validatePaymentParties(ctx context.Context, sender string, receiver string) error {
	if _, err := k.addressCodec.StringToBytes(sender); err != nil {
		return errorsmod.Wrap(sdkerrors.ErrInvalidAddress, "invalid sender address")
	}
	if _, err := k.addressCodec.StringToBytes(receiver); err != nil {
		return errorsmod.Wrap(sdkerrors.ErrInvalidAddress, "invalid receiver address")
	}
	if k.complianceKeeper == nil {
		return errorsmod.Wrap(sdkerrors.ErrLogic, "compliance keeper is not configured")
	}
	if err := k.complianceKeeper.IsAccountApproved(ctx, sender); err != nil {
		return err
	}
	if err := k.complianceKeeper.IsAccountApproved(ctx, receiver); err != nil {
		return err
	}
	return nil
}

func validatePaymentRecord(paymentId string, amount uint64, currency string, status string) error {
	if paymentId == "" {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "paymentId is required")
	}
	if amount == 0 {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "amount must be greater than zero")
	}
	if currency == "" {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "currency is required")
	}
	if !types.IsValidPaymentStatus(status) {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "status must be CREATED, APPROVED, SETTLED, CANCELLED, or REJECTED")
	}
	return nil
}
