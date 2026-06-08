package compliance

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"github.com/asharansari/finsettle-chain/x/compliance/types"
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
					RpcMethod: "ListComplianceAccount",
					Use:       "list-compliance-account",
					Short:     "List all complianceAccount",
				},
				{
					RpcMethod:      "GetComplianceAccount",
					Use:            "get-compliance-account [id]",
					Short:          "Gets a complianceAccount",
					Alias:          []string{"show-compliance-account"},
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "address"}},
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
					RpcMethod:      "CreateComplianceAccount",
					Use:            "create-compliance-account [address] [kyc-status] [risk-tier] [is-frozen] [updated-at]",
					Short:          "Create a new complianceAccount",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "address"}, {ProtoField: "kyc_status"}, {ProtoField: "risk_tier"}, {ProtoField: "is_frozen"}, {ProtoField: "updated_at"}},
				},
				{
					RpcMethod:      "UpdateComplianceAccount",
					Use:            "update-compliance-account [address] [kyc-status] [risk-tier] [is-frozen] [updated-at]",
					Short:          "Update complianceAccount",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "address"}, {ProtoField: "kyc_status"}, {ProtoField: "risk_tier"}, {ProtoField: "is_frozen"}, {ProtoField: "updated_at"}},
				},
				{
					RpcMethod:      "DeleteComplianceAccount",
					Use:            "delete-compliance-account [address]",
					Short:          "Delete complianceAccount",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "address"}},
				},
			},
		},
	}
}
