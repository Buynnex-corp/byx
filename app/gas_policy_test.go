package app

import (
	"encoding/json"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"cosmossdk.io/log"
	"cosmossdk.io/x/feegrant"
	cert "github.com/buynnex-corp/byx/x/certificados/types"
	lojas "github.com/buynnex-corp/byx/x/lojas/types"
	payments "github.com/buynnex-corp/byx/x/payments/types"
	abci "github.com/cometbft/cometbft/abci/types"
	cmt "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	sims "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	auth "github.com/cosmos/cosmos-sdk/x/auth/types"
	bank "github.com/cosmos/cosmos-sdk/x/bank/types"
	gov "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	slashing "github.com/cosmos/cosmos-sdk/x/slashing/types"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

type gasPolicyObservation struct {
	Operation        string `json:"operation"`
	Payload          int    `json:"payload_bytes"`
	Trial            int    `json:"trial"`
	TxBytes          int    `json:"tx_bytes"`
	GasWanted        int64  `json:"gas_wanted"`
	GasUsed          int64  `json:"gas_used"`
	SimulationGas    uint64 `json:"simulation_gas"`
	SimulationError  string `json:"simulation_error,omitempty"`
	Code             uint32 `json:"code"`
	Events           int    `json:"events"`
	AnteFeeCollected int64  `json:"ante_fee_collected_ubyx"`
	Log              string `json:"log,omitempty"`
}

// These funded keys and genesis records exist only inside an in-memory app.
func gasPolicyFixture(t *testing.T, minPrice string, operation ...string) (*App, *secp256k1.PrivKey, string, string) {
	t.Helper()
	app := New(log.NewNopLogger(), dbm.NewMemDB(), nil, true, viper.New(), baseapp.SetChainID(CanonicalChainID), baseapp.SetMinGasPrices(minPrice))
	key := secp256k1.GenPrivKeyFromSecret([]byte("gas policy synthetic signer"))
	addr := sdk.AccAddress(key.PubKey().Address())
	receiver := sdk.AccAddress(secp256k1.GenPrivKeyFromSecret([]byte("gas policy synthetic receiver")).PubKey().Address()).String()
	vals, err := sims.CreateRandomValidatorSet()
	require.NoError(t, err)
	genesis, err := sims.GenesisStateWithValSet(app.AppCodec(), app.DefaultGenesis(), vals,
		[]auth.GenesisAccount{auth.NewBaseAccountWithAddress(addr)}, bank.Balance{Address: addr.String(), Coins: sdk.NewCoins(sdk.NewInt64Coin("ubyx", 100_000_000))},
		bank.Balance{Address: auth.NewModuleAddress(lojas.ModuleName).String(), Coins: sdk.NewCoins(sdk.NewInt64Coin("ubyx", 10_000_000))})
	require.NoError(t, err)
	owner := addr.String()
	if len(operation) > 0 && (operation[0] == "payment_pay" || operation[0] == "payment_with_certificate") {
		owner = receiver
	}
	lg := lojas.DefaultGenesis()
	lg.MerchantList = []lojas.Merchant{{Id: 1, Creator: owner, Nome: "QA", Saldo: "100000", KycStatus: "pending"}, {Id: 2, Creator: receiver, Nome: "recipient", Saldo: "0", KycStatus: "pending"}}
	lg.MerchantCount = 3
	genesis[lojas.ModuleName] = app.AppCodec().MustMarshalJSON(lg)
	pg := payments.DefaultGenesis()
	pg.PaymentRequests = []payments.PaymentRequest{{Id: 1, LojaId: 1, AmountUbyx: 1000, Memo: "seed", Status: payments.PaymentStatus_PAYMENT_STATUS_PENDING, CreatedAtUnix: 1_700_000_000, ExpiresAtUnix: 1_700_001_000}, {Id: 2, LojaId: 1, AmountUbyx: 1000, Status: payments.PaymentStatus_PAYMENT_STATUS_PENDING, CreatedAtUnix: 1_699_990_000, ExpiresAtUnix: 1_699_991_000}}
	pg.PaymentRequestCount = 3
	genesis[payments.ModuleName] = app.AppCodec().MustMarshalJSON(pg)
	cg := cert.DefaultGenesis()
	cg.Certificates = []cert.Certificate{{Id: 1, MerchantId: 1, Issuer: addr.String(), Owner: addr.String(), SerialHash: "seed"}}
	cg.CertificateCount = 1
	genesis[cert.ModuleName] = app.AppCodec().MustMarshalJSON(cg)
	sg := slashing.DefaultGenesisState()
	consAddr := sdk.ConsAddress(vals.Validators[0].Address)
	sg.SigningInfos = []slashing.SigningInfo{{Address: consAddr.String(), ValidatorSigningInfo: slashing.NewValidatorSigningInfo(consAddr, 0, 0, time.Unix(0, 0).UTC(), false, 0)}}
	genesis[slashing.ModuleName] = app.AppCodec().MustMarshalJSON(sg)
	encoded, err := json.Marshal(genesis)
	require.NoError(t, err)
	_, err = app.InitChain(&abci.RequestInitChain{ChainId: CanonicalChainID, Time: time.Unix(1_700_000_000, 0).UTC(), AppStateBytes: encoded})
	require.NoError(t, err)
	_, err = app.FinalizeBlock(&abci.RequestFinalizeBlock{Height: 1, Time: time.Unix(1_700_000_001, 0).UTC()})
	require.NoError(t, err)
	_, err = app.Commit()
	require.NoError(t, err)
	return app, key, addr.String(), receiver
}

func gasPolicyTx(t *testing.T, app *App, key *secp256k1.PrivKey, msg sdk.Msg, fee int64, gas, seq uint64) []byte {
	t.Helper()
	ctx := app.NewContextLegacy(true, cmt.Header{ChainID: CanonicalChainID, Height: 2, Time: time.Unix(1_700_000_001, 0).UTC()})
	account := app.AuthKeeper.GetAccount(ctx, sdk.AccAddress(key.PubKey().Address()))
	tx, err := sims.GenSignedMockTx(rand.New(rand.NewSource(1)), app.TxConfig(), []sdk.Msg{msg}, sdk.NewCoins(sdk.NewInt64Coin("ubyx", fee)), gas, CanonicalChainID, []uint64{account.GetAccountNumber()}, []uint64{seq}, key)
	require.NoError(t, err)
	bz, err := app.TxConfig().TxEncoder()(tx)
	require.NoError(t, err)
	return bz
}

func TestGasPolicyMeasurements(t *testing.T) {
	operations := []string{"bank_send", "merchant_v1", "merchant_v2", "merchant_update", "merchant_delete", "lojas_transfer", "sale_cashback", "payment_create", "payment_pay", "payment_with_certificate", "ante_insufficient_funds", "certificate_issue", "certificate_transfer", "certificate_revoke", "certificate_service", "governance_submit", "feegrant_grant", "payment_expired", "unauthorized", "certificate_invalid", "insufficient_funds", "invalid_address", "merchant_retry", "merchant_conflict", "payment_retry", "params_unauthorized", "out_of_gas"}
	var observations []gasPolicyObservation
	for _, op := range operations {
		for trial, size := range []int{1, 128, 4096} {
			app, key, addr, receiver := gasPolicyFixture(t, "0.02ubyx", op)
			payload := strings.Repeat("x", size)
			var msg sdk.Msg
			switch op {
			case "bank_send":
				msg = &bank.MsgSend{FromAddress: addr, ToAddress: receiver, Amount: sdk.NewCoins(sdk.NewInt64Coin("ubyx", int64(size)))}
			case "merchant_v1":
				msg = &lojas.MsgCreateMerchant{Creator: addr, Nome: payload, Endereco: payload}
			case "merchant_v2", "out_of_gas":
				msg = &lojas.MsgCreateMerchantV2{Creator: addr, Nome: payload, Endereco: payload, RequestId: strings.Repeat("r", min(size, 128))}
			case "merchant_update":
				msg = &lojas.MsgUpdateMerchant{Creator: addr, Id: 1, Nome: payload, Endereco: payload}
			case "merchant_delete":
				msg = &lojas.MsgDeleteMerchant{Creator: addr, Id: 1}
			case "lojas_transfer":
				msg = &lojas.MsgTransferirByx{Creator: addr, DeLojistaId: "1", ParaLojistaId: "2", Valor: "1000"}
			case "sale_cashback":
				msg = &lojas.MsgRegistrarVenda{Creator: addr, LojaId: "1", ValorEmCentavos: uint64(100 * size), Cliente: receiver}
			case "payment_create":
				msg = &payments.MsgCreatePaymentRequest{Creator: addr, LojaId: 1, AmountUbyx: 1000, Memo: payload, ExpiresInSeconds: 600}
			case "payment_pay":
				msg = &payments.MsgPayPaymentRequest{Creator: addr, RequestId: 1}
			case "payment_with_certificate":
				msg = &payments.MsgPayWithCertificate{Payer: addr, RequestId: "1", CertificateId: 1}
			case "ante_insufficient_funds":
				msg = &bank.MsgSend{FromAddress: addr, ToAddress: receiver, Amount: sdk.NewCoins(sdk.NewInt64Coin("ubyx", 1))}
			case "certificate_issue":
				msg = &cert.MsgIssueCertificate{Creator: addr, MerchantId: 1, SerialHash: "new", Notes: payload, ImageUri: "qa://synthetic", ImageSha256: "qa", ImageSeed: "qa"}
			case "certificate_transfer":
				msg = &cert.MsgTransferCertificate{Creator: addr, CertificateId: 1, NewOwner: receiver}
			case "certificate_revoke":
				msg = &cert.MsgRevokeCertificate{Creator: addr, CertificateId: 1, Reason: payload}
			case "certificate_service":
				msg = &cert.MsgAddServiceRecord{Creator: addr, CertificateId: 1, Kind: "QA", Details: payload}
			case "governance_submit":
				var err error
				msg, err = gov.NewMsgSubmitProposal(nil, sdk.NewCoins(sdk.NewInt64Coin("ubyx", 10_000_000)), addr, "qa", "Synthetic QA", "Synthetic policy", false)
				require.NoError(t, err)
			case "feegrant_grant":
				var err error
				msg, err = feegrant.NewMsgGrantAllowance(&feegrant.BasicAllowance{SpendLimit: sdk.NewCoins(sdk.NewInt64Coin("ubyx", 1000))}, sdk.MustAccAddressFromBech32(addr), sdk.MustAccAddressFromBech32(receiver))
				require.NoError(t, err)
			case "payment_expired":
				msg = &payments.MsgPayPaymentRequest{Creator: addr, RequestId: 2}
			case "unauthorized":
				msg = &payments.MsgCreatePaymentRequest{Creator: addr, LojaId: 2, AmountUbyx: 1000, Memo: payload}
			case "certificate_invalid":
				msg = &cert.MsgIssueCertificate{Creator: addr, MerchantId: 1, SerialHash: " "}
			case "insufficient_funds":
				msg = &bank.MsgSend{FromAddress: addr, ToAddress: receiver, Amount: sdk.NewCoins(sdk.NewInt64Coin("ubyx", 1_000_000_000))}
			case "invalid_address":
				msg = &bank.MsgSend{FromAddress: addr, ToAddress: "invalid", Amount: sdk.NewCoins(sdk.NewInt64Coin("ubyx", 1))}
			case "merchant_retry", "merchant_conflict":
				msg = &lojas.MsgCreateMerchantV2{Creator: addr, Nome: payload, RequestId: "same"}
			case "payment_retry":
				msg = &payments.MsgCreatePaymentRequest{Creator: addr, LojaId: 1, AmountUbyx: 1000, Memo: "seed", ExpiresInSeconds: 600}
			case "params_unauthorized":
				msg = &payments.MsgUpdateParams{Authority: addr, Params: payments.DefaultParams()}
			}
			var prefix [][]byte
			seq := uint64(0)
			if op == "merchant_retry" || op == "merchant_conflict" {
				prefix = append(prefix, gasPolicyTx(t, app, key, msg, 1000, 2_000_000, 0))
				seq = 1
				if op == "merchant_conflict" {
					msg = &lojas.MsgCreateMerchantV2{Creator: addr, Nome: "changed", RequestId: "same"}
				}
			}
			gas := uint64(2_000_000)
			if op == "out_of_gas" {
				gas = 1000
			}
			fee := int64(1000)
			if op == "ante_insufficient_funds" {
				fee = 100_000_001
			}
			bz := gasPolicyTx(t, app, key, msg, fee, gas, seq)
			observation := gasPolicyObservation{Operation: op, Payload: size, Trial: trial + 1, TxBytes: len(bz)}
			// A replay simulation requires the already-created state; do not compare a pre-creation estimate.
			if seq == 0 {
				gi, _, err := app.Simulate(bz)
				observation.SimulationGas = gi.GasUsed
				if err != nil {
					observation.SimulationError = err.Error()
				}
			}
			if seq == 0 && observation.SimulationError == "" && op != "out_of_gas" {
				gas = (observation.SimulationGas*11 + 9) / 10
				bz = gasPolicyTx(t, app, key, msg, fee, gas, seq)
				observation.TxBytes = len(bz)
			}
			block, err := app.FinalizeBlock(&abci.RequestFinalizeBlock{Height: 2, Time: time.Unix(1_700_000_001, 0).UTC(), Txs: append(prefix, bz)})
			require.NoError(t, err)
			result := block.TxResults[len(prefix)]
			observation.GasWanted = result.GasWanted
			observation.GasUsed = result.GasUsed
			observation.Code = result.Code
			observation.Events = len(result.Events)
			observation.Log = result.Log
			finalizeCtx := app.NewContextLegacy(false, cmt.Header{Height: 2})
			observation.AnteFeeCollected = app.BankKeeper.GetBalance(finalizeCtx, auth.NewModuleAddress(auth.FeeCollectorName), "ubyx").Amount.Int64() - int64(len(prefix))*1000
			switch op {
			case "payment_expired", "unauthorized", "certificate_invalid", "insufficient_funds", "ante_insufficient_funds", "invalid_address", "merchant_conflict", "params_unauthorized", "out_of_gas":
				require.NotZero(t, result.Code)
			default:
				require.Zero(t, result.Code)
				if seq == 0 {
					require.Empty(t, observation.SimulationError)
					require.GreaterOrEqual(t, observation.SimulationGas, uint64(observation.GasUsed))
				}
			}
			if op == "merchant_retry" || op == "payment_retry" {
				require.Zero(t, result.Code)
			}
			if op == "merchant_conflict" {
				require.Equal(t, lojas.ErrIdempotencyConflict.ABCICode(), result.Code)
			}
			observations = append(observations, observation)
			require.NoError(t, app.Close())
			runtime.GC()
		}
	}
	if path := os.Getenv("BYX_GAS_REPORT"); path != "" {
		bz, err := json.MarshalIndent(observations, "", "  ")
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path, append(bz, '\n'), 0600))
	}
	t.Logf("measured %d signed synthetic transactions; no external node", len(observations))
}

func TestGasPolicyAdmission(t *testing.T) {
	for _, tc := range []struct {
		name, price string
		fee         int64
		pass        bool
	}{{"zero", "0ubyx", 0, true}, {"below", "0.02ubyx", 3999, false}, {"exact", "0.02ubyx", 4000, true}, {"above", "0.02ubyx", 4001, true}} {
		t.Run(tc.name, func(t *testing.T) {
			app, key, addr, receiver := gasPolicyFixture(t, tc.price)
			defer app.Close()
			msg := &bank.MsgSend{FromAddress: addr, ToAddress: receiver, Amount: sdk.NewCoins(sdk.NewInt64Coin("ubyx", 1))}
			bz := gasPolicyTx(t, app, key, msg, tc.fee, 200000, 0)
			response, err := app.CheckTx(&abci.RequestCheckTx{Tx: bz})
			require.NoError(t, err)
			if tc.pass {
				require.Zero(t, response.Code)
			} else {
				require.NotZero(t, response.Code)
				require.Contains(t, response.Log, "insufficient fees")
			}
			// Even a locally rejected fee is not a consensus minimum: FinalizeBlock accepts it.
			block, err := app.FinalizeBlock(&abci.RequestFinalizeBlock{Height: 2, Time: time.Unix(1_700_000_001, 0).UTC(), Txs: [][]byte{bz}})
			require.NoError(t, err)
			require.Zero(t, block.TxResults[0].Code)
		})
	}
}

func TestGasPolicyTinyFees(t *testing.T) {
	for _, fee := range []int64{1, 2, 3, 4, 9, 10, 11, 100, 1000} {
		addr := sdk.AccAddress(bytesOf(0x55))
		app, ctx := initTestApp(t, []auth.GenesisAccount{auth.NewBaseAccountWithAddress(addr)}, []bank.Balance{{Address: addr.String(), Coins: sdk.NewCoins(sdk.NewInt64Coin("ubyx", fee))}})
		require.NoError(t, app.BankKeeper.SendCoinsFromAccountToModule(ctx, addr, auth.FeeCollectorName, sdk.NewCoins(sdk.NewInt64Coin("ubyx", fee))))
		before := app.BankKeeper.GetSupply(ctx, "ubyx").Amount
		require.NoError(t, app.FeesplitKeeper.BeginBlocker(ctx))
		treasury := app.BankKeeper.GetBalance(ctx, auth.NewModuleAddress("treasury"), "ubyx").Amount.Int64()
		burn := before.Sub(app.BankKeeper.GetSupply(ctx, "ubyx").Amount).Int64()
		distribution := app.BankKeeper.GetBalance(ctx, auth.NewModuleAddress(auth.FeeCollectorName), "ubyx").Amount.Int64()
		require.Equal(t, fee*30/100, treasury)
		require.Equal(t, fee/10, burn)
		require.Equal(t, fee-treasury-burn, distribution)
		require.NoError(t, app.Close())
	}
}

// A test-only client policy model: it never configures a node or signs a transaction.
func gasPolicyBoundedFee(estimate uint64, price, denom string) (*big.Int, error) {
	if estimate == 0 || estimate > 2_000_000 || denom != "ubyx" {
		return nil, fmt.Errorf("invalid estimate/denom")
	}
	if !regexp.MustCompile(`^[0-9]+(\.[0-9]{1,18})?$`).MatchString(price) {
		return nil, fmt.Errorf("invalid decimal price")
	}
	p, ok := new(big.Rat).SetString(price)
	if !ok || p.Sign() < 0 {
		return nil, fmt.Errorf("invalid price")
	}
	adjusted := new(big.Int).SetUint64(estimate)
	adjusted.Mul(adjusted, big.NewInt(11))
	adjusted.Add(adjusted, big.NewInt(9))
	adjusted.Quo(adjusted, big.NewInt(10))
	if adjusted.Cmp(big.NewInt(2_000_000)) > 0 {
		return nil, fmt.Errorf("gas cap")
	}
	numerator := new(big.Int).Mul(adjusted, p.Num())
	fee := new(big.Int)
	remainder := new(big.Int)
	fee.QuoRem(numerator, p.Denom(), remainder)
	if remainder.Sign() > 0 {
		fee.Add(fee, big.NewInt(1))
	}
	if fee.Cmp(big.NewInt(50_000)) > 0 {
		return nil, fmt.Errorf("fee cap requires separate review")
	}
	return fee, nil
}

func TestGasPolicyClientBounds(t *testing.T) {
	for _, tc := range []struct {
		name               string
		gas                uint64
		price, denom, want string
		pass               bool
	}{
		{"normal", 100000, "0.02", "ubyx", "2200", true},
		{"fractional ceil", 1, "0.01", "ubyx", "1", true},
		{"zero price QA", 100000, "0", "ubyx", "0", true},
		{"zero estimate", 0, "0.02", "ubyx", "", false},
		{"huge estimate", ^uint64(0), "0.02", "ubyx", "", false},
		{"negative price", 100000, "-0.02", "ubyx", "", false},
		{"rational syntax rejected", 100000, "1/2", "ubyx", "", false},
		{"excess precision", 100000, "0.0000000000000000001", "ubyx", "", false},
		{"malformed price", 100000, "invalid", "ubyx", "", false},
		{"denom mismatch", 100000, "0.02", "BYX", "", false},
		{"fee cap", 1000000, "0.05", "ubyx", "", false},
		{"adjusted gas cap", 2000000, "0.02", "ubyx", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fee, err := gasPolicyBoundedFee(tc.gas, tc.price, tc.denom)
			if tc.pass {
				require.NoError(t, err)
				require.Equal(t, tc.want, fee.String())
			} else {
				require.Error(t, err)
				require.Nil(t, fee)
			}
		})
	}
}
