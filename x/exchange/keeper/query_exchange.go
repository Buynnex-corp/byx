package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/buynnex-corp/byx/x/exchange/types"
)

const (
	defaultDepth = 20
	maxDepth     = 100
)

func (q queryServer) Markets(ctx context.Context, req *types.QueryMarketsRequest) (*types.QueryMarketsResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}
	var out []types.Market
	if err := q.k.Markets.Walk(ctx, nil, func(_ uint64, m types.Market) (bool, error) {
		out = append(out, m)
		return false, nil
	}); err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}
	return &types.QueryMarketsResponse{Markets: out}, nil
}

func (q queryServer) Order(ctx context.Context, req *types.QueryOrderRequest) (*types.QueryOrderResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}
	o, err := q.k.Orders.Get(ctx, req.OrderId)
	if errors.Is(err, collections.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "order not found")
	} else if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}
	return &types.QueryOrderResponse{Order: o}, nil
}

func (q queryServer) OrdersByOwner(ctx context.Context, req *types.QueryOrdersByOwnerRequest) (*types.QueryOrdersByOwnerResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}
	owner, err := q.k.addressCodec.StringToBytes(req.Owner)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid owner")
	}
	ids, page, err := query.CollectionPaginate(ctx, q.k.ByOwner, req.Pagination,
		func(key collections.Pair[[]byte, uint64], _ collections.NoValue) (uint64, error) {
			return key.K2(), nil
		},
		query.WithCollectionPaginationPairPrefix[[]byte, uint64](owner))
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}
	out := make([]types.Order, 0, len(ids))
	for _, id := range ids {
		o, err := q.k.Orders.Get(ctx, id)
		if err != nil {
			return nil, status.Error(codes.Internal, "internal error")
		}
		out = append(out, o)
	}
	return &types.QueryOrdersByOwnerResponse{Orders: out, Pagination: page}, nil
}

func (q queryServer) Book(ctx context.Context, req *types.QueryBookRequest) (*types.QueryBookResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}
	if ok, err := q.k.Markets.Has(ctx, req.MarketId); err != nil || !ok {
		return nil, status.Error(codes.NotFound, "market not found")
	}
	depth := req.Depth
	if depth == 0 {
		depth = defaultDepth
	}
	depth = min(depth, maxDepth)
	bids, err := q.k.levels(ctx, req.MarketId, types.Side_SIDE_BUY, depth)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}
	asks, err := q.k.levels(ctx, req.MarketId, types.Side_SIDE_SELL, depth)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}
	return &types.QueryBookResponse{Bids: bids, Asks: asks}, nil
}

// levels soma as ordens por preço, do melhor para o pior, até depth níveis.
func (k Keeper) levels(ctx context.Context, marketID uint64, side types.Side, depth uint32) ([]types.BookLevel, error) {
	it, err := k.Book.Iterate(ctx, collections.NewPrefixedTripleRange[uint64, uint64, uint64](types.BookSide(marketID, side)))
	if err != nil {
		return nil, err
	}
	defer it.Close()
	var out []types.BookLevel
	for ; it.Valid(); it.Next() {
		key, err := it.Key()
		if err != nil {
			return nil, err
		}
		o, err := k.Orders.Get(ctx, key.K3())
		if err != nil {
			return nil, err
		}
		if n := len(out); n > 0 && out[n-1].Price == o.Price {
			out[n-1].Quantity += o.Remaining
			out[n-1].Orders++
			continue
		}
		if uint32(len(out)) == depth {
			break
		}
		out = append(out, types.BookLevel{Price: o.Price, Quantity: o.Remaining, Orders: 1})
	}
	return out, nil
}
