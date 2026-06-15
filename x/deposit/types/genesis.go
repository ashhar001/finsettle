package types

import "fmt"

// DefaultGenesis returns the default genesis state
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params:            DefaultParams(),
		DepositBalanceMap: []DepositBalance{}}
}

// Validate performs basic genesis state validation returning an error upon any
// failure.
func (gs GenesisState) Validate() error {
	depositBalanceIndexMap := make(map[string]struct{})

	for _, elem := range gs.DepositBalanceMap {
		index := fmt.Sprint(elem.BalanceId)
		if _, ok := depositBalanceIndexMap[index]; ok {
			return fmt.Errorf("duplicated index for depositBalance")
		}
		depositBalanceIndexMap[index] = struct{}{}
	}

	return gs.Params.Validate()
}
