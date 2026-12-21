package keeper

import (
	"context"

	"cosmossdk.io/collections"
	"cosmossdk.io/store/prefix"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/buynnex-corp/byx/x/payments/types"
)

// InitGenesis initializes the module's state from a provided genesis state.
func (k Keeper) InitGenesis(ctx context.Context, genState types.GenesisState) error {
	params := genState.Params
	if (params == types.Params{}) {
		params = types.DefaultParams()
	}
	if err := k.Params.Set(ctx, params); err != nil {
		return err
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	nextID := genState.PaymentRequestCount
	for _, pr := range genState.PaymentRequests {
		if err := k.PaymentRequests.Set(ctx, pr.Id, pr); err != nil {
			return err
		}
		if err := k.PaymentRequestsByLoja.Set(ctx, collections.Join(pr.LojaId, pr.Id)); err != nil {
			return err
		}
		k.SetPaymentRequest(sdkCtx, pr)
		k.AddPaymentRequestToLojaIndex(sdkCtx, pr.LojaId, pr.Id)
		k.indexPending(sdkCtx, pr)
		if pr.Id >= nextID {
			nextID = pr.Id + 1
		}
	}

	k.SetNextPaymentRequestID(sdkCtx, nextID)
	if err := k.PaymentRequestSeq.Set(ctx, nextID); err != nil {
		return err
	}

	return nil
}

// ExportGenesis returns the module's exported genesis.
func (k Keeper) ExportGenesis(ctx context.Context) (*types.GenesisState, error) {
	var err error

	genesis := types.DefaultGenesis()
	genesis.Params, err = k.Params.Get(ctx)
	if err != nil {
		return nil, err
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	store := prefix.NewStore(k.getStore(sdkCtx), types.PaymentRequestKeyPrefix)
	iterator := store.Iterator(nil, nil)
	defer iterator.Close()
	for ; iterator.Valid(); iterator.Next() {
		var pr types.PaymentRequest
		k.cdc.MustUnmarshal(iterator.Value(), &pr)
		genesis.PaymentRequests = append(genesis.PaymentRequests, pr)
	}
	genesis.PaymentRequestCount = k.GetNextPaymentRequestID(sdkCtx)

	return genesis, nil
}
