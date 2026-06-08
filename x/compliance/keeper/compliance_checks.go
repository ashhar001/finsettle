package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	"github.com/asharansari/finsettle-chain/x/compliance/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k Keeper) IsAccountApproved(ctx context.Context, address string) error {
	account, err := k.ComplianceAccount.Get(ctx, address)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return errorsmod.Wrap(sdkerrors.ErrUnauthorized, "account is not compliance-registered")
		}
		return errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	if account.IsFrozen {
		return errorsmod.Wrap(sdkerrors.ErrUnauthorized, "account is frozen")
	}
	if account.KycStatus != types.KycStatusApproved {
		return errorsmod.Wrap(sdkerrors.ErrUnauthorized, "account is not KYC approved")
	}

	return nil
}
