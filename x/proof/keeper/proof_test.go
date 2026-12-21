package keeper_test

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"testing"
	"time"

	storetypes "cosmossdk.io/store/types"
	addresscodec "github.com/cosmos/cosmos-sdk/codec/address"
	"github.com/cosmos/cosmos-sdk/runtime"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/stretchr/testify/require"

	"github.com/buynnex-corp/byx/x/proof/keeper"
	module "github.com/buynnex-corp/byx/x/proof/module"
	"github.com/buynnex-corp/byx/x/proof/types"
)

type fx struct {
	t   *testing.T
	ctx sdk.Context
	k   keeper.Keeper
	ms  types.MsgServer
	qs  types.QueryServer
}

func addr(s string) string { return sdk.AccAddress((s + "____________________")[:20]).String() }

var (
	ctl, op, attester, outsider = addr("controller"), addr("operator"), addr("attester"), addr("outsider")
	gov                         = authtypes.NewModuleAddress(types.GovModuleName).String()
	schema                      = bytes.Repeat([]byte{7}, 32)
)

func root(b byte) []byte { return bytes.Repeat([]byte{b}, 32) }

func pub(t *testing.T) []byte {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	return elliptic.MarshalCompressed(elliptic.P256(), k.X, k.Y)
}

func setup(t *testing.T) *fx {
	enc := moduletestutil.MakeTestEncodingConfig(module.AppModule{})
	key := storetypes.NewKVStoreKey(types.StoreKey)
	ctx := testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("t")).Ctx.WithBlockHeight(10).WithBlockTime(time.Unix(1_800_000_000, 0))
	k := keeper.NewKeeper(runtime.NewKVStoreService(key), enc.Codec, addresscodec.NewBech32Codec(sdk.GetConfig().GetBech32AccountAddrPrefix()), authtypes.NewModuleAddress(types.GovModuleName))
	gs := types.DefaultGenesis()
	gs.Params.Attesters = []string{attester}
	require.NoError(t, k.InitGenesis(ctx, *gs))
	return &fx{t: t, ctx: ctx, k: k, ms: keeper.NewMsgServerImpl(k), qs: keeper.NewQueryServerImpl(k)}
}

func (f *fx) at(h int64) sdk.Context {
	return f.ctx.WithBlockHeight(h).WithBlockTime(f.ctx.BlockTime().Add(time.Duration(h) * time.Second))
}

func (f *fx) register() (uint64, string) {
	r, err := f.ms.RegisterIssuer(f.ctx, &types.MsgRegisterIssuer{Controller: ctl, Operator: op, PublicKey: pub(f.t)})
	require.NoError(f.t, err)
	return r.IssuerId, r.KeyId
}

func (f *fx) batch(h int64, id uint64, key string, r byte) (uint64, error) {
	res, err := f.ms.SubmitBatch(f.at(h), &types.MsgSubmitBatch{Operator: op, IssuerId: id, KeyId: key, Root: root(r), SchemaHash: schema})
	if err != nil {
		return 0, err
	}
	return res.BatchId, nil
}

func (f *fx) review(id uint64) bool {
	r, err := f.qs.Batch(f.ctx, &types.QueryBatchRequest{Id: id})
	require.NoError(f.t, err)
	return r.UnderReview
}

func TestIssuerCannotRaiseItsOwnLevel(t *testing.T) {
	f := setup(t)
	id, _ := f.register()
	exp := f.ctx.BlockTime().Unix() + 1000
	level := func(ctx sdk.Context) uint32 {
		r, err := f.qs.Issuer(ctx, &types.QueryIssuerRequest{Id: id})
		require.NoError(t, err)
		return r.Level
	}
	for _, who := range []string{ctl, op, outsider} {
		_, err := f.ms.AttestIssuer(f.ctx, &types.MsgAttestIssuer{Attester: who, IssuerId: id, Level: 1, ExpiresAtUnix: exp})
		require.ErrorIs(t, err, types.ErrUnauthorized)
		_, err = f.ms.UpdateParams(f.ctx, &types.MsgUpdateParams{Authority: who, Params: types.Params{Attesters: []string{who}}})
		require.ErrorIs(t, err, types.ErrUnauthorized)
	}
	for _, bad := range []types.MsgAttestIssuer{{Level: 0, ExpiresAtUnix: exp}, {Level: 4, ExpiresAtUnix: exp}, {Level: 1, ExpiresAtUnix: 1}, {Level: 1, ExpiresAtUnix: exp + types.MaxAttestationSeconds}} {
		bad.Attester, bad.IssuerId = attester, id
		_, err := f.ms.AttestIssuer(f.ctx, &bad)
		require.ErrorIs(t, err, types.ErrInvalid)
	}
	_, err := f.ms.AttestIssuer(f.ctx, &types.MsgAttestIssuer{Attester: attester, IssuerId: id, Level: 2, ExpiresAtUnix: exp})
	require.NoError(t, err)
	require.EqualValues(t, 2, level(f.ctx))
	require.Zero(t, level(f.ctx.WithBlockTime(time.Unix(exp, 0))), "expired")

	// Entregar a operação ao próprio atestador derruba a atestação dele.
	_, err = f.ms.SetOperator(f.ctx, &types.MsgSetOperator{Controller: ctl, IssuerId: id, Operator: attester})
	require.NoError(t, err)
	require.Zero(t, level(f.ctx))
	_, err = f.ms.AttestIssuer(f.ctx, &types.MsgAttestIssuer{Attester: attester, IssuerId: id, Level: 3, ExpiresAtUnix: exp})
	require.ErrorIs(t, err, types.ErrAttesterConflict)
	_, err = f.ms.SetOperator(f.ctx, &types.MsgSetOperator{Controller: ctl, IssuerId: id, Operator: op})
	require.NoError(t, err)

	// Descredenciar o atestador zera o nível na hora.
	_, err = f.ms.AttestIssuer(f.ctx, &types.MsgAttestIssuer{Attester: attester, IssuerId: id, Level: 3, ExpiresAtUnix: exp})
	require.NoError(t, err)
	require.EqualValues(t, 3, level(f.ctx))
	_, err = f.ms.UpdateParams(f.ctx, &types.MsgUpdateParams{Authority: gov})
	require.NoError(t, err)
	require.Zero(t, level(f.ctx))

	// Atestadores trocados não se acumulam no estado.
	for _, who := range []string{addr("att2"), addr("att3"), addr("att4")} {
		_, err = f.ms.UpdateParams(f.ctx, &types.MsgUpdateParams{Authority: gov, Params: types.Params{Attesters: []string{who}}})
		require.NoError(t, err)
		_, err = f.ms.AttestIssuer(f.ctx, &types.MsgAttestIssuer{Attester: who, IssuerId: id, Level: 1, ExpiresAtUnix: exp})
		require.NoError(t, err)
		r, err := f.qs.Issuer(f.ctx, &types.QueryIssuerRequest{Id: id})
		require.NoError(t, err)
		require.Len(t, r.Attestations, 1)
	}
}

func TestBatchIsIdempotentAndBoundToAnOpenKey(t *testing.T) {
	f := setup(t)
	id, key := f.register()
	b1, err := f.batch(20, id, key, 1)
	require.NoError(t, err)
	again, err := f.batch(25, id, key, 1)
	require.NoError(t, err)
	require.Equal(t, b1, again, "a lost answer never anchors twice")
	got, err := f.k.Batches.Get(f.ctx, b1)
	require.NoError(t, err)
	require.EqualValues(t, 20, got.Height, "the first time stands")
	require.Equal(t, f.at(20).BlockTime().Unix(), got.TimeUnix)

	_, err = f.ms.SubmitBatch(f.ctx, &types.MsgSubmitBatch{Operator: op, IssuerId: id, KeyId: key, Root: root(1), SchemaHash: root(8)})
	require.ErrorIs(t, err, types.ErrBatchConflict)
	for _, who := range []string{ctl, outsider} {
		_, err = f.ms.SubmitBatch(f.ctx, &types.MsgSubmitBatch{Operator: who, IssuerId: id, KeyId: key, Root: root(2), SchemaHash: schema})
		require.ErrorIs(t, err, types.ErrUnauthorized)
	}
	_, err = f.ms.SubmitBatch(f.ctx, &types.MsgSubmitBatch{Operator: op, IssuerId: id, KeyId: key, Root: []byte{1}, SchemaHash: schema})
	require.ErrorIs(t, err, types.ErrInvalid)

	// Rotação: chave nova assina, a aposentada não ancora mais, e o lote antigo segue válido.
	nk, err := f.ms.AddIssuerKey(f.at(30), &types.MsgAddIssuerKey{Controller: ctl, IssuerId: id, PublicKey: pub(t)})
	require.NoError(t, err)
	_, err = f.ms.RetireIssuerKey(f.at(31), &types.MsgRetireIssuerKey{Controller: ctl, IssuerId: id, KeyId: key})
	require.NoError(t, err)
	_, err = f.batch(32, id, key, 3)
	require.ErrorIs(t, err, types.ErrKeyClosed)
	_, err = f.batch(32, id, nk.KeyId, 3)
	require.NoError(t, err)
	require.False(t, f.review(b1))
	// repetir o lote antigo depois da rotação ainda responde com ele
	again, err = f.batch(33, id, key, 1)
	require.NoError(t, err)
	require.Equal(t, b1, again)

	list, err := f.qs.Batches(f.ctx, &types.QueryBatchesRequest{IssuerId: id})
	require.NoError(t, err)
	require.Len(t, list.Batches, 2)
}

func TestLeakedKeyPutsBatchesUnderReview(t *testing.T) {
	f := setup(t)
	id, key := f.register()
	before, _ := f.batch(20, id, key, 1)
	good, _ := f.batch(30, id, key, 2)
	forged, _ := f.batch(31, id, key, 3)
	report := func(h, from int64) error {
		_, err := f.ms.ReportIssuerKey(f.at(h), &types.MsgReportIssuerKey{Controller: ctl, IssuerId: id, KeyId: key, SuspectFromHeight: from})
		return err
	}
	require.ErrorIs(t, report(40, 41), types.ErrInvalid)
	require.NoError(t, report(40, 25))
	require.ErrorIs(t, report(41, 26), types.ErrInvalid, "the interval never shrinks")
	_, err := f.batch(41, id, key, 4)
	require.ErrorIs(t, err, types.ErrKeyClosed)
	require.False(t, f.review(before))
	require.True(t, f.review(good))
	require.True(t, f.review(forged))

	_, err = f.ms.ReconfirmBatch(f.ctx, &types.MsgReconfirmBatch{Controller: op, BatchId: good})
	require.ErrorIs(t, err, types.ErrUnauthorized, "the operator account may have leaked with the key")
	_, err = f.ms.ReconfirmBatch(f.ctx, &types.MsgReconfirmBatch{Controller: ctl, BatchId: before})
	require.ErrorIs(t, err, types.ErrNotUnderReview)
	_, err = f.ms.ReconfirmBatch(f.at(42), &types.MsgReconfirmBatch{Controller: ctl, BatchId: good})
	require.NoError(t, err)
	require.False(t, f.review(good))
	require.True(t, f.review(forged))

	// uma chave fechada não volta
	i, err := f.k.Issuers.Get(f.ctx, id)
	require.NoError(t, err)
	_, err = f.ms.AddIssuerKey(f.ctx, &types.MsgAddIssuerKey{Controller: ctl, IssuerId: id, PublicKey: i.Keys[0].PublicKey})
	require.ErrorIs(t, err, types.ErrKeyExists)
}

func TestControllerHandoverAndRecovery(t *testing.T) {
	f := setup(t)
	id, _ := f.register()
	_, err := f.ms.ProposeController(f.ctx, &types.MsgProposeController{Controller: op, IssuerId: id, NewController: op})
	require.ErrorIs(t, err, types.ErrUnauthorized)
	_, err = f.ms.AcceptController(f.ctx, &types.MsgAcceptController{NewController: outsider, IssuerId: id})
	require.ErrorIs(t, err, types.ErrUnauthorized)
	_, err = f.ms.ProposeController(f.ctx, &types.MsgProposeController{Controller: ctl, IssuerId: id, NewController: outsider})
	require.NoError(t, err)
	_, err = f.ms.AcceptController(f.ctx, &types.MsgAcceptController{NewController: outsider, IssuerId: id})
	require.NoError(t, err)
	_, err = f.ms.SetOperator(f.ctx, &types.MsgSetOperator{Controller: ctl, IssuerId: id, Operator: ctl})
	require.ErrorIs(t, err, types.ErrUnauthorized, "the old controller is out")

	_, err = f.ms.RecoverIssuer(f.ctx, &types.MsgRecoverIssuer{Authority: ctl, IssuerId: id, NewController: ctl})
	require.ErrorIs(t, err, types.ErrUnauthorized)
	_, err = f.ms.RecoverIssuer(f.ctx, &types.MsgRecoverIssuer{Authority: gov, IssuerId: id, NewController: ctl})
	require.NoError(t, err)
	_, err = f.ms.SetOperator(f.ctx, &types.MsgSetOperator{Controller: ctl, IssuerId: id, Operator: op})
	require.NoError(t, err)
}

func TestStatusListOnlyMovesForward(t *testing.T) {
	f := setup(t)
	id, _ := f.register()
	publish := func(who string, v uint64, h byte) error {
		_, err := f.ms.PublishStatusList(f.ctx, &types.MsgPublishStatusList{Operator: who, IssuerId: id, ListId: 1, Version: v, Hash: root(h)})
		return err
	}
	require.ErrorIs(t, publish(op, 0, 1), types.ErrStatusVersion)
	require.ErrorIs(t, publish(outsider, 1, 1), types.ErrUnauthorized)
	require.NoError(t, publish(op, 1, 1))
	require.NoError(t, publish(op, 1, 1), "retry")
	require.ErrorIs(t, publish(op, 1, 2), types.ErrStatusVersion, "same version, other content")
	require.ErrorIs(t, publish(op, 3, 2), types.ErrStatusVersion)
	require.NoError(t, publish(op, 2, 2))
	require.ErrorIs(t, publish(op, 1, 1), types.ErrStatusVersion, "an old list never comes back")
}

func TestGenesisRoundTrip(t *testing.T) {
	f := setup(t)
	id, key := f.register()
	_, err := f.batch(20, id, key, 1)
	require.NoError(t, err)
	_, err = f.ms.AttestIssuer(f.ctx, &types.MsgAttestIssuer{Attester: attester, IssuerId: id, Level: 1, ExpiresAtUnix: f.ctx.BlockTime().Unix() + 5})
	require.NoError(t, err)
	_, err = f.ms.PublishStatusList(f.ctx, &types.MsgPublishStatusList{Operator: op, IssuerId: id, ListId: 1, Version: 1, Hash: root(1)})
	require.NoError(t, err)
	gs, err := f.k.ExportGenesis(f.ctx)
	require.NoError(t, err)
	g := setup(t)
	require.NoError(t, g.k.InitGenesis(g.ctx, *gs))
	out, err := g.k.ExportGenesis(g.ctx)
	require.NoError(t, err)
	require.Equal(t, gs, out)
	// índices também voltam
	b, err := keeper.NewMsgServerImpl(g.k).SubmitBatch(g.ctx, &types.MsgSubmitBatch{Operator: op, IssuerId: id, KeyId: key, Root: root(1), SchemaHash: schema})
	require.NoError(t, err)
	require.EqualValues(t, 1, b.BatchId)

	gs.Batches[0].Height = 5 // antes de a chave existir
	require.ErrorContains(t, gs.Validate(), "not authorized at height")
}

func TestRejectsBadKeys(t *testing.T) {
	f := setup(t)
	good := pub(t)
	for _, bad := range [][]byte{nil, good[:32], append([]byte{5}, good[1:]...), bytes.Repeat([]byte{0xff}, 33)} {
		_, err := f.ms.RegisterIssuer(f.ctx, &types.MsgRegisterIssuer{Controller: ctl, Operator: op, PublicKey: bad})
		require.ErrorIs(t, err, types.ErrInvalid)
	}
}
