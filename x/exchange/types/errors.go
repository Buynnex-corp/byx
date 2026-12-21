package types

// DONTCOVER

import (
	"cosmossdk.io/errors"
)

// x/exchange module sentinel errors
var (
	ErrInvalidSigner   = errors.Register(ModuleName, 1100, "expected gov account as only signer for proposal message")
	ErrInvalidMarket   = errors.Register(ModuleName, 1101, "invalid market")
	ErrMarketNotFound  = errors.Register(ModuleName, 1102, "market not found")
	ErrMarketDisabled  = errors.Register(ModuleName, 1103, "market disabled")
	ErrInvalidOrder    = errors.Register(ModuleName, 1104, "invalid order")
	ErrOrderNotFound   = errors.Register(ModuleName, 1105, "order not found")
	ErrNotOwner        = errors.Register(ModuleName, 1106, "not the order owner")
	ErrTooManyOrders   = errors.Register(ModuleName, 1107, "too many open orders")
	ErrDuplicateMarket = errors.Register(ModuleName, 1108, "market already exists")
	ErrUnknownDenom    = errors.Register(ModuleName, 1109, "denom has no supply")
)
