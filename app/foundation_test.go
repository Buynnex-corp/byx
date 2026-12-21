package app

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"cosmossdk.io/log"
	sdkmath "cosmossdk.io/math"
	abci "github.com/cometbft/cometbft/abci/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"

	certkeeper "github.com/buynnex-corp/byx/x/certificados/keeper"
	certtypes "github.com/buynnex-corp/byx/x/certificados/types"
	lojaskeeper "github.com/buynnex-corp/byx/x/lojas/keeper"
	lojastypes "github.com/buynnex-corp/byx/x/lojas/types"
	paymentskeeper "github.com/buynnex-corp/byx/x/payments/keeper"
	paymentstypes "github.com/buynnex-corp/byx/x/payments/types"
)

// forceMint simula um módulo futuro que ganhe a permissão de emitir: só assim um teste passa do teto.
func forceMint(t *testing.T, app *App, ctx sdk.Context, coin sdk.Coin) {
	t.Helper()
	acc := app.AuthKeeper.GetModuleAccount(ctx, minttypes.ModuleName).(*authtypes.ModuleAccount)
	acc.Permissions = []string{authtypes.Minter}
	app.AuthKeeper.SetModuleAccount(ctx, acc)
	require.NoError(t, app.BankKeeper.MintCoins(ctx, minttypes.ModuleName, sdk.NewCoins(coin)))
}

func enableCashback(t *testing.T, app *App, ctx sdk.Context, ids ...uint64) {
	t.Helper()
	p, err := app.LojasKeeper.ParamsStore.Get(ctx)
	require.NoError(t, err)
	p.CashbackEnabled = true
	require.NoError(t, app.LojasKeeper.ParamsStore.Set(ctx, p))
	gov := authtypes.NewModuleAddress(govtypes.ModuleName).String()
	for _, id := range ids {
		_, err := lojaskeeper.NewMsgServerImpl(app.LojasKeeper).SetMerchantKyc(ctx, &lojastypes.MsgSetMerchantKyc{Authority: gov, Id: id, KycStatus: "approved"})
		require.NoError(t, err)
	}
}

func fund(addr sdk.AccAddress, amount int64) banktypes.Balance {
	return banktypes.Balance{Address: addr.String(), Coins: sdk.NewCoins(sdk.NewInt64Coin("ubyx", amount))}
}

func accounts(addrs ...sdk.AccAddress) (out []authtypes.GenesisAccount) {
	for _, a := range addrs {
		out = append(out, authtypes.NewBaseAccountWithAddress(a))
	}
	return
}

// Via 1: nenhum módulo, pelo nome, consegue criar moeda.
func TestNoModuleAccountCanMint(t *testing.T) {
	app, ctx := initTestApp(t, accounts(sdk.AccAddress(bytesOf(99))), nil)
	before := app.BankKeeper.GetSupply(ctx, "ubyx")
	for name, perms := range GetMaccPerms() {
		require.False(t, slices.Contains(perms, authtypes.Minter), name)
		require.Panics(t, func() {
			_ = app.BankKeeper.MintCoins(ctx, name, sdk.NewCoins(sdk.NewInt64Coin("ubyx", 1)))
		}, name)
	}
	require.Equal(t, before, app.BankKeeper.GetSupply(ctx, "ubyx"))
}

// Via 2: governança liga 100% de inflação e nada é emitido.
func TestGovernanceInflationMintsNothing(t *testing.T) {
	app, ctx := initTestApp(t, accounts(sdk.AccAddress(bytesOf(99))), nil)
	one := sdkmath.LegacyOneDec()
	gov := authtypes.NewModuleAddress(govtypes.ModuleName).String()
	p, err := app.MintKeeper.Params.Get(ctx)
	require.NoError(t, err)
	require.True(t, p.InflationMax.IsZero(), "default genesis must not announce inflation")
	p.InflationMax, p.InflationMin, p.InflationRateChange = one, one, one
	_, err = app.MsgServiceRouter().Handler(&minttypes.MsgUpdateParams{})(ctx, &minttypes.MsgUpdateParams{Authority: gov, Params: p})
	require.NoError(t, err)
	require.NoError(t, app.MintKeeper.Minter.Set(ctx, minttypes.NewMinter(one, sdkmath.LegacyNewDec(1_000_000_000_000_000))))
	before := app.BankKeeper.GetSupply(ctx, "ubyx")
	for i := 0; i < 5; i++ {
		ctx = ctx.WithBlockHeight(ctx.BlockHeight() + 1).WithBlockTime(ctx.BlockTime().Add(time.Hour))
		_, err := app.ModuleManager.BeginBlock(ctx)
		require.NoError(t, err)
	}
	require.Equal(t, before, app.BankKeeper.GetSupply(ctx, "ubyx"))
}

func initChainErr(t *testing.T, mutate func(*App, map[string]json.RawMessage), balances ...banktypes.Balance) (err error) {
	t.Helper()
	app := New(log.NewNopLogger(), dbm.NewMemDB(), nil, true, viper.New(), fauxMerkleModeOpt, baseapp.SetChainID(SimAppChainID))
	vals, err := simtestutil.CreateRandomValidatorSet()
	require.NoError(t, err)
	gen, err := simtestutil.GenesisStateWithValSet(app.AppCodec(), app.DefaultGenesis(), vals, accounts(sdk.AccAddress(bytesOf(9))), balances...)
	require.NoError(t, err)
	if mutate != nil {
		mutate(app, gen)
	}
	bz, err := json.Marshal(gen)
	require.NoError(t, err)
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	_, err = app.InitChain(&abci.RequestInitChain{AppStateBytes: bz, ChainId: SimAppChainID, Time: time.Unix(1_700_000_000, 0)})
	return err
}

// Via 3: gênese acima do teto ou com uma conta de módulo que já traga a permissão.
func TestGenesisCannotBreakTheCap(t *testing.T) {
	addr := sdk.AccAddress(bytesOf(9))
	require.NoError(t, initChainErr(t, nil, fund(addr, 1)))
	require.ErrorContains(t, initChainErr(t, nil, fund(addr, lojastypes.SupplyCapBYX)), "supply cap exceeded")

	for _, name := range []string{minttypes.ModuleName, "backdoor"} {
		err := initChainErr(t, func(app *App, gen map[string]json.RawMessage) {
			var auth authtypes.GenesisState
			app.AppCodec().MustUnmarshalJSON(gen[authtypes.ModuleName], &auth)
			accs, err := authtypes.UnpackAccounts(auth.Accounts)
			require.NoError(t, err)
			accs = append(accs, authtypes.NewEmptyModuleAccount(name, authtypes.Minter))
			auth.Accounts, err = authtypes.PackAccounts(accs)
			require.NoError(t, err)
			gen[authtypes.ModuleName] = app.AppCodec().MustMarshalJSON(&auth)
		})
		require.ErrorContains(t, err, "permission \"minter\"", name)
	}
}

// Via 4: uma rede antiga, cuja conta de emissão já estava gravada com a permissão, perde-a no upgrade.
func TestUpgradeRemovesMintPermission(t *testing.T) {
	owner, payer := sdk.AccAddress(bytesOf(1)), sdk.AccAddress(bytesOf(2))
	app, ctx := initTestApp(t, accounts(owner, payer), []banktypes.Balance{fund(payer, 5_000)})
	forceMint(t, app, ctx, sdk.NewInt64Coin("ubyx", 1)) // deixa a permissão antiga gravada
	require.NoError(t, app.LojasKeeper.SetMerchant(ctx, lojastypes.Merchant{Id: 1, Creator: owner.String(), Saldo: "999", KycStatus: "approved"}))
	ms := paymentskeeper.NewMsgServerImpl(app.PaymentsKeeper)
	pr, err := ms.CreatePaymentRequest(ctx, &paymentstypes.MsgCreatePaymentRequest{Creator: owner.String(), LojaId: 1, AmountUbyx: 700})
	require.NoError(t, err)
	_, err = ms.PayPaymentRequest(ctx, &paymentstypes.MsgPayPaymentRequest{Creator: payer.String(), RequestId: pr.Id})
	require.NoError(t, err)

	require.True(t, app.UpgradeKeeper.HasHandler(UpgradeFoundation))
	require.False(t, app.UpgradeKeeper.HasHandler("v2-exchange"), "older networks must pass through the intermediate binary")
	require.NoError(t, app.migrateFoundation(ctx))
	require.Panics(t, func() {
		_ = app.BankKeeper.MintCoins(ctx, minttypes.ModuleName, sdk.NewCoins(sdk.NewInt64Coin("ubyx", 1)))
	})
	m, err := app.LojasKeeper.GetMerchant(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, "pending", m.KycStatus, "self-declared approvals do not survive")
	require.Equal(t, "700", m.TotalRecebidoUbyx)
	require.Equal(t, "0", m.Saldo)
	require.NoError(t, app.migrateFoundation(ctx), "running twice changes nothing")
}

// Última barreira: se um módulo futuro emitir acima do teto, o bloco não fecha.
func TestBlockAboveCapIsRejected(t *testing.T) {
	app, ctx := initTestApp(t, accounts(sdk.AccAddress(bytesOf(99))), nil)
	left := sdkmath.NewInt(lojastypes.SupplyCapBYX).Sub(app.BankKeeper.GetSupply(ctx, "ubyx").Amount)
	forceMint(t, app, ctx, sdk.NewCoin("ubyx", left))
	_, err := app.ModuleManager.EndBlock(ctx)
	require.NoError(t, err, "exactly the cap is allowed")
	forceMint(t, app, ctx, sdk.NewInt64Coin("ubyx", 1))
	_, err = app.ModuleManager.EndBlock(ctx)
	require.ErrorContains(t, err, "supply cap exceeded")
}

// O ataque provado no diagnóstico: uma conta, 5 lojas, 100 vendas falsas.
func TestCashbackSybilGetsNothing(t *testing.T) {
	thief, friend := sdk.AccAddress(bytesOf(3)), sdk.AccAddress(bytesOf(4))
	reserve := authtypes.NewModuleAddress(lojastypes.ModuleName)
	attack := func(app *App, ctx sdk.Context) {
		ms := lojaskeeper.NewMsgServerImpl(app.LojasKeeper)
		for shop := 1; shop <= 5; shop++ {
			_, err := ms.CreateMerchant(ctx, &lojastypes.MsgCreateMerchant{Creator: thief.String(), Nome: "fake"})
			require.NoError(t, err)
			for i := 0; i < 20; i++ {
				_, _ = ms.RegistrarVenda(ctx, &lojastypes.MsgRegistrarVenda{Creator: thief.String(), LojaId: fmt.Sprint(shop), ValorEmCentavos: 4_000, Cliente: friend.String()})
			}
		}
	}
	balances := []banktypes.Balance{fund(reserve, 100_000_000)}
	app, ctx := initTestApp(t, accounts(thief, friend), balances)
	attack(app, ctx)
	require.Zero(t, app.BankKeeper.GetBalance(ctx, friend, "ubyx").Amount.Int64(), "cashback is off by default")

	app, ctx = initTestApp(t, accounts(thief, friend), balances)
	on := lojastypes.DefaultParams()
	on.CashbackEnabled = true
	_, err := lojaskeeper.NewMsgServerImpl(app.LojasKeeper).UpdateParams(ctx, &lojastypes.MsgUpdateParams{Authority: authtypes.NewModuleAddress(govtypes.ModuleName).String(), Params: on})
	require.Error(t, err, "not even governance can turn it on yet")

	// Daqui em diante o teste força o parâmetro no estado, para provar as camadas seguintes.
	enableCashback(t, app, ctx)
	attack(app, ctx)
	require.Zero(t, app.BankKeeper.GetBalance(ctx, friend, "ubyx").Amount.Int64(), "unapproved shops earn nothing")

	// Pior caso: lojas aprovadas que fraudam. A perda fica presa ao orçamento diário da rede.
	enableCashback(t, app, ctx, 1, 2, 3, 4, 5)
	p, err := app.LojasKeeper.ParamsStore.Get(ctx)
	require.NoError(t, err)
	p.MaxCashbackDailyTotalUbyx, p.LimitsEnabled = 1_000_000, false
	require.NoError(t, app.LojasKeeper.ParamsStore.Set(ctx, p))
	ms := lojaskeeper.NewMsgServerImpl(app.LojasKeeper)
	for i := 0; i < 100; i++ {
		_, _ = ms.RegistrarVenda(ctx, &lojastypes.MsgRegistrarVenda{Creator: thief.String(), LojaId: fmt.Sprint(i%5 + 1), ValorEmCentavos: 4_000, Cliente: friend.String()})
	}
	require.EqualValues(t, 1_000_000, app.BankKeeper.GetBalance(ctx, friend, "ubyx").Amount.Int64())
	r, err := ms.RegistrarVenda(ctx.WithBlockTime(ctx.BlockTime().Add(24*time.Hour)), &lojastypes.MsgRegistrarVenda{Creator: thief.String(), LojaId: "1", ValorEmCentavos: 4_000, Cliente: thief.String()})
	require.NoError(t, err)
	require.Zero(t, r.CashbackUbyx, "the shop owner is never an eligible customer")
}

func TestTransferirMovesRealCoins(t *testing.T) {
	a, b := sdk.AccAddress(bytesOf(5)), sdk.AccAddress(bytesOf(6))
	app, ctx := initTestApp(t, accounts(a, b), []banktypes.Balance{fund(a, 1_000)})
	ms := lojaskeeper.NewMsgServerImpl(app.LojasKeeper)
	for _, o := range []sdk.AccAddress{a, b} {
		_, err := ms.CreateMerchant(ctx, &lojastypes.MsgCreateMerchant{Creator: o.String(), Nome: "n"})
		require.NoError(t, err)
	}
	_, err := ms.TransferirByx(ctx, &lojastypes.MsgTransferirByx{Creator: a.String(), DeLojistaId: "1", ParaLojistaId: "2", Valor: "400"})
	require.NoError(t, err)
	_, err = ms.TransferirByx(ctx, &lojastypes.MsgTransferirByx{Creator: a.String(), DeLojistaId: "1", ParaLojistaId: "2", Valor: "601"})
	require.Error(t, err)
	for id, want := range map[uint64]string{1: "600", 2: "400"} {
		r, err := app.LojasKeeper.Merchant(ctx, &lojastypes.QueryGetMerchantRequest{Id: id})
		require.NoError(t, err)
		require.Equal(t, want, r.Merchant.Saldo)
	}
	require.EqualValues(t, 600, app.BankKeeper.GetBalance(ctx, a, "ubyx").Amount.Int64())
}

func TestCertificateStaysRevocable(t *testing.T) {
	owner, customer := sdk.AccAddress(bytesOf(7)), sdk.AccAddress(bytesOf(8))
	app, ctx := initTestApp(t, accounts(owner, customer), []banktypes.Balance{fund(owner, 100_000_000)})
	lm, cm := lojaskeeper.NewMsgServerImpl(app.LojasKeeper), certkeeper.NewMsgServerImpl(app.CertificadosKeeper)
	_, err := lm.CreateMerchant(ctx, &lojastypes.MsgCreateMerchant{Creator: owner.String(), Nome: "n"})
	require.NoError(t, err)
	ids := []uint64{}
	for i := 0; i < 2; i++ {
		r, err := cm.IssueCertificate(ctx, &certtypes.MsgIssueCertificate{Creator: owner.String(), MerchantId: 1, Owner: customer.String(), Category: "c", Brand: "b", Model: "m", SerialHash: fmt.Sprintf("%064d", 1), ImageUri: "u", ImageSha256: fmt.Sprintf("%064d", 2), ImageSeed: "s"})
		require.NoError(t, err)
		ids = append(ids, r.Id)
	}
	// módulo congelado e loja apagada
	p, err := app.CertificadosKeeper.ParamsStore.Get(ctx)
	require.NoError(t, err)
	p.Enabled = false
	require.NoError(t, app.CertificadosKeeper.ParamsStore.Set(ctx, p))
	_, err = cm.IssueCertificate(ctx, &certtypes.MsgIssueCertificate{Creator: owner.String(), MerchantId: 1, Owner: customer.String(), Category: "c", Brand: "b", Model: "m", SerialHash: fmt.Sprintf("%064d", 1), ImageUri: "u", ImageSha256: fmt.Sprintf("%064d", 2), ImageSeed: "s"})
	require.ErrorIs(t, err, certtypes.ErrModuleDisabled)
	_, err = lm.DeleteMerchant(ctx, &lojastypes.MsgDeleteMerchant{Creator: owner.String(), Id: 1})
	require.NoError(t, err)

	_, err = cm.RevokeCertificate(ctx, &certtypes.MsgRevokeCertificate{Creator: customer.String(), CertificateId: ids[0]})
	require.ErrorIs(t, err, certtypes.ErrNotMerchantOwner)
	for _, id := range ids {
		_, err = cm.RevokeCertificate(ctx, &certtypes.MsgRevokeCertificate{Creator: owner.String(), CertificateId: id, Reason: "recall"})
		require.NoError(t, err)
	}

	// vendas, contadores e donos apagados sobrevivem à exportação
	gs, err := app.LojasKeeper.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Len(t, gs.DeletedMerchants, 1)
	gs.Sales, gs.SalesCount = []lojastypes.Sale{{Id: 1, LojaId: 1, Creator: owner.String(), ValorEmCentavos: 10}}, 1
	gs.DailyCashback = []lojastypes.DailyCashback{{LojaId: 0, Day: 20260101, TotalUbyx: 5}}
	require.NoError(t, gs.Validate())
	app2, ctx2 := initTestApp(t, accounts(sdk.AccAddress(bytesOf(99))), nil)
	require.NoError(t, app2.LojasKeeper.InitGenesis(ctx2, *gs))
	again, err := app2.LojasKeeper.ExportGenesis(ctx2)
	require.NoError(t, err)
	require.Equal(t, gs, again)
}
