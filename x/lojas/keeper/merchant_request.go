package keeper

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"github.com/buynnex-corp/byx/x/lojas/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func merchantRequestKey(creator, requestID string) []byte {
	key := append([]byte{}, types.MerchantRequestPrefix...)
	key = append(key, sdk.Uint64ToBigEndian(uint64(len(creator)))...)
	key = append(key, creator...)
	return append(key, requestID...)
}

func (k Keeper) getMerchantRequest(ctx sdk.Context, creator, requestID string) (types.MerchantRequest, bool) {
	raw := k.getStore(ctx).Get(merchantRequestKey(creator, requestID))
	if raw == nil {
		return types.MerchantRequest{}, false
	}
	var record types.MerchantRequest
	k.cdc.MustUnmarshal(raw, &record)
	return record, true
}

func (k Keeper) setMerchantRequest(ctx sdk.Context, record types.MerchantRequest) {
	k.getStore(ctx).Set(merchantRequestKey(record.Creator, record.RequestId), k.cdc.MustMarshal(&record))
}

func validMerchantRequestID(id string) bool {
	return types.ValidMerchantRequestID(id)
}

func merchantPayloadHash(msg *types.MsgCreateMerchant, kycStatus string) string {
	raw, err := json.Marshal([]string{msg.Creator, msg.Nome, msg.Endereco, msg.OperatorAddress, msg.KycRef, msg.DocumentHash, kycStatus})
	if err != nil {
		panic(err)
	}
	hash := sha256.Sum256(raw)
	return hex.EncodeToString(hash[:])
}
