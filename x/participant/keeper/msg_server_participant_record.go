package keeper

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	"github.com/asharansari/finsettle-chain/x/participant/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) CreateParticipantRecord(ctx context.Context, msg *types.MsgCreateParticipantRecord) (*types.MsgCreateParticipantRecordResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid address: %s", err))
	}
	if err := k.validateParticipantRecord(ctx, msg.ParticipantId, msg.LegalName, msg.Address, msg.Role, msg.Status, msg.AllowedCurrencies, msg.Jurisdiction, false); err != nil {
		return nil, err
	}

	// Check if the value already exists
	ok, err := k.ParticipantRecord.Has(ctx, msg.ParticipantId)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	} else if ok {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "index already set")
	}

	var participantRecord = types.ParticipantRecord{
		Creator:           msg.Creator,
		ParticipantId:     msg.ParticipantId,
		LegalName:         strings.TrimSpace(msg.LegalName),
		Address:           msg.Address,
		Role:              strings.ToUpper(strings.TrimSpace(msg.Role)),
		Status:            strings.ToUpper(strings.TrimSpace(msg.Status)),
		AllowedCurrencies: types.NormalizeCSV(msg.AllowedCurrencies),
		Jurisdiction:      strings.ToUpper(strings.TrimSpace(msg.Jurisdiction)),
		CreatedAt:         msg.CreatedAt,
		UpdatedAt:         msg.UpdatedAt,
	}

	if err := k.ParticipantRecord.Set(ctx, participantRecord.ParticipantId, participantRecord); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	k.emitParticipantEvent(ctx, types.EventTypeParticipantRegistered, participantRecord)

	return &types.MsgCreateParticipantRecordResponse{}, nil
}

func (k msgServer) UpdateParticipantRecord(ctx context.Context, msg *types.MsgUpdateParticipantRecord) (*types.MsgUpdateParticipantRecordResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid signer address: %s", err))
	}
	if err := k.validateParticipantRecord(ctx, msg.ParticipantId, msg.LegalName, msg.Address, msg.Role, msg.Status, msg.AllowedCurrencies, msg.Jurisdiction, true); err != nil {
		return nil, err
	}

	// Check if the value exists
	val, err := k.ParticipantRecord.Get(ctx, msg.ParticipantId)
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

	var participantRecord = types.ParticipantRecord{
		Creator:           msg.Creator,
		ParticipantId:     msg.ParticipantId,
		LegalName:         strings.TrimSpace(msg.LegalName),
		Address:           msg.Address,
		Role:              strings.ToUpper(strings.TrimSpace(msg.Role)),
		Status:            strings.ToUpper(strings.TrimSpace(msg.Status)),
		AllowedCurrencies: types.NormalizeCSV(msg.AllowedCurrencies),
		Jurisdiction:      strings.ToUpper(strings.TrimSpace(msg.Jurisdiction)),
		CreatedAt:         msg.CreatedAt,
		UpdatedAt:         msg.UpdatedAt,
	}

	if err := k.ParticipantRecord.Set(ctx, participantRecord.ParticipantId, participantRecord); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to update participantRecord")
	}

	eventType := types.EventTypeParticipantUpdated
	if participantRecord.Status == types.ParticipantStatusSuspended {
		eventType = types.EventTypeParticipantSuspended
	}
	k.emitParticipantEvent(ctx, eventType, participantRecord)

	return &types.MsgUpdateParticipantRecordResponse{}, nil
}

func (k msgServer) DeleteParticipantRecord(ctx context.Context, msg *types.MsgDeleteParticipantRecord) (*types.MsgDeleteParticipantRecordResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid signer address: %s", err))
	}

	// Check if the value exists
	val, err := k.ParticipantRecord.Get(ctx, msg.ParticipantId)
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

	if err := k.ParticipantRecord.Remove(ctx, msg.ParticipantId); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to remove participantRecord")
	}

	k.emitParticipantEvent(ctx, types.EventTypeParticipantDeleted, val)

	return &types.MsgDeleteParticipantRecordResponse{}, nil
}

func (k msgServer) validateParticipantRecord(ctx context.Context, participantID, legalName, participantAddress, role, status, allowedCurrencies, jurisdiction string, updating bool) error {
	if strings.TrimSpace(participantID) == "" {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "participantId is required")
	}
	if strings.TrimSpace(legalName) == "" {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "legalName is required")
	}
	if _, err := k.addressCodec.StringToBytes(participantAddress); err != nil {
		return errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid participant address: %s", err))
	}
	if !types.IsValidParticipantRole(role) {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "role must be BANK, FINTECH, REGULATOR, or OPERATOR")
	}
	if !types.IsValidParticipantStatus(status) {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "status must be ACTIVE, SUSPENDED, or PENDING")
	}
	if types.NormalizeCSV(allowedCurrencies) == "" {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "allowedCurrencies is required")
	}
	if strings.TrimSpace(jurisdiction) == "" {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "jurisdiction is required")
	}
	if !updating {
		existing, err := k.FindParticipantByAddress(ctx, participantAddress)
		if err != nil {
			return err
		}
		if existing != nil {
			return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "address is already registered to a participant")
		}
	}
	return nil
}

func (k msgServer) emitParticipantEvent(ctx context.Context, eventType string, participant types.ParticipantRecord) {
	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(
		sdk.NewEvent(
			eventType,
			sdk.NewAttribute(types.AttributeKeyCreator, participant.Creator),
			sdk.NewAttribute(types.AttributeKeyParticipantID, participant.ParticipantId),
			sdk.NewAttribute(types.AttributeKeyLegalName, participant.LegalName),
			sdk.NewAttribute(types.AttributeKeyAddress, participant.Address),
			sdk.NewAttribute(types.AttributeKeyRole, participant.Role),
			sdk.NewAttribute(types.AttributeKeyStatus, participant.Status),
			sdk.NewAttribute(types.AttributeKeyAllowedCurrencies, participant.AllowedCurrencies),
			sdk.NewAttribute(types.AttributeKeyJurisdiction, participant.Jurisdiction),
			sdk.NewAttribute(types.AttributeKeyCreatedAt, fmt.Sprintf("%d", participant.CreatedAt)),
			sdk.NewAttribute(types.AttributeKeyUpdatedAt, fmt.Sprintf("%d", participant.UpdatedAt)),
		),
	)
}
