package cmd

import (
	"encoding/json"
	"github.com/buynnex-corp/byx/app"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/types/module"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	genutilcli "github.com/cosmos/cosmos-sdk/x/genutil/client/cli"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	"github.com/spf13/cobra"
)

// canonicalBasic ajusta a gênese padrão de um módulo do SDK para a da BYX.
type canonicalBasic struct {
	module.AppModuleBasic
	fix func(codec.JSONCodec, json.RawMessage) json.RawMessage
}

func (b canonicalBasic) DefaultGenesis(cdc codec.JSONCodec) json.RawMessage {
	return b.fix(cdc, b.AppModuleBasic.(module.HasGenesisBasics).DefaultGenesis(cdc))
}

func (b canonicalBasic) ValidateGenesis(cdc codec.JSONCodec, tx client.TxEncodingConfig, raw json.RawMessage) error {
	return b.AppModuleBasic.(module.HasGenesisBasics).ValidateGenesis(cdc, tx, raw)
}

func canonicalInitCmd(basic module.BasicManager) *cobra.Command {
	copy := make(module.BasicManager, len(basic))
	for name, mod := range basic {
		copy[name] = mod
	}
	copy[banktypes.ModuleName] = canonicalBasic{copy[banktypes.ModuleName], app.CanonicalBankGenesis}
	copy[minttypes.ModuleName] = canonicalBasic{copy[minttypes.ModuleName], app.CanonicalMintGenesis}
	cmd := genutilcli.InitCmd(copy, app.DefaultNodeHome)
	cmd.Flags().Lookup(flags.FlagChainID).DefValue = app.CanonicalChainID
	if err := cmd.Flags().Set(flags.FlagChainID, app.CanonicalChainID); err != nil {
		panic(err)
	}
	return cmd
}
