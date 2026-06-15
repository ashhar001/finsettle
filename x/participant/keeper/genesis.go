package keeper

import (
	"context"

	"github.com/asharansari/finsettle-chain/x/participant/types"
)

// InitGenesis initializes the module's state from a provided genesis state.
func (k Keeper) InitGenesis(ctx context.Context, genState types.GenesisState) error {
	for _, elem := range genState.ParticipantRecordMap {
		if err := k.ParticipantRecord.Set(ctx, elem.ParticipantId, elem); err != nil {
			return err
		}
	}

	return k.Params.Set(ctx, genState.Params)
}

// ExportGenesis returns the module's exported genesis.
func (k Keeper) ExportGenesis(ctx context.Context) (*types.GenesisState, error) {
	var err error

	genesis := types.DefaultGenesis()
	genesis.Params, err = k.Params.Get(ctx)
	if err != nil {
		return nil, err
	}
	if err := k.ParticipantRecord.Walk(ctx, nil, func(_ string, val types.ParticipantRecord) (stop bool, err error) {
		genesis.ParticipantRecordMap = append(genesis.ParticipantRecordMap, val)
		return false, nil
	}); err != nil {
		return nil, err
	}

	return genesis, nil
}
