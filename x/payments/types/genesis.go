package types

import (
	"fmt"
	"regexp"

	errorsmod "cosmossdk.io/errors"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

var clientRefRE = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,64}$`)

// ValidClientRef diz se a referência tem o formato aceito.
func ValidClientRef(ref string) bool { return clientRefRE.MatchString(ref) }

// DefaultGenesis returns the default genesis state
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params:              DefaultParams(),
		PaymentRequests:     []PaymentRequest{},
		PaymentRequestCount: 0,
	}
}

// Validate performs basic genesis state validation returning an error upon any
// failure.
func (gs GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}

	seen := make(map[uint64]struct{})
	refs := make(map[string]bool)
	for _, pr := range gs.PaymentRequests {
		if _, exists := seen[pr.Id]; exists {
			return errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "duplicate payment request id %d", pr.Id)
		}
		seen[pr.Id] = struct{}{}
		if pr.ClientRef != "" {
			key := fmt.Sprintf("%d/%s", pr.LojaId, pr.ClientRef)
			if !ValidClientRef(pr.ClientRef) || refs[key] {
				return errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "payment request %d: client_ref invalid or duplicated", pr.Id)
			}
			refs[key] = true
		}
	}

	return nil
}
