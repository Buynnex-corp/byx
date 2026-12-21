package app

import (
	"testing"

	feesplittypes "github.com/buynnex-corp/byx/x/feesplit/types"
	abci "github.com/cometbft/cometbft/abci/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	"github.com/stretchr/testify/require"
)

func TestFeesplitDistributionConservation(t *testing.T) {
	addr := sdk.AccAddress(bytesOf(0x55))
	app, ctx := initTestApp(t,
		[]authtypes.GenesisAccount{authtypes.NewBaseAccountWithAddress(addr)},
		[]banktypes.Balance{{Address: addr.String(), Coins: sdk.NewCoins(sdk.NewInt64Coin("ubyx", 1000))}})
	supplyBefore := app.BankKeeper.GetSupply(ctx, "ubyx").Amount
	require.NoError(t, app.BankKeeper.SendCoinsFromAccountToModule(ctx, addr, authtypes.FeeCollectorName, sdk.NewCoins(sdk.NewInt64Coin("ubyx", 1000))))
	require.NoError(t, app.FeesplitKeeper.BeginBlocker(ctx))
	moduleBalance := func(name string) int64 {
		return app.BankKeeper.GetBalance(ctx, authtypes.NewModuleAddress(name), "ubyx").Amount.Int64()
	}
	require.EqualValues(t, 600, moduleBalance(authtypes.FeeCollectorName))
	require.EqualValues(t, 300, moduleBalance(feesplittypes.TreasuryModuleAccount))
	require.EqualValues(t, 100, supplyBefore.Sub(app.BankKeeper.GetSupply(ctx, "ubyx").Amount).Int64())
	require.EqualValues(t, 1000, moduleBalance(authtypes.FeeCollectorName)+moduleBalance(feesplittypes.TreasuryModuleAccount)+100)
	validators, err := app.StakingKeeper.GetAllValidators(ctx)
	require.NoError(t, err)
	require.Len(t, validators, 1)
	consAddr, err := validators[0].GetConsAddr()
	require.NoError(t, err)
	tax, err := app.DistrKeeper.GetCommunityTax(ctx)
	require.NoError(t, err)
	require.Equal(t, "0.020000000000000000", tax.String())
	require.NoError(t, app.DistrKeeper.AllocateTokens(ctx, 1, []abci.VoteInfo{{Validator: abci.Validator{Address: consAddr, Power: 1}}}))
	pool, err := app.DistrKeeper.FeePool.Get(ctx)
	require.NoError(t, err)
	valAddr, err := app.StakingKeeper.ValidatorAddressCodec().StringToBytes(validators[0].OperatorAddress)
	require.NoError(t, err)
	rewards, err := app.DistrKeeper.GetValidatorOutstandingRewards(ctx, valAddr)
	require.NoError(t, err)
	require.Equal(t, "12.000000000000000000", pool.CommunityPool.AmountOf("ubyx").String())
	require.Equal(t, "588.000000000000000000", rewards.Rewards.AmountOf("ubyx").String())
	require.EqualValues(t, 600, moduleBalance(distrtypes.ModuleName))
	require.Zero(t, moduleBalance(authtypes.FeeCollectorName))
	require.Equal(t, "600.000000000000000000", pool.CommunityPool.AmountOf("ubyx").Add(rewards.Rewards.AmountOf("ubyx")).String())
}
