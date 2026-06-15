package deposit

import (
	"math/rand"

	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"

	"github.com/asharansari/finsettle-chain/testutil/sample"
	depositsimulation "github.com/asharansari/finsettle-chain/x/deposit/simulation"
	"github.com/asharansari/finsettle-chain/x/deposit/types"
)

// GenerateGenesisState creates a randomized GenState of the module.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	accs := make([]string, len(simState.Accounts))
	for i, acc := range simState.Accounts {
		accs[i] = acc.Address.String()
	}
	depositGenesis := types.GenesisState{
		Params: types.DefaultParams(),
		DepositBalanceMap: []types.DepositBalance{{Creator: sample.AccAddress(),
			BalanceId: "0",
		}, {Creator: sample.AccAddress(),
			BalanceId: "1",
		}}}
	simState.GenState[types.ModuleName] = simState.Cdc.MustMarshalJSON(&depositGenesis)
}

// RegisterStoreDecoder registers a decoder.
func (am AppModule) RegisterStoreDecoder(_ simtypes.StoreDecoderRegistry) {}

// WeightedOperations returns the all the gov module operations with their respective weights.
func (am AppModule) WeightedOperations(simState module.SimulationState) []simtypes.WeightedOperation {
	operations := make([]simtypes.WeightedOperation, 0)
	const (
		opWeightMsgCreateDepositBalance          = "op_weight_msg_deposit"
		defaultWeightMsgCreateDepositBalance int = 100
	)

	var weightMsgCreateDepositBalance int
	simState.AppParams.GetOrGenerate(opWeightMsgCreateDepositBalance, &weightMsgCreateDepositBalance, nil,
		func(_ *rand.Rand) {
			weightMsgCreateDepositBalance = defaultWeightMsgCreateDepositBalance
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgCreateDepositBalance,
		depositsimulation.SimulateMsgCreateDepositBalance(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgUpdateDepositBalance          = "op_weight_msg_deposit"
		defaultWeightMsgUpdateDepositBalance int = 100
	)

	var weightMsgUpdateDepositBalance int
	simState.AppParams.GetOrGenerate(opWeightMsgUpdateDepositBalance, &weightMsgUpdateDepositBalance, nil,
		func(_ *rand.Rand) {
			weightMsgUpdateDepositBalance = defaultWeightMsgUpdateDepositBalance
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgUpdateDepositBalance,
		depositsimulation.SimulateMsgUpdateDepositBalance(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgDeleteDepositBalance          = "op_weight_msg_deposit"
		defaultWeightMsgDeleteDepositBalance int = 100
	)

	var weightMsgDeleteDepositBalance int
	simState.AppParams.GetOrGenerate(opWeightMsgDeleteDepositBalance, &weightMsgDeleteDepositBalance, nil,
		func(_ *rand.Rand) {
			weightMsgDeleteDepositBalance = defaultWeightMsgDeleteDepositBalance
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgDeleteDepositBalance,
		depositsimulation.SimulateMsgDeleteDepositBalance(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))

	return operations
}

// ProposalMsgs returns msgs used for governance proposals for simulations.
func (am AppModule) ProposalMsgs(simState module.SimulationState) []simtypes.WeightedProposalMsg {
	return []simtypes.WeightedProposalMsg{}
}
