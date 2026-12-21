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
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

func TestCreateLojistaDeprecatedWithoutStateChanges(t *testing.T) {
	f := initFixture(t)
	server := keeper.NewMsgServerImpl(f.keeper)
	creator, err := f.addressCodec.BytesToString([]byte("signerAddr__________________"))
	require.NoError(t, err)
	_, err = server.CreateMerchant(f.ctx, &types.MsgCreateMerchant{Creator: creator, Nome: "QA"})
	require.NoError(t, err)
	before, err := f.keeper.MerchantAll(f.ctx, &types.QueryAllMerchantRequest{})
	require.NoError(t, err)
	sdkCtx := sdk.UnwrapSDKContext(f.ctx).WithEventManager(sdk.NewEventManager())
	nextID := f.keeper.GetNextMerchantID(sdkCtx)
	for _, msg := range []*types.MsgCreateLojista{
		{Creator: creator, Nome: "QA", Endereco: "QA", Cpfcnpj: "TEST ONLY", Telefone: "TEST ONLY"},
		{Creator: "invalid"},
		nil,
	} {
		response, err := server.CreateLojista(sdkCtx, msg)
		require.Nil(t, response)
		require.ErrorIs(t, err, sdkerrors.ErrNotSupported)
		require.Contains(t, err.Error(), "use CreateMerchant")
	}
	after, err := f.keeper.MerchantAll(sdkCtx, &types.QueryAllMerchantRequest{})
	require.NoError(t, err)
	require.Equal(t, before, after)
	require.Equal(t, nextID, f.keeper.GetNextMerchantID(sdkCtx))
	require.Empty(t, sdkCtx.EventManager().Events())
}

func TestCreateLojistaDeprecatedGRPC(t *testing.T) {
	f := initFixture(t)
	listener := bufconn.Listen(64 * 1024)
	server := grpc.NewServer()
	types.RegisterMsgServer(server, keeper.NewMsgServerImpl(f.keeper))
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)
	t.Cleanup(func() { _ = listener.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	conn, err := grpc.DialContext(ctx, "passthrough:///synthetic", grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }), grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	nextID := f.keeper.GetNextMerchantID(sdk.UnwrapSDKContext(f.ctx))
	_, err = types.NewMsgClient(conn).CreateLojista(ctx, &types.MsgCreateLojista{Nome: "QA legacy"})
	require.ErrorContains(t, err, "CreateLojista is deprecated; use CreateMerchant")
	require.Equal(t, nextID, f.keeper.GetNextMerchantID(sdk.UnwrapSDKContext(f.ctx)))
	state, err := f.keeper.MerchantAll(f.ctx, &types.QueryAllMerchantRequest{})
	require.NoError(t, err)
	require.Empty(t, state.Merchant)
	require.Empty(t, sdk.UnwrapSDKContext(f.ctx).EventManager().Events())
}
