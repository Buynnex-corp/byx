package keeper

import (
	"context"
	"errors"
	"fmt"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	corestore "cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"

	"github.com/buynnex-corp/byx/x/proof/types"
)

// Keeper guarda só compromissos e quem pode emiti-los. Nenhum dado pessoal entra aqui.
type Keeper struct {
	addressCodec address.Codec
	authority    []byte

	Schema        collections.Schema
	Params        collections.Item[types.Params]
	Issuers       collections.Map[uint64, types.Issuer]
	NextIssuerID  collections.Sequence
	Attestations  collections.Map[collections.Pair[uint64, []byte], types.Attestation]
	Batches       collections.Map[uint64, types.Batch]
	NextBatchID   collections.Sequence
	BatchByRoot   collections.Map[collections.Pair[uint64, []byte], uint64]
	BatchByIssuer collections.KeySet[collections.Pair[uint64, uint64]]
	StatusLists   collections.Map[collections.Pair[uint64, uint64], types.StatusList]
}

func NewKeeper(storeService corestore.KVStoreService, cdc codec.Codec, addressCodec address.Codec, authority []byte) Keeper {
	if _, err := addressCodec.BytesToString(authority); err != nil {
		panic(fmt.Sprintf("invalid authority address %s: %s", authority, err))
	}
	sb := collections.NewSchemaBuilder(storeService)
	u64, pairU64 := collections.Uint64Key, collections.PairKeyCodec(collections.Uint64Key, collections.Uint64Key)
	u64Bytes := collections.PairKeyCodec(collections.Uint64Key, collections.BytesKey)
	k := Keeper{
		addressCodec:  addressCodec,
		authority:     authority,
		Params:        collections.NewItem(sb, types.ParamsKey, "params", codec.CollValue[types.Params](cdc)),
		Issuers:       collections.NewMap(sb, types.IssuersKey, "issuers", u64, codec.CollValue[types.Issuer](cdc)),
		NextIssuerID:  collections.NewSequence(sb, types.NextIssuerIDKey, "next_issuer_id"),
		Attestations:  collections.NewMap(sb, types.AttestationsKey, "attestations", u64Bytes, codec.CollValue[types.Attestation](cdc)),
		Batches:       collections.NewMap(sb, types.BatchesKey, "batches", u64, codec.CollValue[types.Batch](cdc)),
		NextBatchID:   collections.NewSequence(sb, types.NextBatchIDKey, "next_batch_id"),
		BatchByRoot:   collections.NewMap(sb, types.BatchByRootKey, "batch_by_root", u64Bytes, collections.Uint64Value),
		BatchByIssuer: collections.NewKeySet(sb, types.BatchByIssuerKey, "batch_by_issuer", pairU64),
		StatusLists:   collections.NewMap(sb, types.StatusListsKey, "status_lists", pairU64, codec.CollValue[types.StatusList](cdc)),
	}
	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}
	k.Schema = schema
	return k
}

// GetAuthority returns the module's authority.
func (k Keeper) GetAuthority() []byte { return k.authority }

// Level devolve o maior nível não vencido dado por quem ainda está credenciado.
func (k Keeper) Level(ctx context.Context, atts []types.Attestation, now int64) (uint32, error) {
	p, err := k.Params.Get(ctx)
	if err != nil {
		return 0, err
	}
	accredited := map[string]bool{}
	for _, a := range p.Attesters {
		accredited[a] = true
	}
	var level uint32
	for _, a := range atts {
		if accredited[a.Attester] && a.ExpiresAtUnix > now && a.Level > level {
			level = a.Level
		}
	}
	return level, nil
}

// activeAttestations lê só as atestações de quem está credenciado agora, uma leitura por atestador.
// O custo não cresce com o histórico.
func (k Keeper) activeAttestations(ctx context.Context, issuerID uint64) ([]types.Attestation, error) {
	p, err := k.Params.Get(ctx)
	if err != nil {
		return nil, err
	}
	var out []types.Attestation
	for _, who := range p.Attesters {
		addr, err := k.addressCodec.StringToBytes(who)
		if err != nil {
			return nil, err
		}
		a, err := k.Attestations.Get(ctx, collections.Join(issuerID, addr))
		if errors.Is(err, collections.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, nil
}

func (k Keeper) issuerAttestations(ctx context.Context, issuerID uint64) ([]types.Attestation, error) {
	var out []types.Attestation
	err := k.Attestations.Walk(ctx, collections.NewPrefixedPairRange[uint64, []byte](issuerID), func(_ collections.Pair[uint64, []byte], a types.Attestation) (bool, error) {
		out = append(out, a)
		return false, nil
	})
	return out, err
}
