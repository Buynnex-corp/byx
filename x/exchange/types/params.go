package types

import "fmt"

const (
	// MaxFeeBps: taxa nunca passa de 1%.
	MaxFeeBps = 100
	// MaxFillsCeiling limita o gás de uma ordem.
	MaxFillsCeiling = 200
	// MaxOpenCeiling limita o estado por conta.
	MaxOpenCeiling = 1000
)

// NewParams creates a new Params instance.
func NewParams(takerFeeBps, makerFeeBps, maxFills, maxOpen uint32) Params {
	return Params{TakerFeeBps: takerFeeBps, MakerFeeBps: makerFeeBps, MaxFillsPerOrder: maxFills, MaxOpenOrdersPerOwner: maxOpen}
}

// DefaultParams: 0,10% para quem executa, 0 para quem deixa ordem no livro, 50 execuções por ordem, 100 ordens abertas por conta.
func DefaultParams() Params {
	return NewParams(10, 0, 50, 100)
}

// Validate validates the set of params.
func (p Params) Validate() error {
	if p.TakerFeeBps > MaxFeeBps || p.MakerFeeBps > MaxFeeBps {
		return fmt.Errorf("fees must be at most %d bps", MaxFeeBps)
	}
	if p.MaxFillsPerOrder == 0 || p.MaxFillsPerOrder > MaxFillsCeiling {
		return fmt.Errorf("max_fills_per_order must be 1..%d", MaxFillsCeiling)
	}
	if p.MaxOpenOrdersPerOwner == 0 || p.MaxOpenOrdersPerOwner > MaxOpenCeiling {
		return fmt.Errorf("max_open_orders_per_owner must be 1..%d", MaxOpenCeiling)
	}
	return nil
}
