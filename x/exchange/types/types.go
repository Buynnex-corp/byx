package types

import (
	"fmt"
	"math"
	"math/big"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// ValidateShape confere um par: moedas válidas e diferentes, passos positivos e lote × passo de preço múltiplo da escala,
// para que todo valor (quantidade × preço / escala) seja inteiro, sem arredondar.
func (m Market) ValidateShape() error {
	if err := sdk.ValidateDenom(m.BaseDenom); err != nil {
		return fmt.Errorf("base denom: %w", err)
	}
	if err := sdk.ValidateDenom(m.QuoteDenom); err != nil {
		return fmt.Errorf("quote denom: %w", err)
	}
	if m.BaseDenom == m.QuoteDenom {
		return fmt.Errorf("base and quote must differ")
	}
	if m.LotSize == 0 || m.TickSize == 0 || m.PriceScale == 0 {
		return fmt.Errorf("lot_size, tick_size and price_scale must be positive")
	}
	p := new(big.Int).Mul(new(big.Int).SetUint64(m.LotSize), new(big.Int).SetUint64(m.TickSize))
	if new(big.Int).Mod(p, new(big.Int).SetUint64(m.PriceScale)).Sign() != 0 {
		return fmt.Errorf("lot_size × tick_size must be a multiple of price_scale")
	}
	return nil
}

// Notional = quantidade × preço / escala, exato pelas regras do par. Erro se passar de uint64.
func (m Market) Notional(quantity, price uint64) (uint64, error) {
	n := new(big.Int).Mul(new(big.Int).SetUint64(quantity), new(big.Int).SetUint64(price))
	q, r := new(big.Int).QuoRem(n, new(big.Int).SetUint64(m.PriceScale), new(big.Int))
	if r.Sign() != 0 || !q.IsUint64() {
		return 0, fmt.Errorf("notional out of range")
	}
	return q.Uint64(), nil
}

// CheckOrder confere preço e quantidade contra os passos do par e o valor mínimo.
func (m Market) CheckOrder(price, quantity uint64) error {
	if price == 0 || price%m.TickSize != 0 {
		return fmt.Errorf("price must be a positive multiple of %d", m.TickSize)
	}
	if quantity == 0 || quantity%m.LotSize != 0 {
		return fmt.Errorf("quantity must be a positive multiple of %d", m.LotSize)
	}
	if price == math.MaxUint64 {
		return fmt.Errorf("price out of range")
	}
	n, err := m.Notional(quantity, price)
	if err != nil {
		return err
	}
	if n < m.MinNotional {
		return fmt.Errorf("order value %d below the minimum %d", n, m.MinNotional)
	}
	return nil
}

// BookSide é a primeira parte da chave do livro.
func BookSide(marketID uint64, side Side) uint64 {
	if side == Side_SIDE_BUY {
		return marketID * 2
	}
	return marketID*2 + 1
}

// PriceKey ordena o livro: lances (compra) do maior para o menor, ofertas (venda) do menor para o maior.
func PriceKey(side Side, price uint64) uint64 {
	if side == Side_SIDE_BUY {
		return math.MaxUint64 - price
	}
	return price
}

// Opposite devolve o outro lado.
func Opposite(side Side) Side {
	if side == Side_SIDE_BUY {
		return Side_SIDE_SELL
	}
	return Side_SIDE_BUY
}

// ValidSide aceita só compra e venda.
func ValidSide(s Side) bool {
	return s == Side_SIDE_BUY || s == Side_SIDE_SELL
}
