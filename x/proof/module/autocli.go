package proof

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"github.com/buynnex-corp/byx/x/proof/types"
)

func args(names ...string) []*autocliv1.PositionalArgDescriptor {
	out := make([]*autocliv1.PositionalArgDescriptor, len(names))
	for i, n := range names {
		out[i] = &autocliv1.PositionalArgDescriptor{ProtoField: n}
	}
	return out
}

// AutoCLIOptions implements the autocli.HasAutoCLIConfig interface.
func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: types.Query_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{RpcMethod: "Params", Use: "params", Short: "Shows the parameters of the module"},
				{RpcMethod: "Issuer", Use: "issuer [id]", Short: "Shows an issuer, its keys, attestations and level", PositionalArgs: args("id")},
				{RpcMethod: "Batch", Use: "batch [id]", Short: "Shows an anchored batch", PositionalArgs: args("id")},
				{RpcMethod: "BatchByRoot", Use: "batch-by-root [issuer-id] [root-hex]", Short: "Finds a batch by its Merkle root", PositionalArgs: args("issuer_id", "root_hex")},
				{RpcMethod: "Batches", Use: "batches [issuer-id]", Short: "Lists the batches of an issuer", PositionalArgs: args("issuer_id")},
				{RpcMethod: "StatusList", Use: "status-list [issuer-id] [list-id]", Short: "Shows the current version of a status list", PositionalArgs: args("issuer_id", "list_id")},
			},
		},
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service:              types.Msg_serviceDesc.ServiceName,
			EnhanceCustomCommand: true,
			// Bytes são aceitos em hex ou base64.
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{RpcMethod: "UpdateParams", Skip: true},  // authority gated
				{RpcMethod: "RecoverIssuer", Skip: true}, // authority gated
				{RpcMethod: "RegisterIssuer", Use: "register-issuer [operator] [public-key]", Short: "Creates an issuer; the signer is the controller", PositionalArgs: args("operator", "public_key")},
				{RpcMethod: "AddIssuerKey", Use: "add-issuer-key [issuer-id] [public-key]", Short: "Adds a credential key", PositionalArgs: args("issuer_id", "public_key")},
				{RpcMethod: "RetireIssuerKey", Use: "retire-issuer-key [issuer-id] [key-id]", Short: "Closes a key in good standing", PositionalArgs: args("issuer_id", "key_id")},
				{RpcMethod: "ReportIssuerKey", Use: "report-issuer-key [issuer-id] [key-id] [suspect-from-height]", Short: "Closes a leaked key and puts its recent batches under review", PositionalArgs: args("issuer_id", "key_id", "suspect_from_height")},
				{RpcMethod: "ReconfirmBatch", Use: "reconfirm-batch [batch-id]", Short: "Confirms a batch that is under review", PositionalArgs: args("batch_id")},
				{RpcMethod: "SetOperator", Use: "set-operator [issuer-id] [operator]", Short: "Replaces the operator account", PositionalArgs: args("issuer_id", "operator")},
				{RpcMethod: "ProposeController", Use: "propose-controller [issuer-id] [new-controller]", Short: "Proposes a new controller", PositionalArgs: args("issuer_id", "new_controller")},
				{RpcMethod: "AcceptController", Use: "accept-controller [issuer-id]", Short: "Accepts control of an issuer", PositionalArgs: args("issuer_id")},
				{RpcMethod: "AttestIssuer", Use: "attest-issuer [issuer-id] [level] [expires-at-unix]", Short: "Gives or renews a trust level (accredited attesters)", PositionalArgs: args("issuer_id", "level", "expires_at_unix")},
				{RpcMethod: "RevokeAttestation", Use: "revoke-attestation [issuer-id]", Short: "Withdraws your attestation", PositionalArgs: args("issuer_id")},
				{RpcMethod: "SubmitBatch", Use: "submit-batch [issuer-id] [key-id] [root] [schema-hash]", Short: "Anchors a batch", PositionalArgs: args("issuer_id", "key_id", "root", "schema_hash")},
				{RpcMethod: "PublishStatusList", Use: "publish-status-list [issuer-id] [list-id] [version] [hash]", Short: "Publishes the next version of a status list", PositionalArgs: args("issuer_id", "list_id", "version", "hash")},
			},
		},
	}
}
