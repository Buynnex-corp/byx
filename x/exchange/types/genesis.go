package types

import (
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// DefaultGenesis returns the default genesis state: sem pares (cada rede cria os seus), ids a partir de 1.
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params:       DefaultParams(),
		NextMarketId: 1,
		NextOrderId:  1,
	}
}

// Validate performs basic genesis state validation returning an error upon any failure.
func (gs GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	if gs.NextMarketId == 0 || gs.NextOrderId == 0 {
		return fmt.Errorf("next ids start at 1")
	}
	markets := map[uint64]Market{}
	pairs := map[string]bool{}
	for _, m := range gs.Markets {
		if m.Id == 0 || m.Id >= gs.NextMarketId {
			return fmt.Errorf("market id %d out of range", m.Id)
		}
		if _, dup := markets[m.Id]; dup {
			return fmt.Errorf("duplicate market id %d", m.Id)
		}
		if err := m.ValidateShape(); err != nil {
			return fmt.Errorf("market %d: %w", m.Id, err)
		}
		pair := m.BaseDenom + "/" + m.QuoteDenom
		if pairs[pair] {
			return fmt.Errorf("duplicate pair %s", pair)
		}
		pairs[pair] = true
		markets[m.Id] = m
	}
	ids := map[uint64]bool{}
	for _, o := range gs.Orders {
		if o.Id == 0 || o.Id >= gs.NextOrderId || ids[o.Id] {
			return fmt.Errorf("order id %d invalid or duplicated", o.Id)
		}
		ids[o.Id] = true
		m, ok := markets[o.MarketId]
		if !ok {
			return fmt.Errorf("order %d: unknown market %d", o.Id, o.MarketId)
		}
		if _, err := sdk.AccAddressFromBech32(o.Owner); err != nil {
			return fmt.Errorf("order %d: owner: %w", o.Id, err)
		}
		if !ValidSide(o.Side) || o.Remaining == 0 || o.Remaining > o.Quantity || o.Remaining%m.LotSize != 0 || o.Price == 0 || o.Price%m.TickSize != 0 {
			return fmt.Errorf("order %d: invalid fields", o.Id)
		}
		if _, err := m.Notional(o.Remaining, o.Price); err != nil {
			return fmt.Errorf("order %d: %w", o.Id, err)
		}
	}
	return nil
}
