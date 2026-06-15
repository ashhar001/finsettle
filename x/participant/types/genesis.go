package types

import "fmt"

// DefaultGenesis returns the default genesis state
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params:               DefaultParams(),
		ParticipantRecordMap: []ParticipantRecord{}}
}

// Validate performs basic genesis state validation returning an error upon any
// failure.
func (gs GenesisState) Validate() error {
	participantRecordIndexMap := make(map[string]struct{})

	for _, elem := range gs.ParticipantRecordMap {
		index := fmt.Sprint(elem.ParticipantId)
		if _, ok := participantRecordIndexMap[index]; ok {
			return fmt.Errorf("duplicated index for participantRecord")
		}
		participantRecordIndexMap[index] = struct{}{}
	}

	return gs.Params.Validate()
}
