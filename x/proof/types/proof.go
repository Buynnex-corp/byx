package types

import (
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// DefaultParams: sem atestador. Enquanto a governança não credenciar alguém, todo emissor é nível 0.
func DefaultParams() Params { return Params{} }

// Validate checks the params.
func (p Params) Validate() error {
	seen := map[string]bool{}
	for _, a := range p.Attesters {
		if _, err := sdk.AccAddressFromBech32(a); err != nil {
			return fmt.Errorf("attester %q: %w", a, err)
		}
		if seen[a] {
			return fmt.Errorf("duplicate attester %s", a)
		}
		seen[a] = true
	}
	return nil
}

// KeyID valida uma chave P-256 comprimida (33 bytes, ponto na curva) e devolve sua identificação.
func KeyID(pub []byte) (string, error) {
	if x, _ := elliptic.UnmarshalCompressed(elliptic.P256(), pub); x == nil {
		return "", fmt.Errorf("public key must be a compressed P-256 point (33 bytes)")
	}
	h := sha256.Sum256(pub)
	return hex.EncodeToString(h[:]), nil
}

// Open diz se a chave pode assinar lotes novos.
func (k IssuerKey) Open() bool { return k.ToHeight == 0 }

// ActiveAt diz se a chave estava autorizada na altura dada.
func (k IssuerKey) ActiveAt(height int64) bool {
	return height >= k.FromHeight && (k.Open() || height <= k.ToHeight)
}

// SuspectAt diz se a altura cai no intervalo suspeito.
func (k IssuerKey) SuspectAt(height int64) bool {
	return k.SuspectFromHeight > 0 && height >= k.SuspectFromHeight && height <= k.ToHeight
}

// Key procura uma chave do emissor; devolve -1 se não existir.
func (i Issuer) Key(id string) int {
	for n := range i.Keys {
		if i.Keys[n].KeyId == id {
			return n
		}
	}
	return -1
}

// UnderReview diz se o lote está em intervalo suspeito e ainda não foi reconfirmado.
func (b Batch) UnderReview(i Issuer) bool {
	n := i.Key(b.KeyId)
	return n >= 0 && i.Keys[n].SuspectAt(b.Height) && b.ReconfirmedHeight == 0
}
