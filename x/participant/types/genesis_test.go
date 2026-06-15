package types_test

import (
	"testing"

	"github.com/asharansari/finsettle-chain/x/participant/types"
	"github.com/stretchr/testify/require"
)

func TestGenesisState_Validate(t *testing.T) {
	tests := []struct {
		desc     string
		genState *types.GenesisState
		valid    bool
	}{
		{
			desc:     "default is valid",
			genState: types.DefaultGenesis(),
			valid:    true,
		},
		{
			desc:     "valid genesis state",
			genState: &types.GenesisState{ParticipantRecordMap: []types.ParticipantRecord{{ParticipantId: "0"}, {ParticipantId: "1"}}},
			valid:    true,
		}, {
			desc: "duplicated participantRecord",
			genState: &types.GenesisState{
				ParticipantRecordMap: []types.ParticipantRecord{
					{
						ParticipantId: "0",
					},
					{
						ParticipantId: "0",
					},
				},
			},
			valid: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			err := tc.genState.Validate()
			if tc.valid {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}
