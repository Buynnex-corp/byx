package app

import (
	"testing"

	"cosmossdk.io/log"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/codec"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func TestCanonicalNetworkMetadata(t *testing.T) {
	require.Equal(t, "byx", CanonicalChainID)
	require.Equal(t, uint32(118), uint32(ChainCoinType))
	require.Equal(t, "byx", AccountAddressPrefix)
	app := New(log.NewNopLogger(), dbm.NewMemDB(), nil, true, viper.New())
	state := app.DefaultGenesis()
	var bank banktypes.GenesisState
	app.AppCodec().MustUnmarshalJSON(state[banktypes.ModuleName], &bank)
	require.NoError(t, bank.Validate())
	require.Len(t, bank.DenomMetadata, 1)
	metadata := bank.DenomMetadata[0]
	require.Equal(t, "ubyx", metadata.Base)
	require.Equal(t, "BYX", metadata.Display)
	require.Equal(t, uint32(6), metadata.DenomUnits[1].Exponent)
	require.Equal(t, state[banktypes.ModuleName], CanonicalBankGenesis(codec.NewProtoCodec(app.InterfaceRegistry()), state[banktypes.ModuleName]))
}
