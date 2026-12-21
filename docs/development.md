# Development guide

Start with [Getting started](../README.md#getting-started).

## Make targets

| Target | What it does |
| --- | --- |
| `make build` | Builds `build/byxd` |
| `make install` | Installs `byxd` into your Go bin directory |
| `make test-unit` | Runs all unit tests with a temporary `HOME` |
| `make vet` | Runs `go vet` |
| `make proto-gen` | Regenerates `*.pb.go` from `proto/` |

`make proto-gen` downloads Protocol Buffers dependencies from the Buf registry. It was not re-run while this edition was prepared; review the generated diff before committing it.

## Exploring the command line

These only print help and need no running node:

```bash
./build/byxd query proof --help
```

```bash
./build/byxd tx payments --help
```

## Changing a module

1. Edit the `.proto` files in `proto/byx/<module>`.
2. Regenerate the Go code.
3. Implement the change in `x/<module>/keeper`, with validation in `x/<module>/types`.
4. Add tests, and consider genesis export/import and the upgrade path.

## Local keys and data

`byxd` keeps configuration, keys and data in `~/.byx` unless you pass `--home`. Use a throwaway directory for experiments, and never reuse a key that controls anything of value.
