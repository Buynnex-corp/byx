package keeper

import (
	"crypto/sha256"
	"encoding/binary"
	"strconv"

	sdkmath "cosmossdk.io/math"
	"cosmossdk.io/store/prefix"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/buynnex-corp/byx/x/payments/types"
)

// maxExpiredPerBlock limita o trabalho de um bloco; o que sobrar vence nos próximos.
const maxExpiredPerBlock = 200

// ensureCurrentStatus mutates pr when it is pending but already expired at the current block time.
// It persists the change to avoid returning stale PENDING states.
func (k Keeper) ensureCurrentStatus(ctx sdk.Context, pr *types.PaymentRequest) error {
	if pr == nil || !pr.IsPending() || !pr.IsExpired(ctx.BlockTime().UTC()) {
		return nil
	}
	k.closePending(ctx, pr, types.PaymentStatus_PAYMENT_STATUS_EXPIRED, "byx_payment_request_expired")
	return nil
}

// ExpireDue grava EXPIRED nos pedidos vencidos. Antes isso só acontecia em consultas, que não gravam nada.
func (k Keeper) ExpireDue(ctx sdk.Context) {
	now := ctx.BlockTime().UTC()
	store := prefix.NewStore(k.getStore(ctx), types.PaymentExpiryPrefix)
	it := store.Iterator(nil, sdk.Uint64ToBigEndian(uint64(now.Unix())+1))
	var due [][]byte
	for ; it.Valid() && len(due) < maxExpiredPerBlock; it.Next() {
		due = append(due, append([]byte{}, it.Key()...))
	}
	it.Close()
	for _, key := range due {
		pr, found := k.GetPaymentRequest(ctx, binary.BigEndian.Uint64(key[8:]))
		if !found || !pr.IsPending() {
			store.Delete(key)
			continue
		}
		_ = k.ensureCurrentStatus(ctx, &pr)
	}
}

// closePending leva um pedido pendente a um estado final sem pagamento.
func (k Keeper) closePending(ctx sdk.Context, pr *types.PaymentRequest, to types.PaymentStatus, event string) {
	pr.Status = to
	k.SetPaymentRequest(ctx, *pr)
	_ = k.PaymentRequests.Set(ctx, pr.Id, *pr)
	k.unindexPending(ctx, *pr)
	ctx.EventManager().EmitEvent(sdk.NewEvent(event,
		sdk.NewAttribute("request_id", strconv.FormatUint(pr.Id, 10)),
		sdk.NewAttribute("loja_id", strconv.FormatUint(pr.LojaId, 10))))
}

func expiryKey(pr types.PaymentRequest) []byte {
	return append(append(append([]byte{}, types.PaymentExpiryPrefix...), sdk.Uint64ToBigEndian(pr.ExpiresAtUnix)...), sdk.Uint64ToBigEndian(pr.Id)...)
}

func clientRefKey(lojaID uint64, ref string) []byte {
	h := sha256.Sum256([]byte(ref))
	return append(append(append([]byte{}, types.PaymentClientRefPrefix...), sdk.Uint64ToBigEndian(lojaID)...), h[:]...)
}

func (k Keeper) getClientRef(ctx sdk.Context, lojaID uint64, ref string) (uint64, bool) {
	bz := k.getStore(ctx).Get(clientRefKey(lojaID, ref))
	if bz == nil {
		return 0, false
	}
	return binary.BigEndian.Uint64(bz), true
}

// indexPending grava os índices de um pedido recém-criado ou importado.
func (k Keeper) indexPending(ctx sdk.Context, pr types.PaymentRequest) {
	if pr.ClientRef != "" {
		k.getStore(ctx).Set(clientRefKey(pr.LojaId, pr.ClientRef), sdk.Uint64ToBigEndian(pr.Id))
	}
	if !pr.IsPending() {
		return
	}
	k.getStore(ctx).Set(expiryKey(pr), []byte{1})
	if pr.ClientRef == "" {
		k.SetDedupeRequestID(ctx, pr.LojaId, pr.GetAmountUbyx(), pr.Memo, pr.Id)
	}
}

func (k Keeper) unindexPending(ctx sdk.Context, pr types.PaymentRequest) {
	k.getStore(ctx).Delete(expiryKey(pr))
	// O índice pode já apontar para um pedido mais novo com os mesmos dados; esse não é nosso para apagar.
	if id, ok := k.GetDedupeRequestID(ctx, pr.LojaId, pr.GetAmountUbyx(), pr.Memo); ok && id == pr.Id {
		k.DeleteDedupeRequestID(ctx, pr.LojaId, pr.GetAmountUbyx(), pr.Memo)
	}
}

// Reindex refaz os índices de pedidos gravados por uma versão anterior e devolve o total pago por loja.
func (k Keeper) Reindex(ctx sdk.Context) (map[uint64]sdkmath.Int, error) {
	gs, err := k.ExportGenesis(ctx)
	if err != nil {
		return nil, err
	}
	paid := map[uint64]sdkmath.Int{}
	for _, pr := range gs.PaymentRequests {
		k.indexPending(ctx, pr)
		if pr.Status == types.PaymentStatus_PAYMENT_STATUS_PAID {
			total, ok := paid[pr.LojaId]
			if !ok {
				total = sdkmath.ZeroInt()
			}
			paid[pr.LojaId] = total.Add(sdkmath.NewIntFromUint64(pr.AmountUbyx))
		}
	}
	return paid, nil
}
