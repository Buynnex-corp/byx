package keeper

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strconv"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/buynnex-corp/byx/x/proof/types"
)

func emit(ctx context.Context, event string, issuerID uint64, kv ...string) {
	attrs := []sdk.Attribute{sdk.NewAttribute("issuer_id", strconv.FormatUint(issuerID, 10))}
	for i := 0; i+1 < len(kv); i += 2 {
		attrs = append(attrs, sdk.NewAttribute(kv[i], kv[i+1]))
	}
	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(sdk.NewEvent("proof_"+event, attrs...))
}

func (k msgServer) checkAuthority(addr string) error {
	bz, err := k.addressCodec.StringToBytes(addr)
	if err != nil || !bytes.Equal(bz, k.authority) {
		return errorsmod.Wrap(types.ErrUnauthorized, "only the module authority")
	}
	return nil
}

func (k msgServer) checkAddress(addr string) error {
	if _, err := k.addressCodec.StringToBytes(addr); err != nil {
		return errorsmod.Wrapf(types.ErrInvalid, "address %q: %s", addr, err)
	}
	return nil
}

func (k msgServer) issuer(ctx context.Context, id uint64) (types.Issuer, error) {
	i, err := k.Issuers.Get(ctx, id)
	if errors.Is(err, collections.ErrNotFound) {
		return i, errorsmod.Wrapf(types.ErrIssuerNotFound, "issuer %d", id)
	}
	return i, err
}

func (k msgServer) controlled(ctx context.Context, id uint64, controller string) (types.Issuer, error) {
	i, err := k.issuer(ctx, id)
	if err != nil {
		return i, err
	}
	if i.Controller != controller {
		return i, errorsmod.Wrap(types.ErrUnauthorized, "only the issuer controller")
	}
	return i, nil
}

// operated aceita só o operador. A controladora fica fora do dia a dia; se precisar, ela troca o operador.
func (k msgServer) operated(ctx context.Context, id uint64, operator string) (types.Issuer, error) {
	i, err := k.issuer(ctx, id)
	if err != nil {
		return i, err
	}
	if i.Operator != operator {
		return i, errorsmod.Wrap(types.ErrUnauthorized, "only the issuer operator")
	}
	return i, nil
}

// dropSelfAttestations remove atestações dadas por quem passou a controlar ou operar o emissor.
func (k msgServer) dropSelfAttestations(ctx context.Context, i types.Issuer) error {
	for _, a := range []string{i.Controller, i.Operator} {
		bz, err := k.addressCodec.StringToBytes(a)
		if err != nil {
			return err
		}
		if err := k.Attestations.Remove(ctx, collections.Join(i.Id, bz)); err != nil {
			return err
		}
	}
	return nil
}

// pruneAttestations apaga as atestações do emissor que já não contam: vencidas ou de quem foi descredenciado.
// Assim o total por emissor nunca passa do número de atestadores credenciados. O histórico fica nos eventos.
func (k msgServer) pruneAttestations(ctx context.Context, issuerID uint64, accredited []string, now int64) error {
	atts, err := k.issuerAttestations(ctx, issuerID)
	if err != nil {
		return err
	}
	for _, a := range atts {
		if a.ExpiresAtUnix > now && slices.Contains(accredited, a.Attester) {
			continue
		}
		addr, err := k.addressCodec.StringToBytes(a.Attester)
		if err != nil {
			return err
		}
		if err := k.Attestations.Remove(ctx, collections.Join(issuerID, addr)); err != nil {
			return err
		}
	}
	return nil
}

func (k msgServer) UpdateParams(ctx context.Context, msg *types.MsgUpdateParams) (*types.MsgUpdateParamsResponse, error) {
	if err := k.checkAuthority(msg.Authority); err != nil {
		return nil, err
	}
	if err := msg.Params.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalid, err.Error())
	}
	return &types.MsgUpdateParamsResponse{}, k.Params.Set(ctx, msg.Params)
}

func (k msgServer) RegisterIssuer(ctx context.Context, msg *types.MsgRegisterIssuer) (*types.MsgRegisterIssuerResponse, error) {
	if err := errors.Join(k.checkAddress(msg.Controller), k.checkAddress(msg.Operator)); err != nil {
		return nil, err
	}
	keyID, err := types.KeyID(msg.PublicKey)
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalid, err.Error())
	}
	id, err := k.NextIssuerID.Next(ctx)
	if err != nil {
		return nil, err
	}
	h := sdk.UnwrapSDKContext(ctx).BlockHeight()
	i := types.Issuer{Id: id, Controller: msg.Controller, Operator: msg.Operator, CreatedHeight: h,
		Keys: []types.IssuerKey{{KeyId: keyID, PublicKey: msg.PublicKey, FromHeight: h}}}
	if err := k.Issuers.Set(ctx, id, i); err != nil {
		return nil, err
	}
	emit(ctx, "issuer_registered", id, "controller", msg.Controller, "key_id", keyID)
	return &types.MsgRegisterIssuerResponse{IssuerId: id, KeyId: keyID}, nil
}

func (k msgServer) AddIssuerKey(ctx context.Context, msg *types.MsgAddIssuerKey) (*types.MsgAddIssuerKeyResponse, error) {
	i, err := k.controlled(ctx, msg.IssuerId, msg.Controller)
	if err != nil {
		return nil, err
	}
	keyID, err := types.KeyID(msg.PublicKey)
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalid, err.Error())
	}
	if i.Key(keyID) >= 0 {
		return nil, types.ErrKeyExists // uma chave fechada ou vazada nunca volta
	}
	open := 0
	for _, key := range i.Keys {
		if key.Open() {
			open++
		}
	}
	if len(i.Keys) >= types.MaxKeysPerIssuer || open >= types.MaxOpenKeys {
		return nil, types.ErrTooManyKeys
	}
	i.Keys = append(i.Keys, types.IssuerKey{KeyId: keyID, PublicKey: msg.PublicKey, FromHeight: sdk.UnwrapSDKContext(ctx).BlockHeight()})
	if err := k.Issuers.Set(ctx, i.Id, i); err != nil {
		return nil, err
	}
	emit(ctx, "key_added", i.Id, "key_id", keyID)
	return &types.MsgAddIssuerKeyResponse{KeyId: keyID}, nil
}

func (k msgServer) RetireIssuerKey(ctx context.Context, msg *types.MsgRetireIssuerKey) (*types.MsgRetireIssuerKeyResponse, error) {
	i, err := k.controlled(ctx, msg.IssuerId, msg.Controller)
	if err != nil {
		return nil, err
	}
	n := i.Key(msg.KeyId)
	if n < 0 {
		return nil, types.ErrKeyNotFound
	}
	if !i.Keys[n].Open() {
		return nil, types.ErrKeyClosed
	}
	i.Keys[n].ToHeight = sdk.UnwrapSDKContext(ctx).BlockHeight()
	emit(ctx, "key_retired", i.Id, "key_id", msg.KeyId)
	return &types.MsgRetireIssuerKeyResponse{}, k.Issuers.Set(ctx, i.Id, i)
}

// ReportIssuerKey também serve para uma chave já aposentada: o vazamento pode ser descoberto depois.
// O início do intervalo só pode recuar; encurtá-lo esconderia lotes suspeitos.
func (k msgServer) ReportIssuerKey(ctx context.Context, msg *types.MsgReportIssuerKey) (*types.MsgReportIssuerKeyResponse, error) {
	i, err := k.controlled(ctx, msg.IssuerId, msg.Controller)
	if err != nil {
		return nil, err
	}
	n := i.Key(msg.KeyId)
	if n < 0 {
		return nil, types.ErrKeyNotFound
	}
	key := &i.Keys[n]
	if key.Open() {
		key.ToHeight = sdk.UnwrapSDKContext(ctx).BlockHeight()
	}
	if msg.SuspectFromHeight < key.FromHeight || msg.SuspectFromHeight < 1 || msg.SuspectFromHeight > key.ToHeight {
		return nil, errorsmod.Wrapf(types.ErrInvalid, "suspect_from_height must be between %d and %d", max(key.FromHeight, 1), key.ToHeight)
	}
	if key.SuspectFromHeight > 0 && msg.SuspectFromHeight > key.SuspectFromHeight {
		return nil, errorsmod.Wrap(types.ErrInvalid, "a suspect interval can only grow")
	}
	key.SuspectFromHeight = msg.SuspectFromHeight
	emit(ctx, "key_reported", i.Id, "key_id", msg.KeyId, "suspect_from_height", strconv.FormatInt(msg.SuspectFromHeight, 10))
	return &types.MsgReportIssuerKeyResponse{}, k.Issuers.Set(ctx, i.Id, i)
}

func (k msgServer) ReconfirmBatch(ctx context.Context, msg *types.MsgReconfirmBatch) (*types.MsgReconfirmBatchResponse, error) {
	b, err := k.Batches.Get(ctx, msg.BatchId)
	if err != nil {
		return nil, types.ErrBatchNotFound
	}
	i, err := k.controlled(ctx, b.IssuerId, msg.Controller)
	if err != nil {
		return nil, err
	}
	if !b.UnderReview(i) {
		return nil, types.ErrNotUnderReview
	}
	b.ReconfirmedHeight = sdk.UnwrapSDKContext(ctx).BlockHeight()
	emit(ctx, "batch_reconfirmed", i.Id, "batch_id", strconv.FormatUint(b.Id, 10))
	return &types.MsgReconfirmBatchResponse{}, k.Batches.Set(ctx, b.Id, b)
}

func (k msgServer) SetOperator(ctx context.Context, msg *types.MsgSetOperator) (*types.MsgSetOperatorResponse, error) {
	i, err := k.controlled(ctx, msg.IssuerId, msg.Controller)
	if err != nil {
		return nil, err
	}
	if err := k.checkAddress(msg.Operator); err != nil {
		return nil, err
	}
	i.Operator = msg.Operator
	if err := k.dropSelfAttestations(ctx, i); err != nil {
		return nil, err
	}
	emit(ctx, "operator_set", i.Id, "operator", msg.Operator)
	return &types.MsgSetOperatorResponse{}, k.Issuers.Set(ctx, i.Id, i)
}

func (k msgServer) ProposeController(ctx context.Context, msg *types.MsgProposeController) (*types.MsgProposeControllerResponse, error) {
	i, err := k.controlled(ctx, msg.IssuerId, msg.Controller)
	if err != nil {
		return nil, err
	}
	if msg.NewController != "" {
		if err := k.checkAddress(msg.NewController); err != nil {
			return nil, err
		}
	}
	i.PendingController = msg.NewController
	return &types.MsgProposeControllerResponse{}, k.Issuers.Set(ctx, i.Id, i)
}

func (k msgServer) AcceptController(ctx context.Context, msg *types.MsgAcceptController) (*types.MsgAcceptControllerResponse, error) {
	i, err := k.issuer(ctx, msg.IssuerId)
	if err != nil {
		return nil, err
	}
	if i.PendingController == "" || i.PendingController != msg.NewController {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "not the proposed controller")
	}
	return &types.MsgAcceptControllerResponse{}, k.setController(ctx, i, msg.NewController, "controller_changed")
}

func (k msgServer) RecoverIssuer(ctx context.Context, msg *types.MsgRecoverIssuer) (*types.MsgRecoverIssuerResponse, error) {
	if err := k.checkAuthority(msg.Authority); err != nil {
		return nil, err
	}
	i, err := k.issuer(ctx, msg.IssuerId)
	if err != nil {
		return nil, err
	}
	if err := k.checkAddress(msg.NewController); err != nil {
		return nil, err
	}
	return &types.MsgRecoverIssuerResponse{}, k.setController(ctx, i, msg.NewController, "controller_recovered")
}

func (k msgServer) setController(ctx context.Context, i types.Issuer, controller, event string) error {
	previous := i.Controller
	i.Controller, i.PendingController = controller, ""
	if err := k.dropSelfAttestations(ctx, i); err != nil {
		return err
	}
	emit(ctx, event, i.Id, "previous", previous, "controller", controller)
	return k.Issuers.Set(ctx, i.Id, i)
}

func (k msgServer) AttestIssuer(ctx context.Context, msg *types.MsgAttestIssuer) (*types.MsgAttestIssuerResponse, error) {
	p, err := k.Params.Get(ctx)
	if err != nil {
		return nil, err
	}
	accredited := false
	for _, a := range p.Attesters {
		accredited = accredited || a == msg.Attester
	}
	if !accredited {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "not an accredited attester")
	}
	i, err := k.issuer(ctx, msg.IssuerId)
	if err != nil {
		return nil, err
	}
	if msg.Attester == i.Controller || msg.Attester == i.Operator {
		return nil, types.ErrAttesterConflict
	}
	if msg.Level == 0 || msg.Level > types.MaxLevel {
		return nil, errorsmod.Wrapf(types.ErrInvalid, "level must be 1..%d", types.MaxLevel)
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	now := sdkCtx.BlockTime().Unix()
	if msg.ExpiresAtUnix <= now || msg.ExpiresAtUnix > now+types.MaxAttestationSeconds {
		return nil, errorsmod.Wrap(types.ErrInvalid, "expires_at_unix must be in the future and at most two years ahead")
	}
	addr, err := k.addressCodec.StringToBytes(msg.Attester)
	if err != nil {
		return nil, err
	}
	if err := k.pruneAttestations(ctx, i.Id, p.Attesters, now); err != nil {
		return nil, err
	}
	emit(ctx, "issuer_attested", i.Id, "attester", msg.Attester, "level", strconv.FormatUint(uint64(msg.Level), 10))
	return &types.MsgAttestIssuerResponse{}, k.Attestations.Set(ctx, collections.Join(i.Id, addr),
		types.Attestation{IssuerId: i.Id, Attester: msg.Attester, Level: msg.Level, ExpiresAtUnix: msg.ExpiresAtUnix, Height: sdkCtx.BlockHeight()})
}

func (k msgServer) RevokeAttestation(ctx context.Context, msg *types.MsgRevokeAttestation) (*types.MsgRevokeAttestationResponse, error) {
	addr, err := k.addressCodec.StringToBytes(msg.Attester)
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalid, err.Error())
	}
	key := collections.Join(msg.IssuerId, addr)
	if found, err := k.Attestations.Has(ctx, key); err != nil || !found {
		return nil, errorsmod.Wrap(types.ErrInvalid, "no attestation by this account")
	}
	emit(ctx, "attestation_revoked", msg.IssuerId, "attester", msg.Attester)
	return &types.MsgRevokeAttestationResponse{}, k.Attestations.Remove(ctx, key)
}

func (k msgServer) SubmitBatch(ctx context.Context, msg *types.MsgSubmitBatch) (*types.MsgSubmitBatchResponse, error) {
	i, err := k.operated(ctx, msg.IssuerId, msg.Operator)
	if err != nil {
		return nil, err
	}
	if len(msg.Root) != types.HashSize || len(msg.SchemaHash) != types.HashSize {
		return nil, errorsmod.Wrapf(types.ErrInvalid, "root and schema_hash must have %d bytes", types.HashSize)
	}
	// Repetição após resposta perdida: devolve o lote que já existe.
	if id, err := k.BatchByRoot.Get(ctx, collections.Join(i.Id, msg.Root)); err == nil {
		b, err := k.Batches.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		if b.KeyId != msg.KeyId || !bytes.Equal(b.SchemaHash, msg.SchemaHash) {
			return nil, types.ErrBatchConflict
		}
		return &types.MsgSubmitBatchResponse{BatchId: id}, nil
	} else if !errors.Is(err, collections.ErrNotFound) {
		return nil, err
	}
	n := i.Key(msg.KeyId)
	if n < 0 {
		return nil, types.ErrKeyNotFound
	}
	if !i.Keys[n].Open() {
		return nil, types.ErrKeyClosed
	}
	id, err := k.NextBatchID.Next(ctx)
	if err != nil {
		return nil, err
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	b := types.Batch{Id: id, IssuerId: i.Id, KeyId: msg.KeyId, Root: msg.Root, SchemaHash: msg.SchemaHash,
		Height: sdkCtx.BlockHeight(), TimeUnix: sdkCtx.BlockTime().Unix()}
	if err := k.storeBatch(ctx, b); err != nil {
		return nil, err
	}
	emit(ctx, "batch_anchored", i.Id, "batch_id", strconv.FormatUint(id, 10))
	return &types.MsgSubmitBatchResponse{BatchId: id}, nil
}

func (k msgServer) PublishStatusList(ctx context.Context, msg *types.MsgPublishStatusList) (*types.MsgPublishStatusListResponse, error) {
	i, err := k.operated(ctx, msg.IssuerId, msg.Operator)
	if err != nil {
		return nil, err
	}
	if msg.ListId == 0 || len(msg.Hash) != types.HashSize {
		return nil, errorsmod.Wrapf(types.ErrInvalid, "list_id must be > 0 and hash must have %d bytes", types.HashSize)
	}
	key := collections.Join(i.Id, msg.ListId)
	current, err := k.StatusLists.Get(ctx, key)
	if err != nil && !errors.Is(err, collections.ErrNotFound) {
		return nil, err
	}
	if msg.Version == current.Version && msg.Version > 0 && bytes.Equal(msg.Hash, current.Hash) {
		return &types.MsgPublishStatusListResponse{}, nil
	}
	if msg.Version != current.Version+1 {
		return nil, errorsmod.Wrapf(types.ErrStatusVersion, "expected %d, got %d", current.Version+1, msg.Version)
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	emit(ctx, "status_list_published", i.Id, "list_id", strconv.FormatUint(msg.ListId, 10), "version", strconv.FormatUint(msg.Version, 10))
	return &types.MsgPublishStatusListResponse{}, k.StatusLists.Set(ctx, key, types.StatusList{IssuerId: i.Id, ListId: msg.ListId,
		Version: msg.Version, Hash: msg.Hash, Height: sdkCtx.BlockHeight(), TimeUnix: sdkCtx.BlockTime().Unix()})
}
