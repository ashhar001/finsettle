package payment

import (
	"math/rand"

	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"

	"github.com/asharansari/finsettle-chain/testutil/sample"
	paymentsimulation "github.com/asharansari/finsettle-chain/x/payment/simulation"
	"github.com/asharansari/finsettle-chain/x/payment/types"
)

// GenerateGenesisState creates a randomized GenState of the module.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	accs := make([]string, len(simState.Accounts))
	for i, acc := range simState.Accounts {
		accs[i] = acc.Address.String()
	}
	paymentGenesis := types.GenesisState{
		Params: types.DefaultParams(),
		PaymentRecordMap: []types.PaymentRecord{{Creator: sample.AccAddress(),
			PaymentId: "0",
		}, {Creator: sample.AccAddress(),
			PaymentId: "1",
		}}}
	simState.GenState[types.ModuleName] = simState.Cdc.MustMarshalJSON(&paymentGenesis)
}

// RegisterStoreDecoder registers a decoder.
func (am AppModule) RegisterStoreDecoder(_ simtypes.StoreDecoderRegistry) {}

// WeightedOperations returns the all the gov module operations with their respective weights.
func (am AppModule) WeightedOperations(simState module.SimulationState) []simtypes.WeightedOperation {
	operations := make([]simtypes.WeightedOperation, 0)
	const (
		opWeightMsgCreatePaymentRecord          = "op_weight_msg_payment"
		defaultWeightMsgCreatePaymentRecord int = 100
	)

	var weightMsgCreatePaymentRecord int
	simState.AppParams.GetOrGenerate(opWeightMsgCreatePaymentRecord, &weightMsgCreatePaymentRecord, nil,
		func(_ *rand.Rand) {
			weightMsgCreatePaymentRecord = defaultWeightMsgCreatePaymentRecord
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgCreatePaymentRecord,
		paymentsimulation.SimulateMsgCreatePaymentRecord(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgUpdatePaymentRecord          = "op_weight_msg_payment"
		defaultWeightMsgUpdatePaymentRecord int = 100
	)

	var weightMsgUpdatePaymentRecord int
	simState.AppParams.GetOrGenerate(opWeightMsgUpdatePaymentRecord, &weightMsgUpdatePaymentRecord, nil,
		func(_ *rand.Rand) {
			weightMsgUpdatePaymentRecord = defaultWeightMsgUpdatePaymentRecord
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgUpdatePaymentRecord,
		paymentsimulation.SimulateMsgUpdatePaymentRecord(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgDeletePaymentRecord          = "op_weight_msg_payment"
		defaultWeightMsgDeletePaymentRecord int = 100
	)

	var weightMsgDeletePaymentRecord int
	simState.AppParams.GetOrGenerate(opWeightMsgDeletePaymentRecord, &weightMsgDeletePaymentRecord, nil,
		func(_ *rand.Rand) {
			weightMsgDeletePaymentRecord = defaultWeightMsgDeletePaymentRecord
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgDeletePaymentRecord,
		paymentsimulation.SimulateMsgDeletePaymentRecord(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))

	return operations
}

// ProposalMsgs returns msgs used for governance proposals for simulations.
func (am AppModule) ProposalMsgs(simState module.SimulationState) []simtypes.WeightedProposalMsg {
	return []simtypes.WeightedProposalMsg{}
}
