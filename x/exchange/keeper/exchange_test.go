package keeper_test

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/stretchr/testify/require"

	"github.com/buynnex-corp/byx/x/exchange/keeper"
	"github.com/buynnex-corp/byx/x/exchange/types"
)

const (
	byx  = "ubyx"
	usdc = "utusdc"
	one  = uint64(1_000_000) // 1 BYX ou 1 tUSDC
)

var (
	buy  = types.Side_SIDE_BUY
	sell = types.Side_SIDE_SELL
)

type ex struct {
	*fixture
	ms     types.MsgServer
	qs     types.QueryServer
	market uint64
	alice  sdk.AccAddress
	bob    sdk.AccAddress
	carol  sdk.AccAddress
}

// setup: par BYX/tUSDC (lote 0,001 BYX, passo 0,001 tUSDC, mínimo 0,1 tUSDC); cada um com 1000 BYX e 1000 tUSDC.
func lvl(price, qty uint64, orders uint32) types.BookLevel {
	return types.BookLevel{Price: price, Quantity: qty, Orders: orders}
}

func setup(t *testing.T) *ex {
	t.Helper()
	f := initFixture(t)
	e := &ex{fixture: f, ms: keeper.NewMsgServerImpl(f.keeper), qs: keeper.NewQueryServerImpl(f.keeper),
		alice: sdk.AccAddress("alice_______________"), bob: sdk.AccAddress("bob_________________"), carol: sdk.AccAddress("carol_______________")}
	for _, a := range []sdk.AccAddress{e.alice, e.bob, e.carol} {
		f.bank.mint(a, sdk.NewCoins(sdk.NewInt64Coin(byx, 1000*int64(one)), sdk.NewInt64Coin(usdc, 1000*int64(one))))
	}
	gov, err := f.addressCodec.BytesToString(f.keeper.GetAuthority())
	require.NoError(t, err)
	r, err := e.ms.CreateMarket(f.ctx, &types.MsgCreateMarket{Authority: gov, BaseDenom: byx, QuoteDenom: usdc, LotSize: 1000, TickSize: 1000,
		PriceScale: one, MinNotional: one / 10})
	require.NoError(t, err)
	e.market = r.MarketId
	return e
}

func (e *ex) place(t *testing.T, who sdk.AccAddress, side types.Side, price, qty uint64) *types.MsgPlaceLimitOrderResponse {
	t.Helper()
	r, err := e.ms.PlaceLimitOrder(e.ctx, &types.MsgPlaceLimitOrder{Owner: who.String(), MarketId: e.market, Side: side, Price: price, Quantity: qty})
	require.NoError(t, err)
	return r
}

func (e *ex) placeErr(who sdk.AccAddress, side types.Side, price, qty uint64) error {
	_, err := e.ms.PlaceLimitOrder(e.ctx, &types.MsgPlaceLimitOrder{Owner: who.String(), MarketId: e.market, Side: side, Price: price, Quantity: qty})
	return err
}

func (e *ex) book(t *testing.T) *types.QueryBookResponse {
	t.Helper()
	b, err := e.qs.Book(e.ctx, &types.QueryBookRequest{MarketId: e.market})
	require.NoError(t, err)
	return b
}

// conserved: nada é criado nem some; a custódia guarda exatamente o que as ordens abertas reservam.
func (e *ex) conserved(t *testing.T) {
	t.Helper()
	require.Equal(t, int64(3000*one), e.bank.total(byx).Int64())
	require.Equal(t, int64(3000*one), e.bank.total(usdc).Int64())
	var wantBase, wantQuote uint64
	require.NoError(t, e.keeper.Orders.Walk(e.ctx, nil, func(_ uint64, o types.Order) (bool, error) {
		if o.Side == buy {
			wantQuote += o.Remaining * o.Price / one
		} else {
			wantBase += o.Remaining
		}
		return false, nil
	}))
	require.Equal(t, int64(wantBase), e.bank.module(types.ModuleName, byx), "escrowed base")
	require.Equal(t, int64(wantQuote), e.bank.module(types.ModuleName, usdc), "escrowed quote")
}

func TestCreateMarketRules(t *testing.T) {
	e := setup(t)
	gov, _ := e.addressCodec.BytesToString(e.keeper.GetAuthority())
	base := types.MsgCreateMarket{Authority: gov, BaseDenom: byx, QuoteDenom: usdc, LotSize: 1000, TickSize: 1000, PriceScale: one}
	_, err := e.ms.CreateMarket(e.ctx, &base)
	require.ErrorIs(t, err, types.ErrDuplicateMarket)
	m := base
	m.Authority = e.alice.String()
	_, err = e.ms.CreateMarket(e.ctx, &m)
	require.ErrorIs(t, err, types.ErrInvalidSigner, "only governance opens pairs")
	m = base
	m.QuoteDenom = "unobody"
	_, err = e.ms.CreateMarket(e.ctx, &m)
	require.ErrorIs(t, err, types.ErrUnknownDenom)
	m = base
	m.BaseDenom, m.QuoteDenom, m.TickSize = usdc, byx, 7
	_, err = e.ms.CreateMarket(e.ctx, &m)
	require.ErrorIs(t, err, types.ErrInvalidMarket)
	ms, err := e.qs.Markets(e.ctx, &types.QueryMarketsRequest{})
	require.NoError(t, err)
	require.Len(t, ms.Markets, 1)
	require.True(t, ms.Markets[0].Enabled)
	require.Equal(t, uint64(1), ms.Markets[0].Id)
}

func TestARestingOrderLocksFundsAndCancelGivesThemBack(t *testing.T) {
	e := setup(t)
	r := e.place(t, e.alice, buy, 500_000, 10*one) // compra 10 BYX a 0,50
	require.Equal(t, uint64(1), r.OrderId)
	require.Zero(t, r.Filled)
	require.Equal(t, int64(995*one), e.bank.balance(e.alice, usdc), "5 tUSDC locked")
	e.conserved(t)
	b := e.book(t)
	require.Equal(t, []types.BookLevel{{Price: 500_000, Quantity: 10 * one, Orders: 1}}, b.Bids)
	require.Empty(t, b.Asks)

	_, err := e.ms.CancelOrder(e.ctx, &types.MsgCancelOrder{Owner: e.bob.String(), OrderId: r.OrderId})
	require.ErrorIs(t, err, types.ErrNotOwner)
	_, err = e.ms.CancelOrder(e.ctx, &types.MsgCancelOrder{Owner: e.alice.String(), OrderId: r.OrderId})
	require.NoError(t, err)
	require.Equal(t, int64(1000*one), e.bank.balance(e.alice, usdc))
	require.Empty(t, e.book(t).Bids)
	_, err = e.ms.CancelOrder(e.ctx, &types.MsgCancelOrder{Owner: e.alice.String(), OrderId: r.OrderId})
	require.ErrorIs(t, err, types.ErrOrderNotFound)
	e.conserved(t)
}

func TestATakerFillsAtTheMakerPriceAndPaysTheFee(t *testing.T) {
	e := setup(t)
	e.place(t, e.alice, sell, 1_000_000, 10*one)  // vende 10 BYX a 1,00
	r := e.place(t, e.bob, buy, 1_200_000, 4*one) // compra 4 aceitando até 1,20
	require.Zero(t, r.OrderId, "fully filled, nothing rests")
	require.Equal(t, 4*one, r.Filled)
	// bob paga 4,00 (preço de quem estava no livro), não 4,80, e recebe 4 BYX menos 0,10%
	require.Equal(t, int64(996*one), e.bank.balance(e.bob, usdc))
	require.Equal(t, int64(1004*one-4000), e.bank.balance(e.bob, byx))
	require.Equal(t, int64(4000), e.bank.module(authtypes.FeeCollectorName, byx))
	// alice (formadora) recebe 4,00 inteiros (taxa do formador 0)
	require.Equal(t, int64(1004*one), e.bank.balance(e.alice, usdc))
	require.Equal(t, int64(990*one), e.bank.balance(e.alice, byx))
	b := e.book(t)
	require.Equal(t, []types.BookLevel{{Price: 1_000_000, Quantity: 6 * one, Orders: 1}}, b.Asks)
	e.conserved(t)

	// a venda que cruza com um lance paga a taxa em tUSDC
	e.place(t, e.carol, buy, 900_000, 2*one)
	r = e.place(t, e.bob, sell, 800_000, 2*one)
	require.Equal(t, 2*one, r.Filled)
	require.Equal(t, int64(996*one+1_800_000-1_800), e.bank.balance(e.bob, usdc))
	require.Equal(t, int64(1_800), e.bank.module(authtypes.FeeCollectorName, usdc))
	require.Equal(t, int64(1002*one), e.bank.balance(e.carol, byx))
	e.conserved(t)
}

func TestPriceTimePriorityAndPartialRest(t *testing.T) {
	e := setup(t)
	first := e.place(t, e.alice, sell, 1_000_000, 2*one)
	second := e.place(t, e.carol, sell, 1_000_000, 2*one)
	e.place(t, e.carol, sell, 1_100_000, 2*one)
	e.place(t, e.alice, sell, 900_000, 1*one) // o mais barato vem primeiro mesmo chegando depois
	b := e.book(t)
	require.Equal(t, []types.BookLevel{lvl(900_000, one, 1), lvl(1_000_000, 4*one, 2), lvl(1_100_000, 2*one, 1)}, b.Asks)

	r := e.place(t, e.bob, buy, 1_000_000, 6*one) // leva 1 a 0,90 + 2 (alice) + 2 (carol) a 1,00 e deixa 1 no livro
	require.Equal(t, 5*one, r.Filled)
	require.Equal(t, one, r.Remaining)
	require.NotZero(t, r.OrderId)
	_, err := e.keeper.Orders.Get(e.ctx, first.OrderId)
	require.Error(t, err, "older order at the same price filled first")
	_, err = e.keeper.Orders.Get(e.ctx, second.OrderId)
	require.Error(t, err)
	// bob pagou 0,90 + 4,00 e deixou 1,00 reservado para o resto
	require.Equal(t, int64(1000*one-900_000-4*one-one), e.bank.balance(e.bob, usdc))
	b = e.book(t)
	require.Equal(t, []types.BookLevel{lvl(1_000_000, one, 1)}, b.Bids)
	require.Equal(t, []types.BookLevel{lvl(1_100_000, 2*one, 1)}, b.Asks)
	mine, err := e.qs.OrdersByOwner(e.ctx, &types.QueryOrdersByOwnerRequest{Owner: e.bob.String()})
	require.NoError(t, err)
	require.Len(t, mine.Orders, 1)
	require.Equal(t, one, mine.Orders[0].Remaining)
	e.conserved(t)
}

func TestNoSelfTrade(t *testing.T) {
	e := setup(t)
	own := e.place(t, e.alice, sell, 1_000_000, 2*one)
	e.place(t, e.carol, sell, 1_050_000, 2*one)
	r := e.place(t, e.alice, buy, 1_100_000, 2*one)
	require.Equal(t, 2*one, r.Filled, "skips its own order and fills against carol")
	_, err := e.keeper.Orders.Get(e.ctx, own.OrderId)
	require.Error(t, err, "own resting order was cancelled")
	require.Equal(t, int64(1000*one+2*one-2000), e.bank.balance(e.alice, byx))
	e.conserved(t)
}

func TestFillCapLeavesTheRestInTheBook(t *testing.T) {
	e := setup(t)
	p := types.DefaultParams()
	p.MaxFillsPerOrder = 3
	require.NoError(t, e.keeper.Params.Set(e.ctx, p))
	for i := 0; i < 5; i++ {
		e.place(t, e.alice, sell, 1_000_000, one)
	}
	r := e.place(t, e.bob, buy, 1_000_000, 5*one)
	require.Equal(t, 3*one, r.Filled)
	require.Zero(t, r.Remaining, "the rest would still cross: it goes back instead of resting")
	require.Zero(t, r.OrderId)
	require.Equal(t, int64(997*one), e.bank.balance(e.bob, usdc), "paid only for what filled")
	b := e.book(t)
	require.Empty(t, b.Bids, "the book is never left crossed")
	require.Equal(t, []types.BookLevel{lvl(1_000_000, 2*one, 2)}, b.Asks)
	e.conserved(t)
}

func TestOrderRulesAndLimits(t *testing.T) {
	e := setup(t)
	require.ErrorIs(t, e.placeErr(e.alice, buy, 1_000_500, one), types.ErrInvalidOrder)
	require.ErrorIs(t, e.placeErr(e.alice, buy, 1_000_000, 1500), types.ErrInvalidOrder)
	require.ErrorIs(t, e.placeErr(e.alice, buy, 1_000, 1000), types.ErrInvalidOrder, "below min notional")
	require.ErrorIs(t, e.placeErr(e.alice, types.Side_SIDE_UNSPECIFIED, one, one), types.ErrInvalidOrder)
	require.Error(t, e.placeErr(e.alice, buy, 2*one, 600*one), "not enough tUSDC")
	e.conserved(t)

	p := types.DefaultParams()
	p.MaxOpenOrdersPerOwner = 2
	require.NoError(t, e.keeper.Params.Set(e.ctx, p))
	e.place(t, e.alice, buy, 500_000, one)
	e.place(t, e.alice, buy, 400_000, one)
	require.ErrorIs(t, e.placeErr(e.alice, buy, 300_000, one), types.ErrTooManyOrders)

	gov, _ := e.addressCodec.BytesToString(e.keeper.GetAuthority())
	_, err := e.ms.SetMarketEnabled(e.ctx, &types.MsgSetMarketEnabled{Authority: gov, MarketId: e.market, Enabled: false})
	require.NoError(t, err)
	require.ErrorIs(t, e.placeErr(e.bob, sell, 500_000, one), types.ErrMarketDisabled)
	_, err = e.ms.CancelOrder(e.ctx, &types.MsgCancelOrder{Owner: e.alice.String(), OrderId: 1})
	require.NoError(t, err, "cancel still works on a disabled market")
	e.conserved(t)
}

func TestGenesisRoundTripKeepsTheBook(t *testing.T) {
	e := setup(t)
	e.place(t, e.alice, sell, 1_000_000, 3*one)
	e.place(t, e.bob, buy, 900_000, 2*one)
	g, err := e.keeper.ExportGenesis(e.ctx)
	require.NoError(t, err)
	require.NoError(t, g.Validate())
	require.Len(t, g.Orders, 2)
	require.Equal(t, uint64(3), g.NextOrderId)
	require.Equal(t, uint64(2), g.NextMarketId)

	f := initFixture(t)
	require.NoError(t, f.keeper.InitGenesis(f.ctx, *g))
	b, err := keeper.NewQueryServerImpl(f.keeper).Book(f.ctx, &types.QueryBookRequest{MarketId: 1})
	require.NoError(t, err)
	require.Equal(t, []types.BookLevel{lvl(900_000, 2*one, 1)}, b.Bids)
	require.Equal(t, []types.BookLevel{lvl(1_000_000, 3*one, 1)}, b.Asks)
	again, err := f.keeper.ExportGenesis(f.ctx)
	require.NoError(t, err)
	require.Equal(t, g, again)
}
