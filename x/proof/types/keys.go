package types

import "cosmossdk.io/collections"

const (
	// ModuleName defines the module name
	ModuleName = "proof"

	// StoreKey defines the primary module store key
	StoreKey = ModuleName

	// GovModuleName duplicates the gov module's name to avoid a dependency with x/gov.
	GovModuleName = "gov"

	// MaxKeysPerIssuer limita o histórico de chaves. Chaves fechadas nunca saem: batches antigos dependem delas.
	MaxKeysPerIssuer = 64
	// MaxOpenKeys evita que uma chave esquecida fique aberta no meio de muitas.
	MaxOpenKeys = 4
	// MaxAttestationSeconds: uma atestação vale no máximo dois anos e precisa ser renovada.
	MaxAttestationSeconds = 2 * 366 * 24 * 60 * 60
	// MaxLevel é o nível mais alto (auditado).
	MaxLevel = 3
	// HashSize em bytes.
	HashSize = 32
)

var (
	ParamsKey       = collections.NewPrefix("p_proof")
	IssuersKey      = collections.NewPrefix(1)
	NextIssuerIDKey = collections.NewPrefix(2)
	// AttestationsKey: (emissor, conta do atestador)
	AttestationsKey = collections.NewPrefix(3)
	BatchesKey      = collections.NewPrefix(4)
	NextBatchIDKey  = collections.NewPrefix(5)
	// BatchByRootKey: (emissor, raiz) -> id
	BatchByRootKey = collections.NewPrefix(6)
	// BatchByIssuerKey: (emissor, id)
	BatchByIssuerKey = collections.NewPrefix(7)
	// StatusListsKey: (emissor, lista)
	StatusListsKey = collections.NewPrefix(8)
)
