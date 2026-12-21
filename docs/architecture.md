# Architecture

`byxd` is a Cosmos SDK application on CometBFT consensus. The exact versions are in [`go.mod`](../go.mod).

## From transaction to state

1. A client signs a transaction and sends it over RPC, REST or gRPC.
2. CometBFT orders transactions into blocks.
3. The application checks each transaction and the addressed module executes it.
4. The result is written to chain state and can be queried.

## Network identity

| Item | Value in the source |
| --- | --- |
| Default chain ID | `byx` |
| Base unit / display unit | `ubyx` / `BYX`, 1 BYX = 1,000,000 ubyx |
| Address prefix | `byx` |
| Coin type | 118 |

These are development settings. They do not mean that a network with this ID is publicly running.

## Modules

The list is in the [README](../README.md#what-is-in-this-repository). Messages and queries are defined in [`proto/byx`](../proto/byx).

## Receipts and BYX Proof

What the chain does today (`x/proof`):

- registers who signs credentials, with keys that have validity intervals and can be reported as compromised;
- lets accredited accounts attest a trust level for an issuer;
- anchors the Merkle root of a batch of credentials;
- records the hash and version of an off-chain status list.

The module is designed to hold no personal data, product, price, order number, free text or URL.

What is a proposal or lives outside this repository:

- creating and signing the receipt file;
- the verifier that checks a file against chain state;
- distinguishing shop declaration, external payment confirmation and refund. These are facts from different sources; the chain does not confirm them.

A batch time is the time of the block that accepted the batch. It is not the time of the sale or of the receipt. A signature shows the origin of a statement, not that the statement is true.

## Anchoring a batch of receipts

The dashed participants are not part of this repository.

```mermaid
sequenceDiagram
  participant I as Issuer software (outside)
  participant N as byxd node
  participant S as x/proof state
  participant V as Verifier (proposal, outside)
  I->>N: SubmitBatch(issuer, key, Merkle root, schema hash)
  N->>S: check operator and key, record batch with block height and time
  I-->>V: buyer presents the receipt file and its Merkle path
  V->>N: query Issuer, BatchByRoot, StatusList
  N->>V: current state
```

## Who confirms what

Dashed boxes are proposals outside this repository.

```mermaid
flowchart TB
  shop["Shop declares a sale"] --> file["Signed receipt (proposal)"]
  psp["Bank or card operator confirms payment or refund"] --> file
  file --> root["Merkle root"]
  root --> chain["x/proof: batch anchored"]
  chain --> note["Shows origin and time of anchoring, not that a statement is true"]
  classDef outside stroke-dasharray: 5 5
  class shop,psp,file,root outside
```

## Not connected

IBC libraries are present but no IBC keeper is initialized. There is no EVM.

Product vision: [whitepaper](https://buynnex.org/whitepaper/) and [how this repository relates to it](whitepaper.md).
