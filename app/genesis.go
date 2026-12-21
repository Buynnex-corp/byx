package app

import (
	sdkmath "cosmossdk.io/math"
	"encoding/json"
	lojastypes "github.com/buynnex-corp/byx/x/lojas/types"
	"github.com/cosmos/cosmos-sdk/codec"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
)

// GenesisState of the blockchain is represented here as a map of raw json
// messages key'd by a identifier string.
// The identifier is used to determine which module genesis information belongs
// to so it may be appropriately routed during init chain.
// Within this application default genesis information is retrieved from
// the ModuleBasicManager which populates json from each BasicModule
// object provided to it during init.
type GenesisState map[string]json.RawMessage

const CanonicalChainID = "byx"

func CanonicalBankGenesis(cdc codec.JSONCodec, raw json.RawMessage) json.RawMessage {
	var state banktypes.GenesisState
	cdc.MustUnmarshalJSON(raw, &state)
	metadata := banktypes.Metadata{
		Description: "Token oficial da rede BYX", Base: lojastypes.BaseDenom,
		Display: lojastypes.DisplayDenom, Name: "BYX Token", Symbol: "BYX",
		DenomUnits: []*banktypes.DenomUnit{{Denom: lojastypes.BaseDenom, Exponent: 0}, {Denom: lojastypes.DisplayDenom, Exponent: 6}},
	}
	for i, existing := range state.DenomMetadata {
		if existing.Base == metadata.Base {
			state.DenomMetadata[i] = metadata
			return cdc.MustMarshalJSON(&state)
		}
	}
	state.DenomMetadata = append(state.DenomMetadata, metadata)
	return cdc.MustMarshalJSON(&state)
}

// CanonicalMintGenesis zera a inflação. O x/mint já não emite nada; isto evita que consultas anunciem
// uma inflação que não existe.
func CanonicalMintGenesis(cdc codec.JSONCodec, raw json.RawMessage) json.RawMessage {
	var state minttypes.GenesisState
	cdc.MustUnmarshalJSON(raw, &state)
	zero := sdkmath.LegacyZeroDec()
	state.Minter = minttypes.NewMinter(zero, zero)
	state.Params.MintDenom = lojastypes.BaseDenom
	state.Params.InflationRateChange, state.Params.InflationMax, state.Params.InflationMin = zero, zero, zero
	return cdc.MustMarshalJSON(&state)
}

func (app *App) DefaultGenesis() map[string]json.RawMessage {
	state := app.App.DefaultGenesis()
	state[banktypes.ModuleName] = CanonicalBankGenesis(app.AppCodec(), state[banktypes.ModuleName])
	state[minttypes.ModuleName] = CanonicalMintGenesis(app.AppCodec(), state[minttypes.ModuleName])
	return state
}
