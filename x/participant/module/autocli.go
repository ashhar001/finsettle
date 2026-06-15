package participant

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"github.com/asharansari/finsettle-chain/x/participant/types"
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
					RpcMethod: "ListParticipantRecord",
					Use:       "list-participant-record",
					Short:     "List all participantRecord",
				},
				{
					RpcMethod:      "GetParticipantRecord",
					Use:            "get-participant-record [id]",
					Short:          "Gets a participantRecord",
					Alias:          []string{"show-participant-record"},
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "participant_id"}},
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
					RpcMethod:      "CreateParticipantRecord",
					Use:            "create-participant-record [participant_id] [legal-name] [address] [role] [status] [allowed-currencies] [jurisdiction] [created-at] [updated-at]",
					Short:          "Create a new participantRecord",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "participant_id"}, {ProtoField: "legal_name"}, {ProtoField: "address"}, {ProtoField: "role"}, {ProtoField: "status"}, {ProtoField: "allowed_currencies"}, {ProtoField: "jurisdiction"}, {ProtoField: "created_at"}, {ProtoField: "updated_at"}},
				},
				{
					RpcMethod:      "UpdateParticipantRecord",
					Use:            "update-participant-record [participant_id] [legal-name] [address] [role] [status] [allowed-currencies] [jurisdiction] [created-at] [updated-at]",
					Short:          "Update participantRecord",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "participant_id"}, {ProtoField: "legal_name"}, {ProtoField: "address"}, {ProtoField: "role"}, {ProtoField: "status"}, {ProtoField: "allowed_currencies"}, {ProtoField: "jurisdiction"}, {ProtoField: "created_at"}, {ProtoField: "updated_at"}},
				},
				{
					RpcMethod:      "DeleteParticipantRecord",
					Use:            "delete-participant-record [participant_id]",
					Short:          "Delete participantRecord",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "participant_id"}},
				},
			},
		},
	}
}
