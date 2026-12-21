package exchange

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"github.com/buynnex-corp/byx/x/exchange/types"
)

// AutoCLIOptions implements the autocli.HasAutoCLIConfig interface.
func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: types.Query_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{RpcMethod: "Params", Use: "params", Short: "Shows the parameters of the module"},
				{RpcMethod: "Markets", Use: "markets", Short: "Lists the trading pairs"},
				{
					RpcMethod: "Order", Use: "order [order-id]", Short: "Shows one open order",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "order_id"}},
				},
				{
					RpcMethod: "OrdersByOwner", Use: "orders [owner]", Short: "Lists the open orders of an account",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "owner"}},
				},
				{
					RpcMethod: "Book", Use: "book [market-id]", Short: "Shows the order book (aggregated price levels)",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "market_id"}},
				},
			},
		},
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service:              types.Msg_serviceDesc.ServiceName,
			EnhanceCustomCommand: true,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{RpcMethod: "UpdateParams", Skip: true},     // authority gated
				{RpcMethod: "CreateMarket", Skip: true},     // authority gated
				{RpcMethod: "SetMarketEnabled", Skip: true}, // authority gated
				{
					RpcMethod: "PlaceLimitOrder",
					Use:       "place [market-id] [side] [price] [quantity]",
					Short:     "Places a limit order (side: buy|sell; price in quote units per price_scale base units)",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "market_id"}, {ProtoField: "side"}, {ProtoField: "price"}, {ProtoField: "quantity"},
					},
				},
				{
					RpcMethod: "CancelOrder", Use: "cancel [order-id]", Short: "Cancels one of your open orders",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "order_id"}},
				},
			},
		},
	}
}
