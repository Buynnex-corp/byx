package types_test

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/stretchr/testify/require"

	"github.com/buynnex-corp/byx/x/exchange/types"
)

func market() types.Market {
	return types.Market{Id: 1, BaseDenom: "ubyx", QuoteDenom: "utusdc", LotSize: 1000, TickSize: 1000, PriceScale: 1_000_000, MinNotional: 100_000, Enabled: true}
}

func TestGenesisState_Validate(t *testing.T) {
	owner := sdk.AccAddress(authtypes.NewModuleAddress("someone")).String()
	order := types.Order{Id: 1, MarketId: 1, Owner: owner, Side: types.Side_SIDE_BUY, Price: 500_000, Quantity: 2000, Remaining: 1000}
	with := func(f func(g *types.GenesisState)) *types.GenesisState {
		g := types.DefaultGenesis()
		g.Markets = []types.Market{market()}
		g.Orders = []types.Order{order}
		g.NextMarketId, g.NextOrderId = 2, 2
		f(g)
		return g
	}
	tests := []struct {
		desc     string
		genState *types.GenesisState
		valid    bool
	}{
		{"default is valid", types.DefaultGenesis(), true},
		{"a market with an order", with(func(*types.GenesisState) {}), true},
		{"empty state has no ids", &types.GenesisState{}, false},
		{"same denom on both sides", with(func(g *types.GenesisState) { g.Markets[0].QuoteDenom = "ubyx" }), false},
		{"lot × tick not a multiple of the scale", with(func(g *types.GenesisState) { g.Markets[0].TickSize = 7 }), false},
		{"duplicated pair", with(func(g *types.GenesisState) {
			m := market()
			m.Id = 2
			g.Markets = append(g.Markets, m)
			g.NextMarketId = 3
		}), false},
		{"order on unknown market", with(func(g *types.GenesisState) { g.Orders[0].MarketId = 9 }), false},
		{"order id beyond next", with(func(g *types.GenesisState) { g.NextOrderId = 1 }), false},
		{"remaining above quantity", with(func(g *types.GenesisState) { g.Orders[0].Remaining = 3000 }), false},
		{"price off the tick", with(func(g *types.GenesisState) { g.Orders[0].Price = 500_001 }), false},
		{"fee above 1%", with(func(g *types.GenesisState) { g.Params.TakerFeeBps = 101 }), false},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			err := tc.genState.Validate()
			if tc.valid {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}

func TestNotionalIsExact(t *testing.T) {
	m := market()
	n, err := m.Notional(1500_000, 1_234_000) // 1,5 BYX a 1,234 tUSDC
	require.NoError(t, err)
	require.Equal(t, uint64(1_851_000), n)
	require.Error(t, m.CheckOrder(1_000_000, 50_000), "below min notional")
	require.Error(t, m.CheckOrder(1_000_500, 1_000_000), "off tick")
	require.Error(t, m.CheckOrder(1_000_000, 1_000_500), "off lot")
	require.NoError(t, m.CheckOrder(1_000_000, 1_000_000))
}
