package keeper_test

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/buynnex-corp/byx/x/lojas/keeper"
	"github.com/buynnex-corp/byx/x/lojas/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/gogoproto/proto"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

func TestMerchantRequestScopeConflictAndGenesis(t *testing.T) {
	f := initFixture(t)
	server := keeper.NewMsgServerImpl(f.keeper)
	creator, err := f.addressCodec.BytesToString([]byte("signerAddr__________________"))
	require.NoError(t, err)
	other, err := f.addressCodec.BytesToString([]byte("anotherSigner_______________"))
	require.NoError(t, err)
	msg := &types.MsgCreateMerchantV2{Creator: creator, Nome: "QA", RequestId: "request-1"}
	first, err := server.CreateMerchantV2(f.ctx, msg)
	require.NoError(t, err)
	ctx := sdk.UnwrapSDKContext(f.ctx).WithEventManager(sdk.NewEventManager())
	before, err := f.keeper.ExportGenesis(ctx)
	require.NoError(t, err)
	retry, err := server.CreateMerchantV2(ctx, msg)
	require.NoError(t, err)
	require.Equal(t, first, retry)
	require.Empty(t, ctx.EventManager().Events())
	changed := *msg
	changed.Nome = "changed"
	_, err = server.CreateMerchantV2(ctx, &changed)
	require.ErrorIs(t, err, types.ErrIdempotencyConflict)
	after, err := f.keeper.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Equal(t, before, after)
	require.Empty(t, ctx.EventManager().Events())
	changed = *msg
	changed.Creator = other
	second, err := server.CreateMerchantV2(ctx, &changed)
	require.NoError(t, err)
	require.NotEqual(t, first.Id, second.Id)
	changed = *msg
	changed.RequestId = "request-2"
	third, err := server.CreateMerchantV2(ctx, &changed)
	require.NoError(t, err)
	require.NotEqual(t, first.Id, third.Id)
	for _, id := range []string{"", " ", " request", "trailing ", "tab\t", "não-ascii", "id/with/slash", string(make([]byte, 129))} {
		changed.RequestId = id
		_, err = server.CreateMerchantV2(ctx, &changed)
		require.ErrorIs(t, err, sdkerrors.ErrInvalidRequest)
	}
	genesis, err := f.keeper.ExportGenesis(ctx)
	require.NoError(t, err)
	require.NoError(t, genesis.Validate())
	require.Len(t, genesis.MerchantRequests, 3)
	g := initFixture(t)
	require.NoError(t, g.keeper.InitGenesis(g.ctx, *genesis))
	again, err := keeper.NewMsgServerImpl(g.keeper).CreateMerchantV2(g.ctx, msg)
	require.NoError(t, err)
	require.Equal(t, first, again)
	exported, err := g.keeper.ExportGenesis(g.ctx)
	require.NoError(t, err)
	require.Equal(t, genesis, exported)
	_, err = keeper.NewMsgServerImpl(g.keeper).DeleteMerchant(g.ctx, &types.MsgDeleteMerchant{Creator: creator, Id: first.Id})
	require.NoError(t, err)
	tombstone, err := g.keeper.ExportGenesis(g.ctx)
	require.NoError(t, err)
	require.NoError(t, tombstone.Validate())
	h := initFixture(t)
	require.NoError(t, h.keeper.InitGenesis(h.ctx, *tombstone))
	_, err = keeper.NewMsgServerImpl(h.keeper).CreateMerchantV2(h.ctx, msg)
	require.ErrorIs(t, err, sdkerrors.ErrInvalidRequest)
}

func TestMerchantV2GRPCRetry(t *testing.T) {
	f := initFixture(t)
	listener := bufconn.Listen(64 * 1024)
	server := grpc.NewServer(grpc.UnaryInterceptor(func(_ context.Context, req interface{}, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		return handler(f.ctx, req)
	}))
	types.RegisterMsgServer(server, keeper.NewMsgServerImpl(f.keeper))
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)
	t.Cleanup(func() { _ = listener.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	conn, err := grpc.DialContext(ctx, "passthrough:///synthetic-v2", grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }), grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	creator, err := f.addressCodec.BytesToString([]byte("signerAddr__________________"))
	require.NoError(t, err)
	client := types.NewMsgClient(conn)
	msg := &types.MsgCreateMerchantV2{Creator: creator, Nome: "QA", RequestId: "grpc-v2"}
	first, err := client.CreateMerchantV2(ctx, msg)
	require.NoError(t, err)
	retry, err := client.CreateMerchantV2(ctx, msg)
	require.NoError(t, err)
	require.Equal(t, first.Id, retry.Id)
	msg.Nome = "changed"
	_, err = client.CreateMerchantV2(ctx, msg)
	require.ErrorContains(t, err, types.ErrIdempotencyConflict.Error())
	state, err := f.keeper.ExportGenesis(f.ctx)
	require.NoError(t, err)
	require.Len(t, state.MerchantList, 1)
	require.Len(t, state.MerchantRequests, 1)
}

func TestMerchantV1LegacyAndOldGenesis(t *testing.T) {
	f := initFixture(t)
	old := types.DefaultGenesis()
	require.NoError(t, old.Validate())
	require.NoError(t, f.keeper.InitGenesis(f.ctx, *old))
	creator, err := f.addressCodec.BytesToString([]byte("signerAddr__________________"))
	require.NoError(t, err)
	server := keeper.NewMsgServerImpl(f.keeper)
	msg := &types.MsgCreateMerchant{Creator: creator, Nome: "same legacy name"}
	first, err := server.CreateMerchant(f.ctx, msg)
	require.NoError(t, err)
	second, err := server.CreateMerchant(f.ctx, msg)
	require.NoError(t, err)
	require.NotEqual(t, first.Id, second.Id)
	genesis, err := f.keeper.ExportGenesis(f.ctx)
	require.NoError(t, err)
	require.NoError(t, genesis.Validate())
	require.Empty(t, genesis.MerchantRequests)
}

func TestMerchantLegacyWireDecoding(t *testing.T) {
	old := &types.MsgCreateMerchant{Creator: "QA", Nome: "legacy"}
	wire, err := proto.Marshal(old)
	require.NoError(t, err)
	var decoded types.MsgCreateMerchant
	require.NoError(t, proto.Unmarshal(wire, &decoded))
	require.Equal(t, old.Creator, decoded.Creator)
}
