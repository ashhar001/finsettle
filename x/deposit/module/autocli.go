package deposit

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"github.com/asharansari/finsettle-chain/x/deposit/types"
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
					RpcMethod: "ListDepositBalance",
					Use:       "list-deposit-balance",
					Short:     "List all depositBalance",
				},
				{
					RpcMethod:      "GetDepositBalance",
					Use:            "get-deposit-balance [id]",
					Short:          "Gets a depositBalance",
					Alias:          []string{"show-deposit-balance"},
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "balance_id"}},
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
					RpcMethod:      "CreateDepositBalance",
					Use:            "create-deposit-balance [balance_id] [owner] [currency] [available] [locked] [updated-at]",
					Short:          "Create a new depositBalance",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "balance_id"}, {ProtoField: "owner"}, {ProtoField: "currency"}, {ProtoField: "available"}, {ProtoField: "locked"}, {ProtoField: "updated_at"}},
				},
				{
					RpcMethod:      "UpdateDepositBalance",
					Use:            "update-deposit-balance [balance_id] [owner] [currency] [available] [locked] [updated-at]",
					Short:          "Update depositBalance",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "balance_id"}, {ProtoField: "owner"}, {ProtoField: "currency"}, {ProtoField: "available"}, {ProtoField: "locked"}, {ProtoField: "updated_at"}},
				},
				{
					RpcMethod:      "DeleteDepositBalance",
					Use:            "delete-deposit-balance [balance_id]",
					Short:          "Delete depositBalance",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "balance_id"}},
				},
			},
		},
	}
}
