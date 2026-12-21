# Testing

```bash
make test-unit
```

```bash
make vet
```

The unit tests cover the application wiring, the command line and the module keepers and types. They run in process. Simulation tests in `app/` are skipped unless their flags are passed.

One command-line test runs `go list`, so the Go toolchain must be on your `PATH`.

A passing run shows that the tested behaviour works in process on your machine. It is not an audit, a load test or evidence about a multi-validator network.

## Not included

This edition has no end-to-end or multi-node test scripts. CI runs the same build, `go vet` and unit tests on Linux and macOS.
