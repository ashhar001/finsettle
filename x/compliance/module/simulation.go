package compliance

import (
	"math/rand"

	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"

	"github.com/asharansari/finsettle-chain/testutil/sample"
	compliancesimulation "github.com/asharansari/finsettle-chain/x/compliance/simulation"
	"github.com/asharansari/finsettle-chain/x/compliance/types"
)

// GenerateGenesisState creates a randomized GenState of the module.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	accs := make([]string, len(simState.Accounts))
	for i, acc := range simState.Accounts {
		accs[i] = acc.Address.String()
	}
	complianceGenesis := types.GenesisState{
		Params: types.DefaultParams(),
		ComplianceAccountMap: []types.ComplianceAccount{{Creator: sample.AccAddress(),
			Address: "0",
		}, {Creator: sample.AccAddress(),
			Address: "1",
		}}}
	simState.GenState[types.ModuleName] = simState.Cdc.MustMarshalJSON(&complianceGenesis)
}

// RegisterStoreDecoder registers a decoder.
func (am AppModule) RegisterStoreDecoder(_ simtypes.StoreDecoderRegistry) {}

// WeightedOperations returns the all the gov module operations with their respective weights.
func (am AppModule) WeightedOperations(simState module.SimulationState) []simtypes.WeightedOperation {
	operations := make([]simtypes.WeightedOperation, 0)
	const (
		opWeightMsgCreateComplianceAccount          = "op_weight_msg_compliance"
		defaultWeightMsgCreateComplianceAccount int = 100
	)

	var weightMsgCreateComplianceAccount int
	simState.AppParams.GetOrGenerate(opWeightMsgCreateComplianceAccount, &weightMsgCreateComplianceAccount, nil,
		func(_ *rand.Rand) {
			weightMsgCreateComplianceAccount = defaultWeightMsgCreateComplianceAccount
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgCreateComplianceAccount,
		compliancesimulation.SimulateMsgCreateComplianceAccount(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgUpdateComplianceAccount          = "op_weight_msg_compliance"
		defaultWeightMsgUpdateComplianceAccount int = 100
	)

	var weightMsgUpdateComplianceAccount int
	simState.AppParams.GetOrGenerate(opWeightMsgUpdateComplianceAccount, &weightMsgUpdateComplianceAccount, nil,
		func(_ *rand.Rand) {
			weightMsgUpdateComplianceAccount = defaultWeightMsgUpdateComplianceAccount
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgUpdateComplianceAccount,
		compliancesimulation.SimulateMsgUpdateComplianceAccount(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgDeleteComplianceAccount          = "op_weight_msg_compliance"
		defaultWeightMsgDeleteComplianceAccount int = 100
	)

	var weightMsgDeleteComplianceAccount int
	simState.AppParams.GetOrGenerate(opWeightMsgDeleteComplianceAccount, &weightMsgDeleteComplianceAccount, nil,
		func(_ *rand.Rand) {
			weightMsgDeleteComplianceAccount = defaultWeightMsgDeleteComplianceAccount
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgDeleteComplianceAccount,
		compliancesimulation.SimulateMsgDeleteComplianceAccount(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))

	return operations
}

// ProposalMsgs returns msgs used for governance proposals for simulations.
func (am AppModule) ProposalMsgs(simState module.SimulationState) []simtypes.WeightedProposalMsg {
	return []simtypes.WeightedProposalMsg{}
}
