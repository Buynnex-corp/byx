package app

import (
	"encoding/json"
	"math/rand"
	"testing"
	"time"

	"cosmossdk.io/log"
	lojastypes "github.com/buynnex-corp/byx/x/lojas/types"
	paymenttypes "github.com/buynnex-corp/byx/x/payments/types"
	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func TestPaymentsGenesisReconstructionDeterminism(t *testing.T) {
	newApp := func() *App {
		return New(log.NewNopLogger(), dbm.NewMemDB(), nil, true, viper.New(), baseapp.SetChainID(CanonicalChainID))
	}
	first := newApp()
	key := secp256k1.GenPrivKeyFromSecret([]byte("BYX payment genesis synthetic QA"))
	addr := sdk.AccAddress(key.PubKey().Address())
	validators, err := simtestutil.CreateRandomValidatorSet()
	require.NoError(t, err)
	genesis, err := simtestutil.GenesisStateWithValSet(first.AppCodec(), first.DefaultGenesis(), validators,
		[]authtypes.GenesisAccount{authtypes.NewBaseAccountWithAddress(addr)},
		banktypes.Balance{Address: addr.String(), Coins: sdk.NewCoins(sdk.NewInt64Coin("ubyx", 1_000_000))})
	require.NoError(t, err)
	merchant := lojastypes.DefaultGenesis()
	merchant.MerchantList = []lojastypes.Merchant{{Id: 1, Creator: addr.String(), Nome: "QA", Saldo: "0", KycStatus: "pending"}}
	merchant.MerchantCount = 2
	genesis[lojastypes.ModuleName] = first.AppCodec().MustMarshalJSON(merchant)
	payments := paymenttypes.DefaultGenesis()
	for i, status := range []paymenttypes.PaymentStatus{paymenttypes.PaymentStatus_PAYMENT_STATUS_PENDING, paymenttypes.PaymentStatus_PAYMENT_STATUS_PAID, paymenttypes.PaymentStatus_PAYMENT_STATUS_EXPIRED} {
		payments.PaymentRequests = append(payments.PaymentRequests, paymenttypes.PaymentRequest{Id: uint64(i + 1), LojaId: 1, AmountUbyx: 1000, Status: status, CreatedAtUnix: 1_700_000_000, ExpiresAtUnix: 1_700_001_000})
	}
	// Reconstruct an earlier export whose collections counter remained zero.
	genesis[paymenttypes.ModuleName] = first.AppCodec().MustMarshalJSON(payments)
	encodedGenesis, err := json.Marshal(genesis)
	require.NoError(t, err)
	var reference *abci.ResponseFinalizeBlock
	var referenceState *paymenttypes.GenesisState
	for _, app := range []*App{first, newApp()} {
		_, err := app.InitChain(&abci.RequestInitChain{ChainId: CanonicalChainID, Time: time.Unix(1_700_000_000, 0).UTC(), AppStateBytes: encodedGenesis})
		require.NoError(t, err)
		ctx := app.NewContextLegacy(false, cmtproto.Header{ChainID: CanonicalChainID, Height: 1, Time: time.Unix(1_700_000_001, 0).UTC()})
		require.EqualValues(t, 4, app.PaymentsKeeper.GetNextPaymentRequestID(ctx))
		account := app.AuthKeeper.GetAccount(ctx, addr)
		msg := &paymenttypes.MsgCreatePaymentRequest{Creator: addr.String(), LojaId: 1, AmountUbyx: 500, Memo: "new after import", ExpiresInSeconds: 600}
		tx, err := simtestutil.GenSignedMockTx(rand.New(rand.NewSource(1)), app.TxConfig(), []sdk.Msg{msg}, sdk.NewCoins(sdk.NewInt64Coin("ubyx", 1000)), 300_000, CanonicalChainID, []uint64{account.GetAccountNumber()}, []uint64{0}, key)
		require.NoError(t, err)
		encoded, err := app.TxConfig().TxEncoder()(tx)
		require.NoError(t, err)
		block, err := app.FinalizeBlock(&abci.RequestFinalizeBlock{Height: 1, Time: ctx.BlockTime(), Txs: [][]byte{encoded}})
		require.NoError(t, err)
		require.Zero(t, block.TxResults[0].Code)
		_, err = app.Commit()
		require.NoError(t, err)
		ctx = app.NewContextLegacy(true, cmtproto.Header{Height: 2})
		state, err := app.PaymentsKeeper.ExportGenesis(ctx)
		require.NoError(t, err)
		require.NoError(t, state.Validate())
		require.Len(t, state.PaymentRequests, 4)
		require.EqualValues(t, 4, state.PaymentRequests[3].Id)
		require.EqualValues(t, 5, state.PaymentRequestCount)
		if reference == nil {
			reference, referenceState = block, state
		} else {
			require.Equal(t, reference.AppHash, block.AppHash)
			require.Equal(t, reference.TxResults, block.TxResults)
			require.Equal(t, referenceState, state)
		}
	}
}
