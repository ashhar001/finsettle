package keeper

import (
	"context"

	errorsmod "cosmossdk.io/errors"
	"github.com/asharansari/finsettle-chain/x/participant/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k Keeper) FindParticipantByAddress(ctx context.Context, address string) (*types.ParticipantRecord, error) {
	var found *types.ParticipantRecord
	err := k.ParticipantRecord.Walk(ctx, nil, func(_ string, value types.ParticipantRecord) (bool, error) {
		if value.Address == address {
			copy := value
			found = &copy
			return true, nil
		}
		return false, nil
	})
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}
	return found, nil
}

func (k Keeper) IsParticipantActive(ctx context.Context, address string, currency string) error {
	if _, err := k.addressCodec.StringToBytes(address); err != nil {
		return errorsmod.Wrap(sdkerrors.ErrInvalidAddress, "invalid participant address")
	}

	participant, err := k.FindParticipantByAddress(ctx, address)
	if err != nil {
		return err
	}
	if participant == nil {
		return errorsmod.Wrap(sdkerrors.ErrUnauthorized, "address is not registered as a participant")
	}
	if participant.Status != types.ParticipantStatusActive {
		return errorsmod.Wrap(sdkerrors.ErrUnauthorized, "participant is not active")
	}
	if !types.AllowsCurrency(participant.AllowedCurrencies, currency) {
		return errorsmod.Wrap(sdkerrors.ErrUnauthorized, "participant is not allowed for currency")
	}

	return nil
}
