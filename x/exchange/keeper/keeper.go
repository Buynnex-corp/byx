package keeper

import (
	"fmt"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	corestore "cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"

	"github.com/buynnex-corp/byx/x/exchange/types"
)

type Keeper struct {
	storeService corestore.KVStoreService
	cdc          codec.Codec
	addressCodec address.Codec
	// Address capable of executing a MsgUpdateParams message.
	// Typically, this should be the x/gov module account.
	authority []byte

	Schema       collections.Schema
	Params       collections.Item[types.Params]
	Markets      collections.Map[uint64, types.Market]
	NextMarketID collections.Sequence
	Orders       collections.Map[uint64, types.Order]
	NextOrderID  collections.Sequence
	// Livro: (market*2+lado, chave de preço, id). A ordem é a prioridade preço-tempo.
	Book collections.KeySet[collections.Triple[uint64, uint64, uint64]]
	// Ordens abertas por dono.
	ByOwner collections.KeySet[collections.Pair[[]byte, uint64]]

	bankKeeper types.BankKeeper
}

func NewKeeper(
	storeService corestore.KVStoreService,
	cdc codec.Codec,
	addressCodec address.Codec,
	authority []byte,

	bankKeeper types.BankKeeper,
) Keeper {
	if _, err := addressCodec.BytesToString(authority); err != nil {
		panic(fmt.Sprintf("invalid authority address %s: %s", authority, err))
	}

	sb := collections.NewSchemaBuilder(storeService)

	k := Keeper{
		storeService: storeService,
		cdc:          cdc,
		addressCodec: addressCodec,
		authority:    authority,

		bankKeeper:   bankKeeper,
		Params:       collections.NewItem(sb, types.ParamsKey, "params", codec.CollValue[types.Params](cdc)),
		Markets:      collections.NewMap(sb, types.MarketsKey, "markets", collections.Uint64Key, codec.CollValue[types.Market](cdc)),
		NextMarketID: collections.NewSequence(sb, types.NextMarketIDKey, "next_market_id"),
		Orders:       collections.NewMap(sb, types.OrdersKey, "orders", collections.Uint64Key, codec.CollValue[types.Order](cdc)),
		NextOrderID:  collections.NewSequence(sb, types.NextOrderIDKey, "next_order_id"),
		Book: collections.NewKeySet(sb, types.BookKey, "book",
			collections.TripleKeyCodec(collections.Uint64Key, collections.Uint64Key, collections.Uint64Key)),
		ByOwner: collections.NewKeySet(sb, types.OwnerKey, "by_owner",
			collections.PairKeyCodec(collections.BytesKey, collections.Uint64Key)),
	}

	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}
	k.Schema = schema

	return k
}

// GetAuthority returns the module's authority.
func (k Keeper) GetAuthority() []byte {
	return k.authority
}
