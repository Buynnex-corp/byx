<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/byx-logo-dark.svg">
    <img src="docs/assets/byx-logo-light.svg" alt="BYX" width="220">
  </picture>
</p>

# BYX blockchain

**English** · [Português (Brasil)](README.pt-BR.md)

[![ci](https://github.com/buynnex-corp/byx/actions/workflows/ci.yml/badge.svg)](https://github.com/buynnex-corp/byx/actions/workflows/ci.yml) [![License](https://img.shields.io/badge/license-Apache--2.0-blue)](LICENSE)

`byxd` is the node of BYX, a blockchain with its own native coin, being built for commerce. It uses the Cosmos SDK and CometBFT.

**Stage: pre-launch, in development.** There is no public network, no coin available to anyone, and no confirmed date, price or exchange listing. This source code is for reading, building and testing.

[Documentation](https://buynnex.org/docs/) · [Whitepaper](https://buynnex.org/whitepaper/) · [Project status](https://buynnex.org/docs/estado/) · [Getting started](#getting-started)

The project documentation and whitepaper are written in Portuguese.

## The problem

A purchase lasts longer than its payment. A buyer may need to prove a delivery, get a second copy of a receipt, or find out whether a return was already refunded. Today those answers are spread across chats, bank statements and shop systems.

- **The coin.** BYX is the planned native coin of the network. Using it is meant to be optional.
- **The network.** A dedicated chain, meant to let a buyer who kept a receipt check its origin, integrity and status even if the shop is unavailable.
- **Proof.** BYX Proof is the first application, still under test. It is meant to organize receipts and record who declared or confirmed each event. Buyers should be able to receive and consult their receipt for free, also when they pay with Pix or a card.

### A fictional example: Ateliê Aurora

A shop sells three items and later takes one back. Three kinds of statement must stay distinct:

| Statement | Who can make it | What it does not prove |
| --- | --- | --- |
| Shop declaration: "I sold these three items" | The shop | That anyone paid |
| Payment confirmation: "I received this amount" | The bank or card operator | That the goods were delivered |
| Refund: "this amount was returned" | The operator, after the shop registers the return | It does not erase the original sale |

This describes the intended product behaviour. The chain in this repository does not process bank or card payments, and it has no refund event: see [Architecture](docs/architecture.md). A public [demonstration with fictional data](https://buynnex.org/#demonstracao) is on the project site.

## What is in this repository

**Implemented in code, covered by unit tests** (not evidence of a running public service):

| Module | What it does |
| --- | --- |
| [`x/proof`](x/proof) | Issuer registry and keys, attestations of issuers, anchoring of credential batches by Merkle root, references to status lists |
| [`x/payments`](x/payments) | Payment requests in the native coin: create, pay, cancel, with duplicate protection |
| [`x/certificados`](x/certificados) | Product certificates: issue, transfer, service records, revoke |
| [`x/lojas`](x/lojas) | Merchant registry, sales records, limits, and development-time cashback and faucet (both disabled by default) |
| [`x/exchange`](x/exchange) | On-chain limit order book with price-time priority |
| [`x/feesplit`](x/feesplit) | Splits transaction fees between destinations |

**Not in this repository:** the credential issuer and verifier for BYX Proof (prototype), wallets and apps, the project website, payment integrations, and any commercial service by Buynnex.

**Planned, not implemented:** a public network; BYX Passport (optional record of inspections and repairs); BYX Connect (integration with existing shop systems).

## How the pieces fit

Solid lines are in this repository. Dashed lines are architectural proposals or software that lives elsewhere.

```mermaid
flowchart TB
  app["Shop or buyer application"]:::outside -. signed transaction .-> rpc["RPC / REST / gRPC"]
  rpc --> consensus["CometBFT consensus"]
  consensus --> modules["byxd modules"]
  modules --> state[("Chain state")]
  issuer["Proof issuer signs a receipt"]:::outside -. Merkle root of a batch .-> rpc
  issuer -. receipt file .-> buyer["Buyer keeps the file"]:::outside
  buyer -. verifier checks file against state .-> rpc
  classDef outside stroke-dasharray: 5 5
```

## Getting started

### Requirements

- Git.
- Go 1.21 or newer. [`go.mod`](go.mod) pins the toolchain `go1.26.12`, which Go downloads automatically unless `GOTOOLCHAIN=local` is set.
- Network access the first time, to download Go modules.

Verified on macOS 26.5 (Intel, `amd64`) and Linux (Debian, `amd64`), and in CI on Ubuntu 24.04 (`amd64`) and macOS 15 (Apple Silicon). Linux on `arm64` cross-compiles, but its tests have not been run.

### Build

```bash
git clone https://github.com/buynnex-corp/byx.git
```

Then, from the root of your clone:

```bash
make build
```

```bash
./build/byxd --help
```

The second command prints `byx node` followed by the list of subcommands.

### Test

```bash
make test-unit
```

Every package that has tests should report `ok`; the others report `no test files`. The tests run in process and do not need a running network. The target uses a temporary `HOME`, because the tests write node configuration under `~/.byx`.

```bash
make vet
```

This prints no findings on a correct checkout.

### Common problems

| Message | Cause and fix |
| --- | --- |
| `unknown block type: tool` | The Go in use is older than the project needs. Unset `GOTOOLCHAIN=local`, or install Go 1.26.12. |
| `missing go.sum entry`, or module download errors | Run `go mod download` with network access, without editing `go.mod`. |
| `directory prefix . does not contain main module` | Run commands from the repository root. |

There are no instructions for joining a network, because no public network exists. A step-by-step guide for running a local single-node chain is not written yet.

## Executables

| Command | Description |
| --- | --- |
| `byxd` | The only executable in this repository: node, command-line client, key and genesis tools. See `byxd --help`. |

## Development process

- `main` is the line of development. It is not a release and can change at any time.
- There are no releases or version tags yet. Do not treat a build of `main` as suitable for real value.
- Changes arrive through pull requests, with tests. CI builds and tests them on Linux and macOS.
- Changes to consensus, economics or protocol behaviour are discussed in an issue first.

## Directory map

| Path | Content |
| --- | --- |
| [`cmd/byxd`](cmd/byxd) | Node executable and command line |
| [`app`](app) | Application wiring, genesis checks, upgrade handler |
| [`x`](x) | BYX modules |
| [`proto`](proto) | Protocol Buffers definitions |
| [`docs`](docs) | Developer documentation and a partial OpenAPI file |
| [`scripts`](scripts) | Code generation |
| [`testutil`](testutil) | Test helpers |
| [`third_party`](third_party) | Small replacement for one deprecated dependency |

## Limitations

- No independent security audit has been published.
- No economic parameters are approved. Gas prices, supply limit, fees, the fee split (including burn), cashback and similar numbers in the source are development settings. They are not an offer, a price or a distribution plan, and can change.
- IBC modules are dependencies but are not connected. There is no EVM.
- Many message fields are written to the chain as given, for example merchant name, address, `kyc_ref` and `document_hash` (`x/lojas`), product description, condition, service details, links and revocation reason (`x/certificados`), and memo and `client_ref` (`x/payments`). The list is not exhaustive. Even a rejected transaction can remain in a block. Data written to a chain is hard or impossible to remove: do not submit personal data.
- Checking a revocation after the queried node has discarded the original block is still being validated.
- Interfaces, state formats and module paths may change without notice before a launch.

## Contributing, support and security

- [Contributing](CONTRIBUTING.md) · [Documentation index](docs/README.md) · [Modules](docs/modules.md) · [Development guide](docs/development.md) · [Testing](docs/testing.md) · [Changelog](CHANGELOG.md)
- Questions and bug reports: GitHub issues. There is no guaranteed response time.
- Security problems: do **not** open a public issue with details. See [SECURITY.md](SECURITY.md).
- For website security or privacy, contact [security@buynnex.com](mailto:security@buynnex.com).

## License

[Apache License 2.0](LICENSE). See [NOTICE](NOTICE). Third-party components keep their own licenses: see [Third-party notices](THIRD_PARTY_NOTICES.md). The BYX name and the logo files in [`docs/assets`](docs/assets) are not covered by it.

## Canonical sources

- Documentation: <https://buynnex.org/docs/>
- Whitepaper: <https://buynnex.org/whitepaper/>
- Decisions: <https://buynnex.org/docs/decisoes/>
- Status: <https://buynnex.org/docs/estado/>
