package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/buynnex-corp/byx/x/lojas/keeper"
	"github.com/buynnex-corp/byx/x/lojas/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func TestTransferirByx(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)
	sdkCtx := sdk.UnwrapSDKContext(f.ctx)

	owner, err := f.addressCodec.BytesToString([]byte{1, 1, 1, 1, 1})
	require.NoError(t, err)
	operator, err := f.addressCodec.BytesToString([]byte{2, 2, 2, 2, 2})
	require.NoError(t, err)
	other, err := f.addressCodec.BytesToString([]byte{3, 3, 3, 3, 3})
	require.NoError(t, err)
	admin, err := f.addressCodec.BytesToString([]byte{4, 4, 4, 4, 4})
	require.NoError(t, err)

	params := types.DefaultParams()
	params.FaucetAdmin = admin
	require.NoError(t, f.keeper.ParamsStore.Set(sdkCtx, params))

	require.NoError(t, f.keeper.SetMerchant(sdkCtx, types.Merchant{
		Id:              1,
		Creator:         owner,
		OperatorAddress: operator,
		Saldo:           "100",
	}))
	require.NoError(t, f.keeper.SetMerchant(sdkCtx, types.Merchant{
		Id:              2,
		Creator:         other,
		OperatorAddress: other,
		Saldo:           "10",
	}))

	t.Run("terceiro tenta transferir: falha", func(t *testing.T) {
		_, err := ms.TransferirByx(f.ctx, &types.MsgTransferirByx{
			Creator:       other,
			DeLojistaId:   "1",
			ParaLojistaId: "2",
			Valor:         "1",
		})
		require.ErrorIs(t, err, sdkerrors.ErrUnauthorized)
	})

	t.Run("sem operador terceiro segue bloqueado", func(t *testing.T) {
		from, err := f.keeper.GetMerchant(f.ctx, 1)
		require.NoError(t, err)
		from.OperatorAddress = ""
		require.NoError(t, f.keeper.SetMerchant(sdkCtx, from))

		_, err = ms.TransferirByx(f.ctx, &types.MsgTransferirByx{
			Creator:       other,
			DeLojistaId:   "1",
			ParaLojistaId: "2",
			Valor:         "1",
		})
		require.ErrorIs(t, err, sdkerrors.ErrUnauthorized)

		// restaura para os próximos casos deste teste.
		from.OperatorAddress = operator
		require.NoError(t, f.keeper.SetMerchant(sdkCtx, from))
	})

	// A transferência move moedas reais da conta do dono: a assinatura de outra pessoa não serve.
	// O caminho que dá certo está em app/foundation_test.go, com x/bank de verdade.
	for name, signer := range map[string]string{"operador": operator, "admin do faucet": admin} {
		t.Run(name+" não gasta a conta do dono", func(t *testing.T) {
			_, err := ms.TransferirByx(f.ctx, &types.MsgTransferirByx{Creator: signer, DeLojistaId: "1", ParaLojistaId: "2", Valor: "1"})
			require.ErrorIs(t, err, sdkerrors.ErrUnauthorized)
		})
	}

	t.Run("lojista inexistente: falha", func(t *testing.T) {
		_, err := ms.TransferirByx(f.ctx, &types.MsgTransferirByx{
			Creator:       owner,
			DeLojistaId:   "1",
			ParaLojistaId: "9999",
			Valor:         "1",
		})
		require.ErrorIs(t, err, sdkerrors.ErrKeyNotFound)
	})

	t.Run("fromID == toID: falha", func(t *testing.T) {
		_, err := ms.TransferirByx(f.ctx, &types.MsgTransferirByx{
			Creator:       owner,
			DeLojistaId:   "1",
			ParaLojistaId: "1",
			Valor:         "1",
		})
		require.ErrorIs(t, err, sdkerrors.ErrInvalidRequest)
	})
}
