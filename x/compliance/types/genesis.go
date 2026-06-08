package types

import "fmt"

// DefaultGenesis returns the default genesis state
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params:               DefaultParams(),
		ComplianceAccountMap: []ComplianceAccount{}}
}

// Validate performs basic genesis state validation returning an error upon any
// failure.
func (gs GenesisState) Validate() error {
	complianceAccountIndexMap := make(map[string]struct{})

	for _, elem := range gs.ComplianceAccountMap {
		index := fmt.Sprint(elem.Address)
		if _, ok := complianceAccountIndexMap[index]; ok {
			return fmt.Errorf("duplicated index for complianceAccount")
		}
		complianceAccountIndexMap[index] = struct{}{}
	}

	return gs.Params.Validate()
}
