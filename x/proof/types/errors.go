package types

// DONTCOVER

import "cosmossdk.io/errors"

// x/proof module sentinel errors
var (
	ErrUnauthorized     = errors.Register(ModuleName, 1100, "signer not allowed")
	ErrInvalid          = errors.Register(ModuleName, 1101, "invalid request")
	ErrIssuerNotFound   = errors.Register(ModuleName, 1102, "issuer not found")
	ErrKeyNotFound      = errors.Register(ModuleName, 1103, "key not found")
	ErrKeyClosed        = errors.Register(ModuleName, 1104, "key is not open")
	ErrKeyExists        = errors.Register(ModuleName, 1105, "key already registered for this issuer")
	ErrTooManyKeys      = errors.Register(ModuleName, 1106, "too many keys")
	ErrBatchNotFound    = errors.Register(ModuleName, 1107, "batch not found")
	ErrBatchConflict    = errors.Register(ModuleName, 1108, "root already anchored with other data")
	ErrNotUnderReview   = errors.Register(ModuleName, 1109, "batch is not under review")
	ErrStatusVersion    = errors.Register(ModuleName, 1110, "status list version must be the next one")
	ErrAttesterConflict = errors.Register(ModuleName, 1111, "attester is the controller or operator of the issuer")
)
