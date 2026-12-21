package app

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/stretchr/testify/require"

	lojastypes "github.com/buynnex-corp/byx/x/lojas/types"
)

// Synthetic genesis: the balance below is test data, not a network or a distribution plan.
// It checks the state of a started chain, not the genesis of any real network.
func TestSyntheticGenesisBaseDenomAndNoInflation(t *testing.T) {
	const synthetic = int64(12_345)
	addr := sdk.AccAddress(bytesOf(9))
	app, ctx := initTestApp(t, accounts(addr), []banktypes.Balance{fund(addr, synthetic)})

	require.Equal(t, synthetic, app.BankKeeper.GetBalance(ctx, addr, lojastypes.BaseDenom).Amount.Int64())
	supply := app.BankKeeper.GetSupply(ctx, lojastypes.BaseDenom).Amount.Int64()
	require.GreaterOrEqual(t, supply, synthetic)
	require.Less(t, supply, lojastypes.SupplyCapBYX)

	params, err := app.MintKeeper.Params.Get(ctx)
	require.NoError(t, err)
	minter, err := app.MintKeeper.Minter.Get(ctx)
	require.NoError(t, err)
	require.Equal(t, lojastypes.BaseDenom, params.MintDenom)
	require.True(t, minter.Inflation.IsZero())
	require.True(t, params.InflationRateChange.IsZero())
	require.True(t, params.InflationMax.IsZero())
	require.True(t, params.InflationMin.IsZero())
}
