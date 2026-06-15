package keeper

import (
	"context"
	"errors"
	"fmt"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	"github.com/asharansari/finsettle-chain/x/payment/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) CreatePaymentRecord(ctx context.Context, msg *types.MsgCreatePaymentRecord) (*types.MsgCreatePaymentRecordResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid address: %s", err))
	}
	if err := validatePaymentRecord(msg.PaymentId, msg.Amount, msg.Currency, msg.Status, msg.InstructionId, msg.EndToEndId, msg.IdempotencyKey, msg.DebtorAgent, msg.CreditorAgent, msg.SettlementRail, msg.CreatedBy); err != nil {
		return nil, err
	}
	if msg.Status != types.PaymentStatusCreated {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "new payment must start in CREATED status")
	}
	if msg.SettledAt != 0 {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "settledAt must be zero for a new payment")
	}
	if msg.ApprovedBy != "" || msg.SettledBy != "" {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "approvedBy and settledBy must be empty for a new payment")
	}
	if err := k.validatePaymentParties(ctx, msg.Sender, msg.Receiver, msg.Currency); err != nil {
		return nil, err
	}
	if err := k.validateIdempotency(ctx, msg.PaymentId, msg.IdempotencyKey); err != nil {
		return nil, err
	}

	// Check if the value already exists
	ok, err := k.PaymentRecord.Has(ctx, msg.PaymentId)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	} else if ok {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "index already set")
	}
	if k.depositKeeper == nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "deposit keeper is not configured")
	}
	if err := k.depositKeeper.LockFunds(ctx, msg.Sender, msg.Currency, msg.Amount, msg.PaymentId, msg.CreatedAt); err != nil {
		return nil, err
	}

	var paymentRecord = types.PaymentRecord{
		Creator:           msg.Creator,
		PaymentId:         msg.PaymentId,
		Sender:            msg.Sender,
		Receiver:          msg.Receiver,
		Amount:            msg.Amount,
		Currency:          msg.Currency,
		Status:            msg.Status,
		MetadataHash:      msg.MetadataHash,
		CreatedAt:         msg.CreatedAt,
		SettledAt:         msg.SettledAt,
		InstructionId:     msg.InstructionId,
		EndToEndId:        msg.EndToEndId,
		ClientReferenceId: msg.ClientReferenceId,
		IdempotencyKey:    msg.IdempotencyKey,
		DebtorAgent:       msg.DebtorAgent,
		CreditorAgent:     msg.CreditorAgent,
		SettlementRail:    msg.SettlementRail,
		CreatedBy:         msg.CreatedBy,
		ApprovedBy:        msg.ApprovedBy,
		SettledBy:         msg.SettledBy,
	}

	if err := k.PaymentRecord.Set(ctx, paymentRecord.PaymentId, paymentRecord); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(
		sdk.NewEvent(
			types.EventTypePaymentCreated,
			sdk.NewAttribute(types.AttributeKeyCreator, msg.Creator),
			sdk.NewAttribute(types.AttributeKeyPaymentID, msg.PaymentId),
			sdk.NewAttribute(types.AttributeKeySender, msg.Sender),
			sdk.NewAttribute(types.AttributeKeyReceiver, msg.Receiver),
			sdk.NewAttribute(types.AttributeKeyAmount, fmt.Sprintf("%d", msg.Amount)),
			sdk.NewAttribute(types.AttributeKeyCurrency, msg.Currency),
			sdk.NewAttribute(types.AttributeKeyStatus, msg.Status),
			sdk.NewAttribute(types.AttributeKeyMetadataHash, msg.MetadataHash),
			sdk.NewAttribute(types.AttributeKeyCreatedAt, fmt.Sprintf("%d", msg.CreatedAt)),
			sdk.NewAttribute(types.AttributeKeySettledAt, fmt.Sprintf("%d", msg.SettledAt)),
			sdk.NewAttribute(types.AttributeKeyInstructionID, msg.InstructionId),
			sdk.NewAttribute(types.AttributeKeyEndToEndID, msg.EndToEndId),
			sdk.NewAttribute(types.AttributeKeyClientRefID, msg.ClientReferenceId),
			sdk.NewAttribute(types.AttributeKeyIdempotencyKey, msg.IdempotencyKey),
			sdk.NewAttribute(types.AttributeKeyDebtorAgent, msg.DebtorAgent),
			sdk.NewAttribute(types.AttributeKeyCreditorAgent, msg.CreditorAgent),
			sdk.NewAttribute(types.AttributeKeySettlementRail, msg.SettlementRail),
			sdk.NewAttribute(types.AttributeKeyCreatedBy, msg.CreatedBy),
			sdk.NewAttribute(types.AttributeKeyApprovedBy, msg.ApprovedBy),
			sdk.NewAttribute(types.AttributeKeySettledBy, msg.SettledBy),
		),
	)

	return &types.MsgCreatePaymentRecordResponse{}, nil
}

func (k msgServer) UpdatePaymentRecord(ctx context.Context, msg *types.MsgUpdatePaymentRecord) (*types.MsgUpdatePaymentRecordResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid signer address: %s", err))
	}
	if err := validatePaymentRecord(msg.PaymentId, msg.Amount, msg.Currency, msg.Status, msg.InstructionId, msg.EndToEndId, msg.IdempotencyKey, msg.DebtorAgent, msg.CreditorAgent, msg.SettlementRail, msg.CreatedBy); err != nil {
		return nil, err
	}

	// Check if the value exists
	val, err := k.PaymentRecord.Get(ctx, msg.PaymentId)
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
	if err := k.validatePaymentParties(ctx, msg.Sender, msg.Receiver, msg.Currency); err != nil {
		return nil, err
	}
	if err := k.validateIdempotency(ctx, msg.PaymentId, msg.IdempotencyKey); err != nil {
		return nil, err
	}
	if msg.Sender != val.Sender || msg.Receiver != val.Receiver || msg.Amount != val.Amount || msg.Currency != val.Currency || msg.MetadataHash != val.MetadataHash || msg.CreatedAt != val.CreatedAt || msg.CreatedBy != val.CreatedBy {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "sender, receiver, amount, currency, metadataHash, createdAt, and createdBy are immutable")
	}
	if msg.InstructionId != val.InstructionId || msg.EndToEndId != val.EndToEndId || msg.ClientReferenceId != val.ClientReferenceId || msg.IdempotencyKey != val.IdempotencyKey || msg.DebtorAgent != val.DebtorAgent || msg.CreditorAgent != val.CreditorAgent || msg.SettlementRail != val.SettlementRail {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "payment instruction identifiers and agents are immutable")
	}
	if err := validateMakerChecker(val, msg); err != nil {
		return nil, err
	}
	if !types.IsValidPaymentStatusTransition(val.Status, msg.Status) {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "invalid payment status transition")
	}
	if msg.Status == types.PaymentStatusSettled && msg.SettledAt == 0 {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "settledAt is required when settling payment")
	}
	if msg.Status != types.PaymentStatusSettled && msg.SettledAt != 0 {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "settledAt can only be set for SETTLED status")
	}
	if k.depositKeeper == nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "deposit keeper is not configured")
	}
	switch msg.Status {
	case types.PaymentStatusSettled:
		if err := k.depositKeeper.SettleLockedFunds(ctx, msg.Sender, msg.Receiver, msg.Currency, msg.Amount, msg.PaymentId, msg.SettledAt); err != nil {
			return nil, err
		}
	case types.PaymentStatusCancelled, types.PaymentStatusRejected:
		if err := k.depositKeeper.ReleaseFunds(ctx, msg.Sender, msg.Currency, msg.Amount, msg.PaymentId, msg.CreatedAt); err != nil {
			return nil, err
		}
	}

	var paymentRecord = types.PaymentRecord{
		Creator:           msg.Creator,
		PaymentId:         msg.PaymentId,
		Sender:            msg.Sender,
		Receiver:          msg.Receiver,
		Amount:            msg.Amount,
		Currency:          msg.Currency,
		Status:            msg.Status,
		MetadataHash:      msg.MetadataHash,
		CreatedAt:         msg.CreatedAt,
		SettledAt:         msg.SettledAt,
		InstructionId:     msg.InstructionId,
		EndToEndId:        msg.EndToEndId,
		ClientReferenceId: msg.ClientReferenceId,
		IdempotencyKey:    msg.IdempotencyKey,
		DebtorAgent:       msg.DebtorAgent,
		CreditorAgent:     msg.CreditorAgent,
		SettlementRail:    msg.SettlementRail,
		CreatedBy:         msg.CreatedBy,
		ApprovedBy:        msg.ApprovedBy,
		SettledBy:         msg.SettledBy,
	}

	if err := k.PaymentRecord.Set(ctx, paymentRecord.PaymentId, paymentRecord); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to update paymentRecord")
	}

	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(
		sdk.NewEvent(
			types.EventTypePaymentUpdated,
			sdk.NewAttribute(types.AttributeKeyCreator, msg.Creator),
			sdk.NewAttribute(types.AttributeKeyPaymentID, msg.PaymentId),
			sdk.NewAttribute(types.AttributeKeySender, msg.Sender),
			sdk.NewAttribute(types.AttributeKeyReceiver, msg.Receiver),
			sdk.NewAttribute(types.AttributeKeyAmount, fmt.Sprintf("%d", msg.Amount)),
			sdk.NewAttribute(types.AttributeKeyCurrency, msg.Currency),
			sdk.NewAttribute(types.AttributeKeyPreviousStatus, val.Status),
			sdk.NewAttribute(types.AttributeKeyStatus, msg.Status),
			sdk.NewAttribute(types.AttributeKeyMetadataHash, msg.MetadataHash),
			sdk.NewAttribute(types.AttributeKeyCreatedAt, fmt.Sprintf("%d", msg.CreatedAt)),
			sdk.NewAttribute(types.AttributeKeySettledAt, fmt.Sprintf("%d", msg.SettledAt)),
			sdk.NewAttribute(types.AttributeKeyInstructionID, msg.InstructionId),
			sdk.NewAttribute(types.AttributeKeyEndToEndID, msg.EndToEndId),
			sdk.NewAttribute(types.AttributeKeyClientRefID, msg.ClientReferenceId),
			sdk.NewAttribute(types.AttributeKeyIdempotencyKey, msg.IdempotencyKey),
			sdk.NewAttribute(types.AttributeKeyDebtorAgent, msg.DebtorAgent),
			sdk.NewAttribute(types.AttributeKeyCreditorAgent, msg.CreditorAgent),
			sdk.NewAttribute(types.AttributeKeySettlementRail, msg.SettlementRail),
			sdk.NewAttribute(types.AttributeKeyCreatedBy, msg.CreatedBy),
			sdk.NewAttribute(types.AttributeKeyApprovedBy, msg.ApprovedBy),
			sdk.NewAttribute(types.AttributeKeySettledBy, msg.SettledBy),
		),
	)

	return &types.MsgUpdatePaymentRecordResponse{}, nil
}

func (k msgServer) DeletePaymentRecord(ctx context.Context, msg *types.MsgDeletePaymentRecord) (*types.MsgDeletePaymentRecordResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid signer address: %s", err))
	}

	// Check if the value exists
	val, err := k.PaymentRecord.Get(ctx, msg.PaymentId)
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

	if err := k.PaymentRecord.Remove(ctx, msg.PaymentId); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to remove paymentRecord")
	}

	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(
		sdk.NewEvent(
			types.EventTypePaymentDeleted,
			sdk.NewAttribute(types.AttributeKeyCreator, msg.Creator),
			sdk.NewAttribute(types.AttributeKeyPaymentID, msg.PaymentId),
			sdk.NewAttribute(types.AttributeKeyStatus, val.Status),
		),
	)

	return &types.MsgDeletePaymentRecordResponse{}, nil
}
