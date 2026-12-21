package types

import "cosmossdk.io/collections"

const (
	// ModuleName defines the module name
	ModuleName = "exchange"

	// StoreKey defines the primary module store key
	StoreKey = ModuleName

	// GovModuleName duplicates the gov module's name to avoid a dependency with x/gov.
	// It should be synced with the gov module's name if it is ever changed.
	// See: https://github.com/cosmos/cosmos-sdk/blob/v0.52.0-beta.2/x/gov/types/keys.go#L9
	GovModuleName = "gov"

	// FeeCollectorName duplicates x/auth's fee collector name: the taker/maker fees go there.
	FeeCollectorName = "fee_collector"
)

var (
	// ParamsKey is the prefix to retrieve all Params
	ParamsKey = collections.NewPrefix("p_exchange")

	MarketsKey      = collections.NewPrefix(1)
	NextMarketIDKey = collections.NewPrefix(2)
	OrdersKey       = collections.NewPrefix(3)
	NextOrderIDKey  = collections.NewPrefix(4)
	// BookKey: (market_id*2 + lado, chave de preço, id). Lances com chave invertida para o melhor vir primeiro.
	BookKey = collections.NewPrefix(5)
	// OwnerKey: (dono, id) das ordens abertas.
	OwnerKey = collections.NewPrefix(6)
)

// Event types and attributes.
const (
	EventTypeFill       = "exchange_fill"
	EventTypePlace      = "exchange_place"
	EventTypeCancel     = "exchange_cancel"
	EventTypeMarket     = "exchange_market"
	AttributeMarket     = "market_id"
	AttributeOrder      = "order_id"
	AttributeMakerOrder = "maker_order_id"
	AttributeMaker      = "maker"
	AttributeTaker      = "taker"
	AttributeTakerSide  = "taker_side"
	AttributePrice      = "price"
	AttributeQuantity   = "quantity"
	AttributeOwner      = "owner"
	AttributeReason     = "reason"
	AttributeFilled     = "filled"
	AttributeRemaining  = "remaining"
	AttributeEnabled    = "enabled"
	ReasonSelfTrade     = "self_trade"
	ReasonOwner         = "owner"
)
