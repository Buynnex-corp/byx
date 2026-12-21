package keeper

import (
	"context"

	"github.com/buynnex-corp/byx/x/exchange/types"
)

// InitGenesis initializes the module's state from a provided genesis state. Os índices (livro e dono) são refeitos a partir das ordens.
func (k Keeper) InitGenesis(ctx context.Context, genState types.GenesisState) error {
	if err := k.Params.Set(ctx, genState.Params); err != nil {
		return err
	}
	for _, m := range genState.Markets {
		if err := k.Markets.Set(ctx, m.Id, m); err != nil {
			return err
		}
	}
	for _, o := range genState.Orders {
		owner, err := k.addressCodec.StringToBytes(o.Owner)
		if err != nil {
			return err
		}
		if err := k.rest(ctx, owner, o); err != nil {
			return err
		}
	}
	if err := k.NextMarketID.Set(ctx, max(genState.NextMarketId, 1)); err != nil {
		return err
	}
	return k.NextOrderID.Set(ctx, max(genState.NextOrderId, 1))
}

// ExportGenesis returns the module's exported genesis.
func (k Keeper) ExportGenesis(ctx context.Context) (*types.GenesisState, error) {
	var err error
	genesis := types.DefaultGenesis()
	if genesis.Params, err = k.Params.Get(ctx); err != nil {
		return nil, err
	}
	if err := k.Markets.Walk(ctx, nil, func(_ uint64, m types.Market) (bool, error) {
		genesis.Markets = append(genesis.Markets, m)
		return false, nil
	}); err != nil {
		return nil, err
	}
	if err := k.Orders.Walk(ctx, nil, func(_ uint64, o types.Order) (bool, error) {
		genesis.Orders = append(genesis.Orders, o)
		return false, nil
	}); err != nil {
		return nil, err
	}
	if genesis.NextMarketId, err = k.NextMarketID.Peek(ctx); err != nil {
		return nil, err
	}
	if genesis.NextOrderId, err = k.NextOrderID.Peek(ctx); err != nil {
		return nil, err
	}
	genesis.NextMarketId = max(genesis.NextMarketId, 1)
	genesis.NextOrderId = max(genesis.NextOrderId, 1)
	return genesis, nil
}
