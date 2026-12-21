package keeper

import (
	"context"
	"encoding/hex"

	"cosmossdk.io/collections"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/buynnex-corp/byx/x/proof/types"
)

var _ types.QueryServer = queryServer{}

// NewQueryServerImpl returns an implementation of the QueryServer interface.
func NewQueryServerImpl(k Keeper) types.QueryServer { return queryServer{k} }

type queryServer struct{ k Keeper }

func notFound(what string) error { return status.Error(codes.NotFound, what+" not found") }

func (q queryServer) Params(ctx context.Context, _ *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	p, err := q.k.Params.Get(ctx)
	return &types.QueryParamsResponse{Params: p}, err
}

func (q queryServer) Issuer(ctx context.Context, req *types.QueryIssuerRequest) (*types.QueryIssuerResponse, error) {
	i, err := q.k.Issuers.Get(ctx, req.GetId())
	if err != nil {
		return nil, notFound("issuer")
	}
	atts, err := q.k.activeAttestations(ctx, i.Id)
	if err != nil {
		return nil, err
	}
	level, err := q.k.Level(ctx, atts, sdk.UnwrapSDKContext(ctx).BlockTime().Unix())
	return &types.QueryIssuerResponse{Issuer: i, Attestations: atts, Level: level}, err
}

func (q queryServer) Batch(ctx context.Context, req *types.QueryBatchRequest) (*types.QueryBatchResponse, error) {
	b, err := q.k.Batches.Get(ctx, req.GetId())
	if err != nil {
		return nil, notFound("batch")
	}
	i, err := q.k.Issuers.Get(ctx, b.IssuerId)
	if err != nil {
		return nil, err
	}
	return &types.QueryBatchResponse{Batch: b, UnderReview: b.UnderReview(i)}, nil
}

func (q queryServer) BatchByRoot(ctx context.Context, req *types.QueryBatchByRootRequest) (*types.QueryBatchResponse, error) {
	root, err := hex.DecodeString(req.GetRootHex())
	if err != nil || len(root) != types.HashSize {
		return nil, status.Error(codes.InvalidArgument, "root_hex must have 64 hex characters")
	}
	id, err := q.k.BatchByRoot.Get(ctx, collections.Join(req.IssuerId, root))
	if err != nil {
		return nil, notFound("batch")
	}
	return q.Batch(ctx, &types.QueryBatchRequest{Id: id})
}

func (q queryServer) Batches(ctx context.Context, req *types.QueryBatchesRequest) (*types.QueryBatchesResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}
	out, page, err := query.CollectionPaginate(ctx, q.k.BatchByIssuer, req.Pagination,
		func(key collections.Pair[uint64, uint64], _ collections.NoValue) (types.Batch, error) {
			return q.k.Batches.Get(ctx, key.K2())
		}, query.WithCollectionPaginationPairPrefix[uint64, uint64](req.IssuerId))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &types.QueryBatchesResponse{Batches: out, Pagination: page}, nil
}

func (q queryServer) StatusList(ctx context.Context, req *types.QueryStatusListRequest) (*types.QueryStatusListResponse, error) {
	l, err := q.k.StatusLists.Get(ctx, collections.Join(req.GetIssuerId(), req.GetListId()))
	if err != nil {
		return nil, notFound("status list")
	}
	return &types.QueryStatusListResponse{StatusList: l}, nil
}
