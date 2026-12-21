package app

import (
	"fmt"
	"slices"

	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	mintkeeper "github.com/cosmos/cosmos-sdk/x/mint/keeper"
)

// O teto de 1.000.000.000 BYX é garantido por três barreiras independentes:
//
//  1. Nenhuma conta de módulo tem a permissão de emitir (moduleAccPerms), então x/bank recusa MintCoins.
//  2. O x/mint roda noMint: mudar os parâmetros de inflação por governança não tem efeito.
//  3. A gênese e cada bloco conferem o total (checkGenesisSupply e EndBlock de x/lojas); acima do teto a rede para.
//
// O que isto não cobre: validadores que, em conjunto, passem a rodar outro binário. Nenhum código impede isso.

// noMint substitui a emissão por inflação do x/mint.
var noMint mintkeeper.MintFn = func(sdk.Context, *mintkeeper.Keeper) error { return nil }

// checkGenesisSupply recusa uma gênese acima do teto ou com contas de módulo que tragam permissões próprias.
func (app *App) checkGenesisSupply(ctx sdk.Context) error {
	if err := app.LojasKeeper.AssertSupplyCap(ctx); err != nil {
		return err
	}
	perms := GetMaccPerms()
	var bad error
	app.AuthKeeper.IterateAccounts(ctx, func(acc sdk.AccountI) bool {
		if m, ok := acc.(sdk.ModuleAccountI); ok {
			for _, p := range m.GetPermissions() {
				if p == authtypes.Minter || !slices.Contains(perms[m.GetName()], p) {
					bad = fmt.Errorf("genesis gives module account %q the permission %q", m.GetName(), p)
					return true
				}
			}
		}
		return false
	})
	return bad
}

// syncModuleAccountPermissions regrava nas contas existentes as permissões que o código define.
func (app *App) syncModuleAccountPermissions(ctx sdk.Context) {
	perms := GetMaccPerms()
	names := make([]string, 0, len(perms))
	for name := range perms {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		acc, ok := app.AuthKeeper.GetAccount(ctx, authtypes.NewModuleAddress(name)).(*authtypes.ModuleAccount)
		if ok && !slices.Equal(acc.Permissions, perms[name]) {
			acc.Permissions = perms[name]
			app.AuthKeeper.SetModuleAccount(ctx, acc)
		}
	}
}
