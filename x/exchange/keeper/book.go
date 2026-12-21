package keeper

import (
	"bytes"
	"context"
	"errors"
	"strconv"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/buynnex-corp/byx/x/exchange/types"
)

// nextID devolve o próximo id (a sequência guarda o próximo a usar; 0 nunca é usado).
func nextID(ctx context.Context, seq collections.Sequence) (uint64, error) {
	id, err := seq.Peek(ctx)
	if err != nil {
		return 0, err
	}
	if id == 0 {
		id = 1
	}
	return id, seq.Set(ctx, id+1)
}

func coins(denom string, amount uint64) sdk.Coins {
	if amount == 0 {
		return sdk.NewCoins()
	}
	return sdk.NewCoins(sdk.NewCoin(denom, sdkmath.NewIntFromUint64(amount)))
}

// fee = valor × bps / 10000, arredondado para baixo (a favor de quem paga).
func fee(amount uint64, bps uint32) uint64 {
	if bps == 0 {
		return 0
	}
	return sdkmath.NewIntFromUint64(amount).MulRaw(int64(bps)).QuoRaw(10_000).Uint64()
}

func (k Keeper) pay(ctx context.Context, to []byte, denom string, amount uint64) error {
	if amount == 0 {
		return nil
	}
	return k.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, to, coins(denom, amount))
}

func (k Keeper) collectFee(ctx context.Context, denom string, amount uint64) error {
	if amount == 0 {
		return nil
	}
	return k.bankKeeper.SendCoinsFromModuleToModule(ctx, types.ModuleName, types.FeeCollectorName, coins(denom, amount))
}

// locked é o que a ordem ainda tem guardado na custódia: cotação para compra, base para venda.
func locked(m types.Market, o types.Order) (string, uint64, error) {
	if o.Side == types.Side_SIDE_BUY {
		n, err := m.Notional(o.Remaining, o.Price)
		return m.QuoteDenom, n, err
	}
	return m.BaseDenom, o.Remaining, nil
}

func (k Keeper) rest(ctx context.Context, owner []byte, o types.Order) error {
	if err := k.Orders.Set(ctx, o.Id, o); err != nil {
		return err
	}
	if err := k.Book.Set(ctx, collections.Join3(types.BookSide(o.MarketId, o.Side), types.PriceKey(o.Side, o.Price), o.Id)); err != nil {
		return err
	}
	return k.ByOwner.Set(ctx, collections.Join(owner, o.Id))
}

func (k Keeper) remove(ctx context.Context, owner []byte, o types.Order) error {
	if err := k.Orders.Remove(ctx, o.Id); err != nil {
		return err
	}
	if err := k.Book.Remove(ctx, collections.Join3(types.BookSide(o.MarketId, o.Side), types.PriceKey(o.Side, o.Price), o.Id)); err != nil {
		return err
	}
	return k.ByOwner.Remove(ctx, collections.Join(owner, o.Id))
}

// cancel tira a ordem do livro e devolve o que estava guardado.
func (k Keeper) cancel(ctx context.Context, m types.Market, o types.Order, reason string) error {
	owner, err := k.addressCodec.StringToBytes(o.Owner)
	if err != nil {
		return err
	}
	denom, amount, err := locked(m, o)
	if err != nil {
		return err
	}
	if err := k.remove(ctx, owner, o); err != nil {
		return err
	}
	if err := k.pay(ctx, owner, denom, amount); err != nil {
		return err
	}
	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(sdk.NewEvent(types.EventTypeCancel,
		sdk.NewAttribute(types.AttributeMarket, strconv.FormatUint(m.Id, 10)),
		sdk.NewAttribute(types.AttributeOrder, strconv.FormatUint(o.Id, 10)),
		sdk.NewAttribute(types.AttributeOwner, o.Owner),
		sdk.NewAttribute(types.AttributeRemaining, strconv.FormatUint(o.Remaining, 10)),
		sdk.NewAttribute(types.AttributeReason, reason)))
	return nil
}

// best devolve a melhor ordem do lado pedido, ou nada.
func (k Keeper) best(ctx context.Context, marketID uint64, side types.Side) (types.Order, bool, error) {
	it, err := k.Book.Iterate(ctx, collections.NewPrefixedTripleRange[uint64, uint64, uint64](types.BookSide(marketID, side)))
	if err != nil {
		return types.Order{}, false, err
	}
	defer it.Close()
	if !it.Valid() {
		return types.Order{}, false, nil
	}
	key, err := it.Key()
	if err != nil {
		return types.Order{}, false, err
	}
	o, err := k.Orders.Get(ctx, key.K3())
	if err != nil {
		return types.Order{}, false, err
	}
	return o, true, nil
}

func (k Keeper) openOrders(ctx context.Context, owner []byte, limit uint32) (uint32, error) {
	it, err := k.ByOwner.Iterate(ctx, collections.NewPrefixedPairRange[[]byte, uint64](owner))
	if err != nil {
		return 0, err
	}
	defer it.Close()
	var n uint32
	for ; it.Valid() && n < limit; it.Next() {
		n++
	}
	return n, nil
}

// Result é o que aconteceu com uma ordem nova.
type Result struct {
	OrderID   uint64
	Filled    uint64
	Remaining uint64
}

// Place guarda os fundos da ordem, executa contra o livro (sempre no preço de quem já estava lá) e deixa o resto aberto.
func (k Keeper) Place(ctx context.Context, owner []byte, marketID uint64, side types.Side, price, quantity uint64) (Result, error) {
	params, err := k.Params.Get(ctx)
	if err != nil {
		return Result{}, err
	}
	m, err := k.Markets.Get(ctx, marketID)
	if errors.Is(err, collections.ErrNotFound) {
		return Result{}, errorsmod.Wrapf(types.ErrMarketNotFound, "%d", marketID)
	} else if err != nil {
		return Result{}, err
	}
	if !m.Enabled {
		return Result{}, errorsmod.Wrapf(types.ErrMarketDisabled, "%d", marketID)
	}
	if !types.ValidSide(side) {
		return Result{}, errorsmod.Wrap(types.ErrInvalidOrder, "side must be BUY or SELL")
	}
	if err := m.CheckOrder(price, quantity); err != nil {
		return Result{}, errorsmod.Wrap(types.ErrInvalidOrder, err.Error())
	}
	open, err := k.openOrders(ctx, owner, params.MaxOpenOrdersPerOwner)
	if err != nil {
		return Result{}, err
	}
	if open >= params.MaxOpenOrdersPerOwner {
		return Result{}, errorsmod.Wrapf(types.ErrTooManyOrders, "limit %d", params.MaxOpenOrdersPerOwner)
	}
	ownerStr, err := k.addressCodec.BytesToString(owner)
	if err != nil {
		return Result{}, err
	}

	// 1. guarda os fundos na custódia do módulo
	lockDenom, lockAmount := m.BaseDenom, quantity
	if side == types.Side_SIDE_BUY {
		lockDenom = m.QuoteDenom
		if lockAmount, err = m.Notional(quantity, price); err != nil {
			return Result{}, errorsmod.Wrap(types.ErrInvalidOrder, err.Error())
		}
	}
	if err := k.bankKeeper.SendCoinsFromAccountToModule(ctx, owner, types.ModuleName, coins(lockDenom, lockAmount)); err != nil {
		return Result{}, err
	}

	// 2. executa contra o outro lado enquanto o preço cruza
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	remaining := quantity
	var filled uint64
	var spentQuote, gotBase, gotQuote uint64 // do tomador
	steps := uint32(0)
	for remaining > 0 && steps < params.MaxFillsPerOrder {
		maker, ok, err := k.best(ctx, marketID, types.Opposite(side))
		if err != nil {
			return Result{}, err
		}
		if !ok || (side == types.Side_SIDE_BUY && maker.Price > price) || (side == types.Side_SIDE_SELL && maker.Price < price) {
			break
		}
		steps++
		if maker.Owner == ownerStr {
			// nunca negocia consigo mesmo: a ordem antiga sai do livro e o dinheiro volta
			if err := k.cancel(ctx, m, maker, types.ReasonSelfTrade); err != nil {
				return Result{}, err
			}
			continue
		}
		makerAddr, err := k.addressCodec.StringToBytes(maker.Owner)
		if err != nil {
			return Result{}, err
		}
		qty := min(remaining, maker.Remaining)
		quote, err := m.Notional(qty, maker.Price)
		if err != nil {
			return Result{}, err
		}
		if side == types.Side_SIDE_BUY {
			// o vendedor (formador) recebe cotação; o comprador (tomador) recebe base
			makerFee := fee(quote, params.MakerFeeBps)
			if err := k.pay(ctx, makerAddr, m.QuoteDenom, quote-makerFee); err != nil {
				return Result{}, err
			}
			if err := k.collectFee(ctx, m.QuoteDenom, makerFee); err != nil {
				return Result{}, err
			}
			spentQuote += quote
			gotBase += qty
		} else {
			// o comprador (formador) recebe base; o vendedor (tomador) recebe cotação
			makerFee := fee(qty, params.MakerFeeBps)
			if err := k.pay(ctx, makerAddr, m.BaseDenom, qty-makerFee); err != nil {
				return Result{}, err
			}
			if err := k.collectFee(ctx, m.BaseDenom, makerFee); err != nil {
				return Result{}, err
			}
			gotQuote += quote
		}
		maker.Remaining -= qty
		remaining -= qty
		filled += qty
		if maker.Remaining == 0 {
			if err := k.remove(ctx, makerAddr, maker); err != nil {
				return Result{}, err
			}
		} else if err := k.Orders.Set(ctx, maker.Id, maker); err != nil {
			return Result{}, err
		}
		takerSide := "BUY"
		if side == types.Side_SIDE_SELL {
			takerSide = "SELL"
		}
		sdkCtx.EventManager().EmitEvent(sdk.NewEvent(types.EventTypeFill,
			sdk.NewAttribute(types.AttributeMarket, strconv.FormatUint(marketID, 10)),
			sdk.NewAttribute(types.AttributeMakerOrder, strconv.FormatUint(maker.Id, 10)),
			sdk.NewAttribute(types.AttributeMaker, maker.Owner),
			sdk.NewAttribute(types.AttributeTaker, ownerStr),
			sdk.NewAttribute(types.AttributeTakerSide, takerSide),
			sdk.NewAttribute(types.AttributePrice, strconv.FormatUint(maker.Price, 10)),
			sdk.NewAttribute(types.AttributeQuantity, strconv.FormatUint(qty, 10))))
	}

	// 3. o tomador recebe o que comprou ou vendeu, menos a taxa; o comprador recebe de volta a diferença de preço
	if side == types.Side_SIDE_BUY {
		takerFee := fee(gotBase, params.TakerFeeBps)
		if err := k.pay(ctx, owner, m.BaseDenom, gotBase-takerFee); err != nil {
			return Result{}, err
		}
		if err := k.collectFee(ctx, m.BaseDenom, takerFee); err != nil {
			return Result{}, err
		}
		stillLocked, err := m.Notional(remaining, price)
		if err != nil {
			return Result{}, err
		}
		if err := k.pay(ctx, owner, m.QuoteDenom, lockAmount-spentQuote-stillLocked); err != nil {
			return Result{}, err
		}
	} else {
		takerFee := fee(gotQuote, params.TakerFeeBps)
		if err := k.pay(ctx, owner, m.QuoteDenom, gotQuote-takerFee); err != nil {
			return Result{}, err
		}
		if err := k.collectFee(ctx, m.QuoteDenom, takerFee); err != nil {
			return Result{}, err
		}
	}

	// 4. o resto fica no livro, a não ser que ainda cruze (limite de execuções atingido): aí volta ao dono, para o livro nunca ficar cruzado
	if remaining > 0 {
		next, ok, err := k.best(ctx, marketID, types.Opposite(side))
		if err != nil {
			return Result{}, err
		}
		if ok && ((side == types.Side_SIDE_BUY && next.Price <= price) || (side == types.Side_SIDE_SELL && next.Price >= price)) {
			back := remaining
			denom := m.BaseDenom
			if side == types.Side_SIDE_BUY {
				denom = m.QuoteDenom
				if back, err = m.Notional(remaining, price); err != nil {
					return Result{}, err
				}
			}
			if err := k.pay(ctx, owner, denom, back); err != nil {
				return Result{}, err
			}
			remaining = 0
		}
	}
	res := Result{Filled: filled, Remaining: remaining}
	if remaining > 0 {
		id, err := nextID(ctx, k.NextOrderID)
		if err != nil {
			return Result{}, err
		}
		o := types.Order{Id: id, MarketId: marketID, Owner: ownerStr, Side: side, Price: price, Quantity: quantity, Remaining: remaining,
			CreatedHeight: sdkCtx.BlockHeight()}
		if err := k.rest(ctx, owner, o); err != nil {
			return Result{}, err
		}
		res.OrderID = id
	}
	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(types.EventTypePlace,
		sdk.NewAttribute(types.AttributeMarket, strconv.FormatUint(marketID, 10)),
		sdk.NewAttribute(types.AttributeOrder, strconv.FormatUint(res.OrderID, 10)),
		sdk.NewAttribute(types.AttributeOwner, ownerStr),
		sdk.NewAttribute(types.AttributePrice, strconv.FormatUint(price, 10)),
		sdk.NewAttribute(types.AttributeQuantity, strconv.FormatUint(quantity, 10)),
		sdk.NewAttribute(types.AttributeFilled, strconv.FormatUint(res.Filled, 10)),
		sdk.NewAttribute(types.AttributeRemaining, strconv.FormatUint(res.Remaining, 10))))
	return res, nil
}

// Cancel cancela uma ordem do próprio dono (mesmo com o par desligado).
func (k Keeper) Cancel(ctx context.Context, owner []byte, orderID uint64) error {
	o, err := k.Orders.Get(ctx, orderID)
	if errors.Is(err, collections.ErrNotFound) {
		return errorsmod.Wrapf(types.ErrOrderNotFound, "%d", orderID)
	} else if err != nil {
		return err
	}
	ownerOf, err := k.addressCodec.StringToBytes(o.Owner)
	if err != nil {
		return err
	}
	if !bytes.Equal(ownerOf, owner) {
		return types.ErrNotOwner
	}
	m, err := k.Markets.Get(ctx, o.MarketId)
	if err != nil {
		return err
	}
	return k.cancel(ctx, m, o, types.ReasonOwner)
}

// CreateMarket abre um par novo e devolve o id.
func (k Keeper) CreateMarket(ctx context.Context, m types.Market) (uint64, error) {
	if err := m.ValidateShape(); err != nil {
		return 0, errorsmod.Wrap(types.ErrInvalidMarket, err.Error())
	}
	for _, d := range []string{m.BaseDenom, m.QuoteDenom} {
		if !k.bankKeeper.HasSupply(ctx, d) {
			return 0, errorsmod.Wrap(types.ErrUnknownDenom, d)
		}
	}
	dup := false
	if err := k.Markets.Walk(ctx, nil, func(_ uint64, x types.Market) (bool, error) {
		dup = x.BaseDenom == m.BaseDenom && x.QuoteDenom == m.QuoteDenom
		return dup, nil
	}); err != nil {
		return 0, err
	}
	if dup {
		return 0, errorsmod.Wrapf(types.ErrDuplicateMarket, "%s/%s", m.BaseDenom, m.QuoteDenom)
	}
	id, err := nextID(ctx, k.NextMarketID)
	if err != nil {
		return 0, err
	}
	m.Id = id
	m.Enabled = true
	if err := k.Markets.Set(ctx, id, m); err != nil {
		return 0, err
	}
	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(sdk.NewEvent(types.EventTypeMarket,
		sdk.NewAttribute(types.AttributeMarket, strconv.FormatUint(id, 10)),
		sdk.NewAttribute(types.AttributeEnabled, "true")))
	return id, nil
}
