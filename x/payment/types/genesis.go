package types

import "fmt"

// DefaultGenesis returns the default genesis state
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params:           DefaultParams(),
		PaymentRecordMap: []PaymentRecord{}}
}

// Validate performs basic genesis state validation returning an error upon any
// failure.
func (gs GenesisState) Validate() error {
	paymentRecordIndexMap := make(map[string]struct{})

	for _, elem := range gs.PaymentRecordMap {
		index := fmt.Sprint(elem.PaymentId)
		if _, ok := paymentRecordIndexMap[index]; ok {
			return fmt.Errorf("duplicated index for paymentRecord")
		}
		paymentRecordIndexMap[index] = struct{}{}
	}

	return gs.Params.Validate()
}
