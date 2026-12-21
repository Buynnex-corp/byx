package keeper_test

import (
	"testing"
	"time"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/stretchr/testify/require"

	"github.com/buynnex-corp/byx/x/payments/keeper"
	"github.com/buynnex-corp/byx/x/payments/types"
)

func TestClientRefGivesEachRequestItsOwnIdentity(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)
	owner, _ := f.addressCodec.BytesToString(f.merchantAddr)
	create := func(ref string, amount uint64) (uint64, error) {
		r, err := ms.CreatePaymentRequest(f.ctx, &types.MsgCreatePaymentRequest{Creator: owner, LojaId: 1, AmountUbyx: amount, Memo: "same", ClientRef: ref})
		if err != nil {
			return 0, err
		}
		return r.Id, nil
	}
	a, err := create("ref-a", 1000)
	require.NoError(t, err)
	b, err := create("ref-b", 1000)
	require.NoError(t, err)
	require.NotEqual(t, a, b, "two equal sales are two requests")
	again, err := create("ref-a", 1000)
	require.NoError(t, err)
	require.Equal(t, a, again)
	_, err = create("ref-a", 1001)
	require.ErrorIs(t, err, types.ErrClientRefConflict)
	_, err = create("nome do cliente", 1000)
	require.ErrorIs(t, err, sdkerrors.ErrInvalidRequest)

	// regra antiga, sem referência, continua; e não captura pedidos com referência
	c, err := create("", 1000)
	require.NoError(t, err)
	require.NotContains(t, []uint64{a, b}, c)
	c2, err := create("", 1000)
	require.NoError(t, err)
	require.Equal(t, c, c2)

	// cancelar: só a loja, uma vez; a referência não volta a criar pedido
	stranger, _ := f.addressCodec.BytesToString([]byte("stranger____________"))
	_, err = ms.CancelPaymentRequest(f.ctx, &types.MsgCancelPaymentRequest{Creator: stranger, RequestId: a})
	require.ErrorIs(t, err, sdkerrors.ErrUnauthorized)
	_, err = ms.CancelPaymentRequest(f.ctx, &types.MsgCancelPaymentRequest{Creator: owner, RequestId: a})
	require.NoError(t, err)
	_, err = ms.CancelPaymentRequest(f.ctx, &types.MsgCancelPaymentRequest{Creator: owner, RequestId: a})
	require.ErrorIs(t, err, types.ErrPaymentRequestNotPending)
	_, err = ms.PayPaymentRequest(f.ctx, &types.MsgPayPaymentRequest{Creator: owner, RequestId: a})
	require.ErrorIs(t, err, types.ErrPaymentRequestNotPending)
	same, err := create("ref-a", 1000)
	require.NoError(t, err)
	require.Equal(t, a, same)

	// exportar e importar preserva referências e estado
	gs, err := f.keeper.ExportGenesis(f.ctx)
	require.NoError(t, err)
	require.NoError(t, gs.Validate())
	g := initFixture(t)
	require.NoError(t, g.keeper.InitGenesis(g.ctx, *gs))
	out, err := g.keeper.ExportGenesis(g.ctx)
	require.NoError(t, err)
	require.Equal(t, gs, out)
	r, err := keeper.NewMsgServerImpl(g.keeper).CreatePaymentRequest(g.ctx, &types.MsgCreatePaymentRequest{Creator: owner, LojaId: 1, AmountUbyx: 1000, Memo: "same", ClientRef: "ref-b"})
	require.NoError(t, err)
	require.Equal(t, b, r.Id)
}

func TestExpiredRequestsAreStoredAsExpired(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)
	owner, _ := f.addressCodec.BytesToString(f.merchantAddr)
	for _, ref := range []string{"short", "long"} {
		_, err := ms.CreatePaymentRequest(f.ctx, &types.MsgCreatePaymentRequest{Creator: owner, LojaId: 1, AmountUbyx: 1, ClientRef: ref,
			ExpiresInSeconds: map[string]uint64{"short": 60, "long": 600}[ref]})
		require.NoError(t, err)
	}
	ctx := sdk.UnwrapSDKContext(f.ctx)
	status := func(ctx sdk.Context, id uint64) types.PaymentStatus {
		pr, ok := f.keeper.GetPaymentRequest(ctx, id)
		require.True(t, ok)
		return pr.Status
	}
	f.keeper.ExpireDue(ctx.WithBlockTime(ctx.BlockTime().Add(59 * time.Second)))
	require.Equal(t, types.PaymentStatus_PAYMENT_STATUS_PENDING, status(ctx, 1))
	f.keeper.ExpireDue(ctx.WithBlockTime(ctx.BlockTime().Add(2 * time.Minute)))
	require.Equal(t, types.PaymentStatus_PAYMENT_STATUS_EXPIRED, status(ctx, 1))
	require.Equal(t, types.PaymentStatus_PAYMENT_STATUS_PENDING, status(ctx, 2))
}

// Um pedido vence no mesmo bloco em que outro igual é criado: o vencimento não pode apagar o índice do novo.
func TestExpiryKeepsTheIndexOfANewerRequest(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)
	owner, _ := f.addressCodec.BytesToString(f.merchantAddr)
	create := func(ctx sdk.Context) uint64 {
		r, err := ms.CreatePaymentRequest(ctx, &types.MsgCreatePaymentRequest{Creator: owner, LojaId: 1, AmountUbyx: 9, ExpiresInSeconds: 60})
		require.NoError(t, err)
		return r.Id
	}
	a := create(sdk.UnwrapSDKContext(f.ctx))
	later := sdk.UnwrapSDKContext(f.ctx).WithBlockTime(sdk.UnwrapSDKContext(f.ctx).BlockTime().Add(61 * time.Second))
	b := create(later)
	require.NotEqual(t, a, b)
	f.keeper.ExpireDue(later)
	require.Equal(t, b, create(later))
}
