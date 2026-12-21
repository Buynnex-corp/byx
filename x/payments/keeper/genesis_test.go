package keeper_test

import (
	"testing"

	"github.com/buynnex-corp/byx/x/payments/keeper"
	"github.com/buynnex-corp/byx/x/payments/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
)

func TestGenesis(t *testing.T) {
	genesisState := types.GenesisState{
		Params: types.DefaultParams(),
	}

	f := initFixture(t)
	err := f.keeper.InitGenesis(f.ctx, genesisState)
	require.NoError(t, err)
	got, err := f.keeper.ExportGenesis(f.ctx)
	require.NoError(t, err)
	require.NotNil(t, got)

	require.EqualExportedValues(t, genesisState.Params, got.Params)
}

func TestGenesisRestoresRuntimePaymentIndexesAndCounter(t *testing.T) {
	f := initFixture(t)
	creator, err := f.addressCodec.BytesToString(f.merchantAddr)
	require.NoError(t, err)
	msg := &types.MsgCreatePaymentRequest{Creator: creator, LojaId: 1, AmountUbyx: 1500, Memo: "synthetic export", ExpiresInSeconds: 600}
	created, err := keeper.NewMsgServerImpl(f.keeper).CreatePaymentRequest(f.ctx, msg)
	require.NoError(t, err)
	state, err := f.keeper.ExportGenesis(f.ctx)
	require.NoError(t, err)
	require.NoError(t, state.Validate())
	require.Len(t, state.PaymentRequests, 1)
	require.Equal(t, created.Id+1, state.PaymentRequestCount)
	g := initFixture(t)
	require.NoError(t, g.keeper.InitGenesis(g.ctx, *state))
	query := keeper.NewQueryServerImpl(g.keeper)
	read, err := query.PaymentRequest(g.ctx, &types.QueryGetPaymentRequestRequest{Id: created.Id})
	require.NoError(t, err)
	require.Equal(t, state.PaymentRequests[0], *read.PaymentRequest)
	list, err := query.PaymentRequestsByLoja(g.ctx, &types.QueryPaymentRequestsByLojaRequest{LojaId: 1})
	require.NoError(t, err)
	require.Len(t, list.PaymentRequests, 1)
	require.Equal(t, created.Id, list.PaymentRequests[0].Id)
	retried, err := keeper.NewMsgServerImpl(g.keeper).CreatePaymentRequest(g.ctx, msg)
	require.NoError(t, err)
	require.Equal(t, created.Id, retried.Id)
	exported, err := g.keeper.ExportGenesis(g.ctx)
	require.NoError(t, err)
	require.Equal(t, state, exported)
	msg.Memo = "another synthetic request"
	next, err := keeper.NewMsgServerImpl(g.keeper).CreatePaymentRequest(g.ctx, msg)
	require.NoError(t, err)
	require.Equal(t, created.Id+1, next.Id)
	// Earlier exports omitted the runtime counter; derive it from imported IDs.
	state.PaymentRequestCount = 0
	h := initFixture(t)
	require.NoError(t, h.keeper.InitGenesis(h.ctx, *state))
	require.Equal(t, created.Id+1, h.keeper.GetNextPaymentRequestID(sdk.UnwrapSDKContext(h.ctx)))
}

func TestGenesisExportsPaidRuntimeState(t *testing.T) {
	f := initFixture(t)
	ctx := sdk.UnwrapSDKContext(f.ctx)
	paid := types.PaymentRequest{Id: 7, LojaId: 1, AmountUbyx: 1000, Status: types.PaymentStatus_PAYMENT_STATUS_PAID, Memo: "synthetic paid"}
	f.keeper.SetPaymentRequest(ctx, paid)
	f.keeper.SetNextPaymentRequestID(ctx, 8)
	state, err := f.keeper.ExportGenesis(f.ctx)
	require.NoError(t, err)
	require.Equal(t, []types.PaymentRequest{paid}, state.PaymentRequests)
	g := initFixture(t)
	require.NoError(t, g.keeper.InitGenesis(g.ctx, *state))
	read, err := keeper.NewQueryServerImpl(g.keeper).PaymentRequest(g.ctx, &types.QueryGetPaymentRequestRequest{Id: 7})
	require.NoError(t, err)
	require.Equal(t, paid, *read.PaymentRequest)
	exported, err := g.keeper.ExportGenesis(g.ctx)
	require.NoError(t, err)
	require.Equal(t, state, exported)
}
