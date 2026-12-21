package types

import (
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

func RegisterInterfaces(registrar codectypes.InterfaceRegistry) {
	registrar.RegisterImplementations((*sdk.Msg)(nil),
		&MsgUpdateParams{},
		&MsgRegisterIssuer{},
		&MsgAddIssuerKey{},
		&MsgRetireIssuerKey{},
		&MsgReportIssuerKey{},
		&MsgReconfirmBatch{},
		&MsgSetOperator{},
		&MsgProposeController{},
		&MsgAcceptController{},
		&MsgRecoverIssuer{},
		&MsgAttestIssuer{},
		&MsgRevokeAttestation{},
		&MsgSubmitBatch{},
		&MsgPublishStatusList{},
	)
	msgservice.RegisterMsgServiceDesc(registrar, &_Msg_serviceDesc)
}
