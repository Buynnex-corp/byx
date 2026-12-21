package keeper

import (
	"testing"

	"github.com/buynnex-corp/byx/x/certificados/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/stretchr/testify/require"
)

func TestCertificateWhitespaceRejectedWithoutIssuanceSideEffects(t *testing.T) {
	for _, serial := range []string{"", " ", "\t", "\n", " \t\r\n "} {
		t.Run(serial, func(t *testing.T) {
			f := initFixture(t)
			require.NoError(t, f.keeper.InitGenesis(f.ctx, *types.DefaultGenesis()))
			require.NoError(t, f.keeper.CertificateCount.Set(f.ctx, 0))
			creator, err := f.addressCodec.BytesToString(f.issuerAddr)
			require.NoError(t, err)
			before, err := f.keeper.ExportGenesis(f.ctx)
			require.NoError(t, err)
			bankBefore := f.bank.balances[creator]
			ctx := sdk.UnwrapSDKContext(f.ctx).WithEventManager(sdk.NewEventManager())
			response, err := NewMsgServerImpl(f.keeper).IssueCertificate(ctx, &types.MsgIssueCertificate{Creator: creator, MerchantId: 1, SerialHash: serial})
			require.Nil(t, response)
			require.ErrorIs(t, err, sdkerrors.ErrInvalidRequest)
			after, err := f.keeper.ExportGenesis(ctx)
			require.NoError(t, err)
			require.Equal(t, before, after)
			require.Equal(t, bankBefore, f.bank.balances[creator])
			require.Zero(t, f.bank.moduleBalances[types.ModuleName])
			require.Empty(t, ctx.EventManager().Events())
		})
	}
}

func TestCertificateValidSerialGenesisRoundtrip(t *testing.T) {
	f := initFixture(t)
	creator, err := f.addressCodec.BytesToString(f.issuerAddr)
	require.NoError(t, err)
	response, err := NewMsgServerImpl(f.keeper).IssueCertificate(f.ctx, &types.MsgIssueCertificate{Creator: creator, MerchantId: 1, SerialHash: "  VALID  ", ImageUri: "qa://local", ImageSha256: "QA", ImageSeed: "QA"})
	require.NoError(t, err)
	state, err := f.keeper.ExportGenesis(f.ctx)
	require.NoError(t, err)
	require.NoError(t, state.Validate())
	require.Equal(t, "valid", state.Certificates[0].SerialHash)
	g := initFixture(t)
	require.NoError(t, g.keeper.InitGenesis(g.ctx, *state))
	exported, err := g.keeper.ExportGenesis(g.ctx)
	require.NoError(t, err)
	require.Equal(t, state, exported)
	require.Equal(t, response.Id, exported.Certificates[0].Id)
}
