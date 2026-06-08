package keeper

import (
	"context"

	"github.com/asharansari/finsettle-chain/x/compliance/types"
)

// InitGenesis initializes the module's state from a provided genesis state.
func (k Keeper) InitGenesis(ctx context.Context, genState types.GenesisState) error {
	for _, elem := range genState.ComplianceAccountMap {
		if err := k.ComplianceAccount.Set(ctx, elem.Address, elem); err != nil {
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
	if err := k.ComplianceAccount.Walk(ctx, nil, func(_ string, val types.ComplianceAccount) (stop bool, err error) {
		genesis.ComplianceAccountMap = append(genesis.ComplianceAccountMap, val)
		return false, nil
	}); err != nil {
		return nil, err
	}

	return genesis, nil
}
