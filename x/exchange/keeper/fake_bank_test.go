package keeper_test

import (
	"context"
	"fmt"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
)

// fakeBank guarda saldos por endereço e recusa gastar mais do que existe, como o x/bank.
type fakeBank struct {
	balances map[string]sdk.Coins
}

func newFakeBank() *fakeBank { return &fakeBank{balances: map[string]sdk.Coins{}} }

func (b *fakeBank) mint(addr sdk.AccAddress, c sdk.Coins) {
	b.balances[addr.String()] = b.balances[addr.String()].Add(c...)
}

func (b *fakeBank) balance(addr sdk.AccAddress, denom string) int64 {
	return b.balances[addr.String()].AmountOf(denom).Int64()
}

func (b *fakeBank) module(name string, denom string) int64 {
	return b.balance(authtypes.NewModuleAddress(name), denom)
}

func (b *fakeBank) total(denom string) sdkmath.Int {
	t := sdkmath.ZeroInt()
	for _, c := range b.balances {
		t = t.Add(c.AmountOf(denom))
	}
	return t
}

func (b *fakeBank) send(from, to sdk.AccAddress, amt sdk.Coins) error {
	have := b.balances[from.String()]
	left, neg := have.SafeSub(amt...)
	if neg {
		return fmt.Errorf("insufficient funds: %s < %s", have, amt)
	}
	b.balances[from.String()] = left
	b.balances[to.String()] = b.balances[to.String()].Add(amt...)
	return nil
}

func (b *fakeBank) SpendableCoins(_ context.Context, a sdk.AccAddress) sdk.Coins {
	return b.balances[a.String()]
}

func (b *fakeBank) SendCoinsFromAccountToModule(_ context.Context, from sdk.AccAddress, m string, amt sdk.Coins) error {
	return b.send(from, authtypes.NewModuleAddress(m), amt)
}

func (b *fakeBank) SendCoinsFromModuleToAccount(_ context.Context, m string, to sdk.AccAddress, amt sdk.Coins) error {
	return b.send(authtypes.NewModuleAddress(m), to, amt)
}

func (b *fakeBank) SendCoinsFromModuleToModule(_ context.Context, from, to string, amt sdk.Coins) error {
	return b.send(authtypes.NewModuleAddress(from), authtypes.NewModuleAddress(to), amt)
}

func (b *fakeBank) HasSupply(_ context.Context, denom string) bool {
	return b.total(denom).IsPositive()
}
