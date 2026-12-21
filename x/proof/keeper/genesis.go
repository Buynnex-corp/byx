package keeper

import (
	"context"

	"cosmossdk.io/collections"

	"github.com/buynnex-corp/byx/x/proof/types"
)

// InitGenesis initializes the module's state from a provided genesis state.
func (k Keeper) InitGenesis(ctx context.Context, gs types.GenesisState) error {
	if err := gs.Validate(); err != nil {
		return err
	}
	if err := k.Params.Set(ctx, gs.Params); err != nil {
		return err
	}
	if err := k.NextIssuerID.Set(ctx, gs.NextIssuerId); err != nil {
		return err
	}
	if err := k.NextBatchID.Set(ctx, gs.NextBatchId); err != nil {
		return err
	}
	for _, i := range gs.Issuers {
		if err := k.Issuers.Set(ctx, i.Id, i); err != nil {
			return err
		}
	}
	for _, a := range gs.Attestations {
		addr, err := k.addressCodec.StringToBytes(a.Attester)
		if err != nil {
			return err
		}
		if err := k.Attestations.Set(ctx, collections.Join(a.IssuerId, addr), a); err != nil {
			return err
		}
	}
	for _, b := range gs.Batches {
		if err := k.storeBatch(ctx, b); err != nil {
			return err
		}
	}
	for _, l := range gs.StatusLists {
		if err := k.StatusLists.Set(ctx, collections.Join(l.IssuerId, l.ListId), l); err != nil {
			return err
		}
	}
	return nil
}

// ExportGenesis returns the module's exported genesis.
func (k Keeper) ExportGenesis(ctx context.Context) (*types.GenesisState, error) {
	gs := types.DefaultGenesis()
	var err error
	if gs.Params, err = k.Params.Get(ctx); err != nil {
		return nil, err
	}
	if gs.NextIssuerId, err = k.NextIssuerID.Peek(ctx); err != nil {
		return nil, err
	}
	if gs.NextBatchId, err = k.NextBatchID.Peek(ctx); err != nil {
		return nil, err
	}
	if err := k.Issuers.Walk(ctx, nil, func(_ uint64, v types.Issuer) (bool, error) {
		gs.Issuers = append(gs.Issuers, v)
		return false, nil
	}); err != nil {
		return nil, err
	}
	if err := k.Attestations.Walk(ctx, nil, func(_ collections.Pair[uint64, []byte], v types.Attestation) (bool, error) {
		gs.Attestations = append(gs.Attestations, v)
		return false, nil
	}); err != nil {
		return nil, err
	}
	if err := k.Batches.Walk(ctx, nil, func(_ uint64, v types.Batch) (bool, error) {
		gs.Batches = append(gs.Batches, v)
		return false, nil
	}); err != nil {
		return nil, err
	}
	err = k.StatusLists.Walk(ctx, nil, func(_ collections.Pair[uint64, uint64], v types.StatusList) (bool, error) {
		gs.StatusLists = append(gs.StatusLists, v)
		return false, nil
	})
	return gs, err
}

func (k Keeper) storeBatch(ctx context.Context, b types.Batch) error {
	if err := k.Batches.Set(ctx, b.Id, b); err != nil {
		return err
	}
	if err := k.BatchByRoot.Set(ctx, collections.Join(b.IssuerId, b.Root), b.Id); err != nil {
		return err
	}
	return k.BatchByIssuer.Set(ctx, collections.Join(b.IssuerId, b.Id))
}
