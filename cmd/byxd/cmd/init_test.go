package cmd

import (
	"github.com/buynnex-corp/byx/app"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestCanonicalInitChainIDDefaultAndAlternate(t *testing.T) {
	root := NewRootCmd()
	cmd, _, err := root.Find([]string{"init"})
	require.NoError(t, err)
	value, err := cmd.Flags().GetString(flags.FlagChainID)
	require.NoError(t, err)
	require.Equal(t, app.CanonicalChainID, value)
	require.NoError(t, cmd.Flags().Set(flags.FlagChainID, "byx-testnet-1"))
	value, err = cmd.Flags().GetString(flags.FlagChainID)
	require.NoError(t, err)
	require.Equal(t, "byx-testnet-1", value)
}

func TestMerchantCLISeparatesV1AndV2(t *testing.T) {
	root := NewRootCmd()
	v1, _, err := root.Find([]string{"tx", "lojas", "create-merchant"})
	require.NoError(t, err)
	require.Equal(t, "create-merchant", v1.Name())
	require.Contains(t, v1.Short, "Legacy V1")
	require.Nil(t, v1.Flags().Lookup("request-id"))
	v2, _, err := root.Find([]string{"tx", "lojas", "create-merchant-v2"})
	require.NoError(t, err)
	require.Equal(t, "create-merchant-v2", v2.Name())
	require.Contains(t, v2.Use, "[request-id]")
	require.NotEqual(t, v1, v2)
}
