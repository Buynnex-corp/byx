// Portions of this file derive from application templates of IBC-Go (MIT) and Cosmos EVM evmd (Apache-2.0).
// Modified for BYX. See NOTICE and THIRD_PARTY_NOTICES.md.

package app

import (
	"context"
	"fmt"

	sdkmath "cosmossdk.io/math"
	storetypes "cosmossdk.io/store/types"
	upgradetypes "cosmossdk.io/x/upgrade/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"

	prooftypes "github.com/buynnex-corp/byx/x/proof/types"
)

// UpgradeFoundation fecha a emissão de moeda, corrige pagamentos e lojas e liga o x/proof.
// Só parte de uma rede que já passou pelo v2-exchange: quem ainda não passou precisa antes do binário
// intermediário (commit 55affbf). Por isso o v2 não está registrado aqui e este binário se recusa a executá-lo.
const UpgradeFoundation = "v3-foundation"

func (app *App) registerUpgrades() {
	app.UpgradeKeeper.SetUpgradeHandler(UpgradeFoundation, func(ctx context.Context, _ upgradetypes.Plan, fromVM module.VersionMap) (module.VersionMap, error) {
		vm, err := app.ModuleManager.RunMigrations(ctx, app.Configurator(), fromVM)
		if err != nil {
			return nil, err
		}
		return vm, app.migrateFoundation(sdk.UnwrapSDKContext(ctx))
	})

	info, err := app.UpgradeKeeper.ReadUpgradeInfoFromDisk()
	if err != nil {
		panic(fmt.Errorf("read upgrade info: %w", err))
	}
	if info.Name == UpgradeFoundation && !app.UpgradeKeeper.IsSkipHeight(info.Height) {
		app.SetStoreLoader(upgradetypes.UpgradeStoreLoader(info.Height, &storetypes.StoreUpgrades{Added: []string{prooftypes.StoreKey}}))
	}
}

// migrateFoundation ajusta o estado de uma rede que já rodava a versão anterior.
func (app *App) migrateFoundation(ctx sdk.Context) error {
	// A permissão de emitir fica gravada na conta; tirá-la só da configuração não bastaria.
	app.syncModuleAccountPermissions(ctx)
	zero := sdkmath.LegacyZeroDec()
	if err := app.MintKeeper.Minter.Set(ctx, minttypes.NewMinter(zero, zero)); err != nil {
		return err
	}
	mintParams, err := app.MintKeeper.Params.Get(ctx)
	if err != nil {
		return err
	}
	mintParams.InflationRateChange, mintParams.InflationMax, mintParams.InflationMin = zero, zero, zero
	if err := app.MintKeeper.Params.Set(ctx, mintParams); err != nil {
		return err
	}

	paid, err := app.PaymentsKeeper.Reindex(ctx)
	if err != nil {
		return err
	}
	lojas, err := app.LojasKeeper.ExportGenesis(ctx)
	if err != nil {
		return err
	}
	for _, m := range lojas.MerchantList {
		// Até aqui o próprio lojista escolhia o estado; nenhuma aprovação antiga vale.
		m.KycStatus, m.Saldo, m.TotalRecebidoUbyx = "pending", "0", "0"
		if total, ok := paid[m.Id]; ok {
			m.TotalRecebidoUbyx = total.String()
		}
		if err := app.LojasKeeper.SetMerchant(ctx, m); err != nil {
			return err
		}
	}
	return app.LojasKeeper.AssertSupplyCap(ctx)
}
