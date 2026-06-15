package participant

import (
	"math/rand"

	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"

	"github.com/asharansari/finsettle-chain/testutil/sample"
	participantsimulation "github.com/asharansari/finsettle-chain/x/participant/simulation"
	"github.com/asharansari/finsettle-chain/x/participant/types"
)

// GenerateGenesisState creates a randomized GenState of the module.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	accs := make([]string, len(simState.Accounts))
	for i, acc := range simState.Accounts {
		accs[i] = acc.Address.String()
	}
	participantGenesis := types.GenesisState{
		Params: types.DefaultParams(),
		ParticipantRecordMap: []types.ParticipantRecord{{Creator: sample.AccAddress(),
			ParticipantId: "0",
		}, {Creator: sample.AccAddress(),
			ParticipantId: "1",
		}}}
	simState.GenState[types.ModuleName] = simState.Cdc.MustMarshalJSON(&participantGenesis)
}

// RegisterStoreDecoder registers a decoder.
func (am AppModule) RegisterStoreDecoder(_ simtypes.StoreDecoderRegistry) {}

// WeightedOperations returns the all the gov module operations with their respective weights.
func (am AppModule) WeightedOperations(simState module.SimulationState) []simtypes.WeightedOperation {
	operations := make([]simtypes.WeightedOperation, 0)
	const (
		opWeightMsgCreateParticipantRecord          = "op_weight_msg_participant"
		defaultWeightMsgCreateParticipantRecord int = 100
	)

	var weightMsgCreateParticipantRecord int
	simState.AppParams.GetOrGenerate(opWeightMsgCreateParticipantRecord, &weightMsgCreateParticipantRecord, nil,
		func(_ *rand.Rand) {
			weightMsgCreateParticipantRecord = defaultWeightMsgCreateParticipantRecord
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgCreateParticipantRecord,
		participantsimulation.SimulateMsgCreateParticipantRecord(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgUpdateParticipantRecord          = "op_weight_msg_participant"
		defaultWeightMsgUpdateParticipantRecord int = 100
	)

	var weightMsgUpdateParticipantRecord int
	simState.AppParams.GetOrGenerate(opWeightMsgUpdateParticipantRecord, &weightMsgUpdateParticipantRecord, nil,
		func(_ *rand.Rand) {
			weightMsgUpdateParticipantRecord = defaultWeightMsgUpdateParticipantRecord
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgUpdateParticipantRecord,
		participantsimulation.SimulateMsgUpdateParticipantRecord(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgDeleteParticipantRecord          = "op_weight_msg_participant"
		defaultWeightMsgDeleteParticipantRecord int = 100
	)

	var weightMsgDeleteParticipantRecord int
	simState.AppParams.GetOrGenerate(opWeightMsgDeleteParticipantRecord, &weightMsgDeleteParticipantRecord, nil,
		func(_ *rand.Rand) {
			weightMsgDeleteParticipantRecord = defaultWeightMsgDeleteParticipantRecord
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgDeleteParticipantRecord,
		participantsimulation.SimulateMsgDeleteParticipantRecord(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))

	return operations
}

// ProposalMsgs returns msgs used for governance proposals for simulations.
func (am AppModule) ProposalMsgs(simState module.SimulationState) []simtypes.WeightedProposalMsg {
	return []simtypes.WeightedProposalMsg{}
}
