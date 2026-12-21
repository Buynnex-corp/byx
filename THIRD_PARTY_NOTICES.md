# Third-party notices

The BYX code is under [Apache-2.0](LICENSE). The material below comes from, or was generated from the templates of, third-party projects, which keep their own terms. This is not a legal review.

| Material | Origin | License of the origin |
| --- | --- | --- |
| Portions of `app/app.go`, `app/export.go`, `app/ibc.go`, `app/upgrades.go`, `cmd/byxd` (marked in each file) | Application templates of [Cosmos EVM `evmd`](https://github.com/cosmos/evm) (Cosmos Labs) | Apache-2.0, see [NOTICE](NOTICE) |
| Portions of `app/app.go`, `app/ibc.go`, `app/upgrades.go` | Application template of [IBC-Go](https://github.com/cosmos/ibc-go) | MIT, see [text](third_party/licenses/ibc-go-MIT.txt) |
| Portions of `app/genesis_account.go` | Simulation application of [IBC-Go](https://github.com/cosmos/ibc-go), derived from that of the [Cosmos SDK](https://github.com/cosmos/cosmos-sdk) | MIT ([text](third_party/licenses/ibc-go-MIT.txt)) and Apache-2.0 |
| Scaffolding in `x/*/module`, tests and configuration; `docs/template` | Generated with [Ignite CLI](https://github.com/ignite/cli) | Apache-2.0 |
| `*.pb.go`, `*.pb.gw.go`, `docs/static/openapi.json` | Generated from BYX definitions and from Cosmos and Google definitions | Apache-2.0 and BSD for the imported definitions |

`third_party/openpgp/armor` is a small BYX wrapper over `github.com/ProtonMail/go-crypto`.

## Dependencies

Go dependencies are listed in `go.mod` and are not copied into this repository. Of the 212 modules linked into `byxd` at the time of writing, most are Apache-2.0, MIT, BSD or ISC; ten are MPL-2.0; `github.com/ethereum/go-ethereum` (used through IBC) is LGPL-3.0 as a library; eleven ship a `NOTICE` file.

Publishing source does not by itself satisfy the terms that apply to distributing binaries. No binaries are distributed from this repository. Before distributing one, include the license and notice texts of its dependencies.
