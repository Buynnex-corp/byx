package keeper

import (
	"context"

	errorsmod "cosmossdk.io/errors"
	"github.com/buynnex-corp/byx/x/lojas/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) CreateMerchantV2(ctx context.Context, msg *types.MsgCreateMerchantV2) (*types.MsgCreateMerchantV2Response, error) {
	if !validMerchantRequestID(msg.RequestId) {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "request_id must be 1..128 ASCII bytes using A-Z, a-z, 0-9, dash, underscore, dot or colon")
	}
	legacy := &types.MsgCreateMerchant{Creator: msg.Creator, Nome: msg.Nome, Endereco: msg.Endereco, OperatorAddress: msg.OperatorAddress, KycRef: msg.KycRef, DocumentHash: msg.DocumentHash, KycStatus: msg.KycStatus}
	status, err := ownerKYCStatus(msg.KycStatus)
	if err != nil {
		return nil, err
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	payloadHash := merchantPayloadHash(legacy, status)
	if record, found := k.getMerchantRequest(sdkCtx, msg.Creator, msg.RequestId); found {
		if record.PayloadSha256 != payloadHash {
			return nil, types.ErrIdempotencyConflict
		}
		if _, exists := k.getMerchant(sdkCtx, record.MerchantId); !exists {
			return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "request_id already committed; merchant was deleted")
		}
		return &types.MsgCreateMerchantV2Response{Id: record.MerchantId}, nil
	}
	created, err := k.CreateMerchant(ctx, legacy)
	if err != nil {
		return nil, err
	}
	k.setMerchantRequest(sdkCtx, types.MerchantRequest{Creator: msg.Creator, RequestId: msg.RequestId, MerchantId: created.Id, PayloadSha256: payloadHash})
	return &types.MsgCreateMerchantV2Response{Id: created.Id}, nil
}
