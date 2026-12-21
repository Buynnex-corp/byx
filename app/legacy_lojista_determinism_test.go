package app

import (
	"encoding/json"
	"math/rand"
	"testing"
	"time"

	"cosmossdk.io/log"
	certtypes "github.com/buynnex-corp/byx/x/certificados/types"
	lojastypes "github.com/buynnex-corp/byx/x/lojas/types"
	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	slashingtypes "github.com/cosmos/cosmos-sdk/x/slashing/types"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func TestDeprecatedLojistaBlockDeterminism(t *testing.T) {
	newApp := func() *App {
		return New(log.NewNopLogger(), dbm.NewMemDB(), nil, true, viper.New(), baseapp.SetChainID("byx"))
	}
	first := newApp()
	key := secp256k1.GenPrivKeyFromSecret([]byte("BYX synthetic QA only"))
	addr := sdk.AccAddress(key.PubKey().Address())
	validators, err := simtestutil.CreateRandomValidatorSet()
	require.NoError(t, err)
	genesis, err := simtestutil.GenesisStateWithValSet(first.AppCodec(), first.DefaultGenesis(), validators,
		[]authtypes.GenesisAccount{authtypes.NewBaseAccountWithAddress(addr)},
		banktypes.Balance{Address: addr.String(), Coins: sdk.NewCoins(sdk.NewInt64Coin("ubyx", 1_000_000))})
	require.NoError(t, err)
	var slashing slashingtypes.GenesisState
	first.AppCodec().MustUnmarshalJSON(genesis[slashingtypes.ModuleName], &slashing)
	consAddr := sdk.ConsAddress(validators.Validators[0].Address)
	slashing.SigningInfos = []slashingtypes.SigningInfo{{Address: consAddr.String(), ValidatorSigningInfo: slashingtypes.NewValidatorSigningInfo(consAddr, 0, 0, time.Unix(0, 0).UTC(), false, 0)}}
	genesis[slashingtypes.ModuleName] = first.AppCodec().MustMarshalJSON(&slashing)
	genesisBytes, err := json.Marshal(genesis)
	require.NoError(t, err)
	apps := []*App{first, newApp()}
	var reference *abci.ResponseFinalizeBlock
	var secondReference *abci.ResponseFinalizeBlock
	for _, app := range apps {
		_, err := app.InitChain(&abci.RequestInitChain{ChainId: "byx", Time: time.Unix(1_700_000_000, 0).UTC(), AppStateBytes: genesisBytes})
		require.NoError(t, err)
		ctx := app.NewContextLegacy(false, cmtproto.Header{ChainID: "byx", Height: 1, Time: time.Unix(1_700_000_001, 0).UTC()})
		account := app.AuthKeeper.GetAccount(ctx, addr)
		messages := []sdk.Msg{
			&lojastypes.MsgCreateLojista{Creator: addr.String(), Nome: "QA legacy", Cpfcnpj: "TEST ONLY", Telefone: "TEST ONLY"},
			&lojastypes.MsgCreateMerchantV2{Creator: addr.String(), Nome: "QA modern", RequestId: "stable"},
			&lojastypes.MsgCreateMerchantV2{Creator: addr.String(), Nome: "QA modern", RequestId: "stable"},
			&lojastypes.MsgCreateMerchantV2{Creator: addr.String(), Nome: "changed", RequestId: "stable"},
			&certtypes.MsgIssueCertificate{Creator: addr.String(), MerchantId: 1, SerialHash: " \t\n "},
			&certtypes.MsgIssueCertificate{Creator: addr.String(), MerchantId: 1, SerialHash: " VALID ", ImageUri: "qa://local", ImageSha256: "QA", ImageSeed: "QA"},
			&banktypes.MsgSend{FromAddress: addr.String(), ToAddress: addr.String(), Amount: sdk.NewCoins(sdk.NewInt64Coin("ubyx", 1))},
		}
		var txs [][]byte
		for sequence, msg := range messages {
			chainID := "byx"
			if sequence == len(messages)-1 {
				chainID = "wrong-chain"
			}
			tx, err := simtestutil.GenSignedMockTx(rand.New(rand.NewSource(1)), app.TxConfig(), []sdk.Msg{msg},
				sdk.NewCoins(sdk.NewInt64Coin("ubyx", 1000)), 300_000, chainID,
				[]uint64{account.GetAccountNumber()}, []uint64{uint64(sequence)}, key)
			require.NoError(t, err)
			encoded, err := app.TxConfig().TxEncoder()(tx)
			require.NoError(t, err)
			txs = append(txs, encoded)
		}
		block, err := app.FinalizeBlock(&abci.RequestFinalizeBlock{Height: 1, Time: ctx.BlockTime(), Txs: txs})
		require.NoError(t, err)
		require.Len(t, block.TxResults, len(messages))
		require.Equal(t, sdkerrors.ErrNotSupported.ABCICode(), block.TxResults[0].Code)
		require.Contains(t, block.TxResults[0].Log, "use CreateMerchant")
		require.Zero(t, block.TxResults[1].Code)
		require.Zero(t, block.TxResults[2].Code)
		require.Equal(t, lojastypes.ErrIdempotencyConflict.ABCICode(), block.TxResults[3].Code)
		require.Equal(t, sdkerrors.ErrInvalidRequest.ABCICode(), block.TxResults[4].Code)
		require.Zero(t, block.TxResults[5].Code)
		require.NotZero(t, block.TxResults[6].Code)
		require.NotEmpty(t, block.AppHash)
		if reference == nil {
			reference = block
		} else {
			require.Equal(t, reference.AppHash, block.AppHash)
			require.Equal(t, reference.TxResults, block.TxResults)
		}
		_, err = app.Commit()
		require.NoError(t, err)
		second, err := app.FinalizeBlock(&abci.RequestFinalizeBlock{
			Height: 2, Time: ctx.BlockTime().Add(time.Second), ProposerAddress: validators.Validators[0].Address,
			DecidedLastCommit: abci.CommitInfo{Votes: []abci.VoteInfo{{
				Validator:   abci.Validator{Address: validators.Validators[0].Address, Power: validators.Validators[0].VotingPower},
				BlockIdFlag: cmtproto.BlockIDFlagCommit,
			}}},
		})
		require.NoError(t, err)
		if secondReference == nil {
			secondReference = second
		} else {
			require.Equal(t, secondReference.AppHash, second.AppHash)
			require.Equal(t, secondReference.Events, second.Events)
		}
		_, err = app.Commit()
		require.NoError(t, err)
		ctx = app.NewContextLegacy(true, cmtproto.Header{Height: 2})
		merchants, err := app.LojasKeeper.MerchantAll(ctx, &lojastypes.QueryAllMerchantRequest{})
		require.NoError(t, err)
		require.Len(t, merchants.Merchant, 1)
		require.Equal(t, "QA modern", merchants.Merchant[0].Nome)
		genesis, err := app.LojasKeeper.ExportGenesis(ctx)
		require.NoError(t, err)
		require.NoError(t, genesis.Validate())
		require.Len(t, genesis.MerchantRequests, 1)
		certificates, err := app.CertificadosKeeper.ExportGenesis(ctx)
		require.NoError(t, err)
		require.NoError(t, certificates.Validate())
		require.Len(t, certificates.Certificates, 1)
	}
}
