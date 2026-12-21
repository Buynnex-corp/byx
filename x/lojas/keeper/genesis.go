// x/lojas/keeper/genesis.go
package keeper

import (
	"context"
	"errors"

	"github.com/buynnex-corp/byx/x/lojas/types"

	"cosmossdk.io/collections"
	"cosmossdk.io/store/prefix"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// InitGenesis inicializa o estado do módulo a partir do genesis.
func (k Keeper) InitGenesis(ctx context.Context, genState types.GenesisState) error {
	sdkCtx := sdk.UnwrapSDKContext(ctx)

	// 1) Params: se vier vazio, usa defaults; em seguida grava.
	params := genState.Params
	if (params == types.Params{}) {
		params = types.DefaultParams()
	}
	if err := k.ParamsStore.Set(sdkCtx, params); err != nil {
		return err
	}

	// 2) Merchants
	var maxID uint64
	for _, elem := range genState.MerchantList {
		if err := k.SetMerchant(sdkCtx, elem); err != nil {
			return err
		}
		if elem.Id > maxID {
			maxID = elem.Id
		}
		if elem.Creator != "" {
			k.SetMerchantByCreator(sdkCtx, elem.Creator, elem.Id)
		}
	}

	// 3) Sequência de IDs
	nextID := genState.MerchantCount
	if nextID == 0 {
		if maxID == 0 && len(genState.MerchantList) == 0 {
			nextID = 1
		} else {
			nextID = maxID + 1
		}
	}
	k.SetNextMerchantID(sdkCtx, nextID)
	for _, record := range genState.MerchantRequests {
		k.setMerchantRequest(sdkCtx, record)
	}

	// 4) Vendas, contadores e donos de lojas apagadas
	for _, sale := range genState.Sales {
		if err := k.storeSale(sdkCtx, sale); err != nil {
			return err
		}
	}
	if genState.SalesCount > 0 {
		if err := k.SalesCount.Set(sdkCtx, genState.SalesCount); err != nil {
			return err
		}
	}
	for _, c := range genState.DailyCashback {
		if err := k.DailyCashbackByLoja.Set(sdkCtx, collections.Join(c.LojaId, c.Day), c.TotalUbyx); err != nil {
			return err
		}
	}
	for _, d := range genState.DeletedMerchants {
		k.setDeletedMerchant(sdkCtx, d)
	}

	return nil
}

// ExportGenesis exporta o estado do módulo para o genesis.
func (k Keeper) ExportGenesis(ctx context.Context) (*types.GenesisState, error) {
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	genesis := types.DefaultGenesis()

	// Params
	p, err := k.ParamsStore.Get(sdkCtx)
	if err != nil {
		return nil, err
	}
	genesis.Params = p

	// Merchants
	store := prefix.NewStore(k.getStore(sdkCtx), types.MerchantKeyPrefix)
	iter := store.Iterator(nil, nil)
	defer iter.Close()

	for ; iter.Valid(); iter.Next() {
		var merchant types.Merchant
		k.cdc.MustUnmarshal(iter.Value(), &merchant)
		genesis.MerchantList = append(genesis.MerchantList, merchant)
	}

	// Sequência
	genesis.MerchantCount = k.GetNextMerchantID(sdkCtx)
	requests := prefix.NewStore(k.getStore(sdkCtx), types.MerchantRequestPrefix)
	requestIter := requests.Iterator(nil, nil)
	defer requestIter.Close()
	for ; requestIter.Valid(); requestIter.Next() {
		var record types.MerchantRequest
		k.cdc.MustUnmarshal(requestIter.Value(), &record)
		genesis.MerchantRequests = append(genesis.MerchantRequests, record)
	}

	if err := k.Sales.Walk(sdkCtx, nil, func(_ uint64, sale types.Sale) (bool, error) {
		genesis.Sales = append(genesis.Sales, sale)
		return false, nil
	}); err != nil {
		return nil, err
	}
	if genesis.SalesCount, err = k.SalesCount.Get(sdkCtx); err != nil && !errors.Is(err, collections.ErrNotFound) {
		return nil, err
	}
	if err := k.DailyCashbackByLoja.Walk(sdkCtx, nil, func(key collections.Pair[uint64, uint64], total uint64) (bool, error) {
		genesis.DailyCashback = append(genesis.DailyCashback, types.DailyCashback{LojaId: key.K1(), Day: key.K2(), TotalUbyx: total})
		return false, nil
	}); err != nil {
		return nil, err
	}
	deleted := prefix.NewStore(k.getStore(sdkCtx), types.DeletedMerchantPrefix).Iterator(nil, nil)
	defer deleted.Close()
	for ; deleted.Valid(); deleted.Next() {
		genesis.DeletedMerchants = append(genesis.DeletedMerchants, types.DeletedMerchant{Id: sdk.BigEndianToUint64(deleted.Key()), Owner: string(deleted.Value())})
	}

	return genesis, nil
}
