package types

import (
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// DefaultGenesis returns the default genesis state.
func DefaultGenesis() *GenesisState {
	return &GenesisState{Params: DefaultParams(), NextIssuerId: 1, NextBatchId: 1}
}

// Validate performs basic genesis state validation returning an error upon any failure.
func (gs GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	if gs.NextIssuerId == 0 || gs.NextBatchId == 0 {
		return fmt.Errorf("next ids start at 1")
	}
	issuers := map[uint64]Issuer{}
	for _, i := range gs.Issuers {
		if _, dup := issuers[i.Id]; dup || i.Id == 0 || i.Id >= gs.NextIssuerId {
			return fmt.Errorf("issuer id %d invalid or duplicated", i.Id)
		}
		for _, a := range []string{i.Controller, i.Operator} {
			if _, err := sdk.AccAddressFromBech32(a); err != nil {
				return fmt.Errorf("issuer %d: %w", i.Id, err)
			}
		}
		if i.PendingController != "" {
			if _, err := sdk.AccAddressFromBech32(i.PendingController); err != nil {
				return fmt.Errorf("issuer %d: %w", i.Id, err)
			}
		}
		if len(i.Keys) == 0 || len(i.Keys) > MaxKeysPerIssuer {
			return fmt.Errorf("issuer %d: must have 1..%d keys", i.Id, MaxKeysPerIssuer)
		}
		seen := map[string]bool{}
		for _, k := range i.Keys {
			id, err := KeyID(k.PublicKey)
			if err != nil {
				return fmt.Errorf("issuer %d: %w", i.Id, err)
			}
			if id != k.KeyId || seen[id] {
				return fmt.Errorf("issuer %d: key id %s wrong or duplicated", i.Id, k.KeyId)
			}
			seen[id] = true
			if k.FromHeight < 0 || (k.ToHeight != 0 && k.ToHeight < k.FromHeight) || k.SuspectFromHeight < 0 || (k.SuspectFromHeight > 0 && (k.ToHeight == 0 || k.SuspectFromHeight > k.ToHeight)) {
				return fmt.Errorf("issuer %d: key %s has invalid heights", i.Id, k.KeyId)
			}
		}
		issuers[i.Id] = i
	}
	att := map[string]bool{}
	for _, a := range gs.Attestations {
		i, ok := issuers[a.IssuerId]
		key := fmt.Sprintf("%d/%s", a.IssuerId, a.Attester)
		if !ok || att[key] || a.Level == 0 || a.Level > MaxLevel || a.ExpiresAtUnix <= 0 || a.Attester == i.Controller || a.Attester == i.Operator {
			return fmt.Errorf("attestation %s invalid or duplicated", key)
		}
		if _, err := sdk.AccAddressFromBech32(a.Attester); err != nil {
			return fmt.Errorf("attestation %s: %w", key, err)
		}
		att[key] = true
	}
	batches, roots := map[uint64]bool{}, map[string]bool{}
	for _, b := range gs.Batches {
		i, ok := issuers[b.IssuerId]
		root := fmt.Sprintf("%d/%x", b.IssuerId, b.Root)
		if !ok || batches[b.Id] || b.Id == 0 || b.Id >= gs.NextBatchId || roots[root] || len(b.Root) != HashSize || len(b.SchemaHash) != HashSize {
			return fmt.Errorf("batch %d invalid or duplicated", b.Id)
		}
		if n := i.Key(b.KeyId); n < 0 || !i.Keys[n].ActiveAt(b.Height) {
			return fmt.Errorf("batch %d: key was not authorized at height %d", b.Id, b.Height)
		}
		batches[b.Id], roots[root] = true, true
	}
	lists := map[string]bool{}
	for _, l := range gs.StatusLists {
		key := fmt.Sprintf("%d/%d", l.IssuerId, l.ListId)
		if _, ok := issuers[l.IssuerId]; !ok || lists[key] || l.ListId == 0 || l.Version == 0 || len(l.Hash) != HashSize {
			return fmt.Errorf("status list %s invalid or duplicated", key)
		}
		lists[key] = true
	}
	return nil
}
