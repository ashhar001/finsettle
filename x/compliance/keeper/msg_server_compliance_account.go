package keeper

import (
	"context"
	"errors"
	"fmt"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	"github.com/asharansari/finsettle-chain/x/compliance/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) CreateComplianceAccount(ctx context.Context, msg *types.MsgCreateComplianceAccount) (*types.MsgCreateComplianceAccountResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid address: %s", err))
	}
	if _, err := k.addressCodec.StringToBytes(msg.Address); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid compliance account address: %s", err))
	}
	if !types.IsValidKycStatus(msg.KycStatus) {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "kycStatus must be PENDING, APPROVED, or REJECTED")
	}
	if !types.IsValidRiskTier(msg.RiskTier) {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "riskTier must be LOW, MEDIUM, or HIGH")
	}

	// Check if the value already exists
	ok, err := k.ComplianceAccount.Has(ctx, msg.Address)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	} else if ok {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "index already set")
	}

	var complianceAccount = types.ComplianceAccount{
		Creator:   msg.Creator,
		Address:   msg.Address,
		KycStatus: msg.KycStatus,
		RiskTier:  msg.RiskTier,
		IsFrozen:  msg.IsFrozen,
		UpdatedAt: msg.UpdatedAt,
	}

	if err := k.ComplianceAccount.Set(ctx, complianceAccount.Address, complianceAccount); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(
		sdk.NewEvent(
			types.EventTypeComplianceAccountCreated,
			sdk.NewAttribute(types.AttributeKeyCreator, msg.Creator),
			sdk.NewAttribute(types.AttributeKeyAddress, msg.Address),
			sdk.NewAttribute(types.AttributeKeyKycStatus, msg.KycStatus),
			sdk.NewAttribute(types.AttributeKeyRiskTier, msg.RiskTier),
			sdk.NewAttribute(types.AttributeKeyIsFrozen, fmt.Sprintf("%t", msg.IsFrozen)),
			sdk.NewAttribute(types.AttributeKeyUpdatedAt, fmt.Sprintf("%d", msg.UpdatedAt)),
		),
	)

	return &types.MsgCreateComplianceAccountResponse{}, nil
}

func (k msgServer) UpdateComplianceAccount(ctx context.Context, msg *types.MsgUpdateComplianceAccount) (*types.MsgUpdateComplianceAccountResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid signer address: %s", err))
	}
	if _, err := k.addressCodec.StringToBytes(msg.Address); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid compliance account address: %s", err))
	}
	if !types.IsValidKycStatus(msg.KycStatus) {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "kycStatus must be PENDING, APPROVED, or REJECTED")
	}
	if !types.IsValidRiskTier(msg.RiskTier) {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "riskTier must be LOW, MEDIUM, or HIGH")
	}

	// Check if the value exists
	val, err := k.ComplianceAccount.Get(ctx, msg.Address)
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

	var complianceAccount = types.ComplianceAccount{
		Creator:   msg.Creator,
		Address:   msg.Address,
		KycStatus: msg.KycStatus,
		RiskTier:  msg.RiskTier,
		IsFrozen:  msg.IsFrozen,
		UpdatedAt: msg.UpdatedAt,
	}

	if err := k.ComplianceAccount.Set(ctx, complianceAccount.Address, complianceAccount); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to update complianceAccount")
	}

	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(
		sdk.NewEvent(
			types.EventTypeComplianceAccountUpdated,
			sdk.NewAttribute(types.AttributeKeyCreator, msg.Creator),
			sdk.NewAttribute(types.AttributeKeyAddress, msg.Address),
			sdk.NewAttribute(types.AttributeKeyKycStatus, msg.KycStatus),
			sdk.NewAttribute(types.AttributeKeyRiskTier, msg.RiskTier),
			sdk.NewAttribute(types.AttributeKeyIsFrozen, fmt.Sprintf("%t", msg.IsFrozen)),
			sdk.NewAttribute(types.AttributeKeyUpdatedAt, fmt.Sprintf("%d", msg.UpdatedAt)),
		),
	)

	return &types.MsgUpdateComplianceAccountResponse{}, nil
}

func (k msgServer) DeleteComplianceAccount(ctx context.Context, msg *types.MsgDeleteComplianceAccount) (*types.MsgDeleteComplianceAccountResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid signer address: %s", err))
	}

	// Check if the value exists
	val, err := k.ComplianceAccount.Get(ctx, msg.Address)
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

	if err := k.ComplianceAccount.Remove(ctx, msg.Address); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to remove complianceAccount")
	}

	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(
		sdk.NewEvent(
			types.EventTypeComplianceAccountDeleted,
			sdk.NewAttribute(types.AttributeKeyCreator, msg.Creator),
			sdk.NewAttribute(types.AttributeKeyAddress, msg.Address),
		),
	)

	return &types.MsgDeleteComplianceAccountResponse{}, nil
}
