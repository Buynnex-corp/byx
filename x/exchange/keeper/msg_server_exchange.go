package keeper

import (
	"bytes"
	"context"
	"strconv"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/buynnex-corp/byx/x/exchange/types"
)

func (k msgServer) checkAuthority(addr string) error {
	authority, err := k.addressCodec.StringToBytes(addr)
	if err != nil {
		return errorsmod.Wrap(err, "invalid authority address")
	}
	if !bytes.Equal(k.GetAuthority(), authority) {
		expected, _ := k.addressCodec.BytesToString(k.GetAuthority())
		return errorsmod.Wrapf(types.ErrInvalidSigner, "invalid authority; expected %s, got %s", expected, addr)
	}
	return nil
}

func (k msgServer) CreateMarket(ctx context.Context, req *types.MsgCreateMarket) (*types.MsgCreateMarketResponse, error) {
	if err := k.checkAuthority(req.Authority); err != nil {
		return nil, err
	}
	id, err := k.Keeper.CreateMarket(ctx, types.Market{BaseDenom: req.BaseDenom, QuoteDenom: req.QuoteDenom, LotSize: req.LotSize,
		TickSize: req.TickSize, PriceScale: req.PriceScale, MinNotional: req.MinNotional})
	if err != nil {
		return nil, err
	}
	return &types.MsgCreateMarketResponse{MarketId: id}, nil
}

func (k msgServer) SetMarketEnabled(ctx context.Context, req *types.MsgSetMarketEnabled) (*types.MsgSetMarketEnabledResponse, error) {
	if err := k.checkAuthority(req.Authority); err != nil {
		return nil, err
	}
	m, err := k.Markets.Get(ctx, req.MarketId)
	if err != nil {
		return nil, errorsmod.Wrapf(types.ErrMarketNotFound, "%d", req.MarketId)
	}
	m.Enabled = req.Enabled
	if err := k.Markets.Set(ctx, m.Id, m); err != nil {
		return nil, err
	}
	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(sdk.NewEvent(types.EventTypeMarket,
		sdk.NewAttribute(types.AttributeMarket, strconv.FormatUint(m.Id, 10)),
		sdk.NewAttribute(types.AttributeEnabled, strconv.FormatBool(m.Enabled))))
	return &types.MsgSetMarketEnabledResponse{}, nil
}

func (k msgServer) PlaceLimitOrder(ctx context.Context, req *types.MsgPlaceLimitOrder) (*types.MsgPlaceLimitOrderResponse, error) {
	owner, err := k.addressCodec.StringToBytes(req.Owner)
	if err != nil {
		return nil, errorsmod.Wrap(err, "invalid owner address")
	}
	r, err := k.Place(ctx, owner, req.MarketId, req.Side, req.Price, req.Quantity)
	if err != nil {
		return nil, err
	}
	return &types.MsgPlaceLimitOrderResponse{OrderId: r.OrderID, Filled: r.Filled, Remaining: r.Remaining}, nil
}

func (k msgServer) CancelOrder(ctx context.Context, req *types.MsgCancelOrder) (*types.MsgCancelOrderResponse, error) {
	owner, err := k.addressCodec.StringToBytes(req.Owner)
	if err != nil {
		return nil, errorsmod.Wrap(err, "invalid owner address")
	}
	if err := k.Cancel(ctx, owner, req.OrderId); err != nil {
		return nil, err
	}
	return &types.MsgCancelOrderResponse{}, nil
}
