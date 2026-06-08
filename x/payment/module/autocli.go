package payment

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"github.com/asharansari/finsettle-chain/x/payment/types"
)

// AutoCLIOptions implements the autocli.HasAutoCLIConfig interface.
func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: types.Query_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "Params",
					Use:       "params",
					Short:     "Shows the parameters of the module",
				},
				{
					RpcMethod: "ListPaymentRecord",
					Use:       "list-payment-record",
					Short:     "List all paymentRecord",
				},
				{
					RpcMethod:      "GetPaymentRecord",
					Use:            "get-payment-record [id]",
					Short:          "Gets a paymentRecord",
					Alias:          []string{"show-payment-record"},
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "payment_id"}},
				},
			},
		},
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service:              types.Msg_serviceDesc.ServiceName,
			EnhanceCustomCommand: true, // only required if you want to use the custom command
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "UpdateParams",
					Skip:      true, // skipped because authority gated
				},
				{
					RpcMethod:      "CreatePaymentRecord",
					Use:            "create-payment-record [payment_id] [sender] [receiver] [amount] [currency] [status] [metadata-hash] [created-at] [settled-at]",
					Short:          "Create a new paymentRecord",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "payment_id"}, {ProtoField: "sender"}, {ProtoField: "receiver"}, {ProtoField: "amount"}, {ProtoField: "currency"}, {ProtoField: "status"}, {ProtoField: "metadata_hash"}, {ProtoField: "created_at"}, {ProtoField: "settled_at"}},
				},
				{
					RpcMethod:      "UpdatePaymentRecord",
					Use:            "update-payment-record [payment_id] [sender] [receiver] [amount] [currency] [status] [metadata-hash] [created-at] [settled-at]",
					Short:          "Update paymentRecord",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "payment_id"}, {ProtoField: "sender"}, {ProtoField: "receiver"}, {ProtoField: "amount"}, {ProtoField: "currency"}, {ProtoField: "status"}, {ProtoField: "metadata_hash"}, {ProtoField: "created_at"}, {ProtoField: "settled_at"}},
				},
				{
					RpcMethod:      "DeletePaymentRecord",
					Use:            "delete-payment-record [payment_id]",
					Short:          "Delete paymentRecord",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "payment_id"}},
				},
			},
		},
	}
}
