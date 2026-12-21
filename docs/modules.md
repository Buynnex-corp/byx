# Modules

BYX modules and their messages and queries, listed from [`proto/byx`](../proto/byx). Standard Cosmos SDK modules (accounts, bank, staking, distribution, governance and others) are also part of `byxd`.

Field-level definitions are in the `.proto` files. The [OpenAPI file](static/openapi.json) is incomplete: it covers only part of `x/payments`.

## x/proof

Issuers, keys, attestations, batch anchoring and status lists.

- **Messages:** `UpdateParams`, `RegisterIssuer`, `AddIssuerKey`, `RetireIssuerKey`, `ReportIssuerKey`, `ReconfirmBatch`, `SetOperator`, `ProposeController`, `AcceptController`, `RecoverIssuer`, `AttestIssuer`, `RevokeAttestation`, `SubmitBatch`, `PublishStatusList`
- **Queries:** `Params`, `Issuer`, `Batch`, `BatchByRoot`, `Batches`, `StatusList`
- **Source:** [`x/proof`](../x/proof)

## x/payments

Payment requests in the native coin.

- **Messages:** `UpdateParams`, `CreatePaymentRequest`, `PayPaymentRequest`, `PayWithCertificate`, `CancelPaymentRequest`
- **Queries:** `Params`, `PaymentRequest`, `PaymentRequestsByLoja`, `PaymentsQRCode`
- **Source:** [`x/payments`](../x/payments)

## x/certificados

Product certificates and service records.

- **Messages:** `UpdateParams`, `IssueCertificate`, `TransferCertificate`, `AddServiceRecord`, `RevokeCertificate`
- **Queries:** `Certificate`, `CertificatesByOwner`, `CertificatesByMerchant`, `CertificatesBySerial`, `Params`
- **Source:** [`x/certificados`](../x/certificados)

## x/lojas

Merchants, sales records, limits, development-time cashback and faucet.

- **Messages:** `UpdateParams`, `CreateLojista`, `TransferirByx`, `CreateMerchant`, `CreateMerchantV2`, `UpdateMerchant`, `DeleteMerchant`, `SetMerchantKyc`, `RegistrarVenda`, `Faucet`
- **Queries:** `Params`, `Merchant`, `MerchantAll`, `SalesByLoja`, `SalesSummary`
- **Source:** [`x/lojas`](../x/lojas)

`CreateLojista` is deprecated and always rejected.

## x/exchange

On-chain limit order book.

- **Messages:** `UpdateParams`, `CreateMarket`, `SetMarketEnabled`, `PlaceLimitOrder`, `CancelOrder`
- **Queries:** `Params`, `Markets`, `Order`, `OrdersByOwner`, `Book`
- **Source:** [`x/exchange`](../x/exchange)

## x/feesplit

Splits transaction fees; no messages of its own.

- **Messages:** none
- **Queries:** none
- **Source:** [`x/feesplit`](../x/feesplit)
