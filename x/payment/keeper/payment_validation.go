package keeper

import (
	"context"
	"strings"

	errorsmod "cosmossdk.io/errors"
	"github.com/asharansari/finsettle-chain/x/payment/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k Keeper) validatePaymentParties(ctx context.Context, sender string, receiver string, currency string) error {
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
	if k.participantKeeper != nil {
		if err := k.participantKeeper.IsParticipantActive(ctx, sender, currency); err != nil {
			return err
		}
		if err := k.participantKeeper.IsParticipantActive(ctx, receiver, currency); err != nil {
			return err
		}
	}
	return nil
}

func (k Keeper) validateIdempotency(ctx context.Context, paymentID string, idempotencyKey string) error {
	if strings.TrimSpace(idempotencyKey) == "" {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "idempotencyKey is required")
	}

	err := k.PaymentRecord.Walk(ctx, nil, func(_ string, value types.PaymentRecord) (bool, error) {
		if value.PaymentId != paymentID && value.IdempotencyKey == idempotencyKey {
			return true, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "idempotencyKey already used")
		}
		return false, nil
	})
	if err != nil {
		return err
	}
	return nil
}

func validatePaymentRecord(paymentId string, amount uint64, currency string, status string, instructionID string, endToEndID string, idempotencyKey string, debtorAgent string, creditorAgent string, settlementRail string, createdBy string) error {
	if strings.TrimSpace(paymentId) == "" {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "paymentId is required")
	}
	if amount == 0 {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "amount must be greater than zero")
	}
	if strings.TrimSpace(currency) == "" {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "currency is required")
	}
	if !types.IsValidPaymentStatus(status) {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "status must be CREATED, APPROVED, SETTLED, CANCELLED, or REJECTED")
	}
	if strings.TrimSpace(instructionID) == "" {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "instructionId is required")
	}
	if strings.TrimSpace(endToEndID) == "" {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "endToEndId is required")
	}
	if strings.TrimSpace(idempotencyKey) == "" {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "idempotencyKey is required")
	}
	if strings.TrimSpace(debtorAgent) == "" || strings.TrimSpace(creditorAgent) == "" {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "debtorAgent and creditorAgent are required")
	}
	if strings.TrimSpace(settlementRail) == "" {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "settlementRail is required")
	}
	if strings.TrimSpace(createdBy) == "" {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "createdBy is required")
	}
	return nil
}

func validateMakerChecker(existing types.PaymentRecord, msg *types.MsgUpdatePaymentRecord) error {
	switch msg.Status {
	case types.PaymentStatusApproved:
		if strings.TrimSpace(msg.ApprovedBy) == "" {
			return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "approvedBy is required when approving payment")
		}
		if msg.ApprovedBy == existing.CreatedBy {
			return errorsmod.Wrap(sdkerrors.ErrUnauthorized, "maker cannot approve their own payment")
		}
		if msg.SettledBy != "" {
			return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "settledBy must be empty before settlement")
		}
	case types.PaymentStatusSettled:
		if existing.ApprovedBy == "" {
			return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "payment must be approved before settlement")
		}
		if msg.ApprovedBy != existing.ApprovedBy {
			return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "approvedBy is immutable after approval")
		}
		if strings.TrimSpace(msg.SettledBy) == "" {
			return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "settledBy is required when settling payment")
		}
		if msg.SettledBy == existing.CreatedBy {
			return errorsmod.Wrap(sdkerrors.ErrUnauthorized, "maker cannot settle their own payment")
		}
	case types.PaymentStatusCancelled, types.PaymentStatusRejected:
		if strings.TrimSpace(msg.ApprovedBy) == "" {
			return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "approvedBy is required when cancelling or rejecting payment")
		}
		if msg.ApprovedBy == existing.CreatedBy {
			return errorsmod.Wrap(sdkerrors.ErrUnauthorized, "maker cannot cancel or reject their own payment")
		}
		if msg.SettledBy != "" {
			return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "settledBy can only be set for settled payments")
		}
	}
	return nil
}
