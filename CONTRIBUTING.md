# Contributing

BYX is in pre-launch development. Interfaces and state formats can still change.

Contributions are accepted under the [Apache License 2.0](LICENSE), as described in its section 5: what you submit for inclusion is licensed under the same terms. Only submit work you have the right to license, and keep existing attributions.

## Setup

Follow [Getting started](README.md#getting-started) and the [development guide](docs/development.md).

## Proposing a change

1. Open an issue that describes the problem. For consensus, economics, wallet or protocol behaviour, agree on the design there before writing code.
2. Keep each pull request to one subject.
3. Do not rename Go module paths, packages, binaries, message type URLs or the chain ID for style.

## Go standards

- Format with `gofmt`. Run `make vet` and `make test-unit` before you submit.
- Code that runs in a block must be deterministic: no wall-clock time, randomness, map iteration order, floating point or network calls.
- A change to state layout or message handling needs a note on upgrade compatibility.
- Never put personal data, secrets or real keys in code, tests or fixtures.
- Some existing comments are in Portuguese. New comments and identifiers may be in English or Portuguese; keep the surrounding file consistent.

## Tests

Add or update a test for every behaviour you change. See [Testing](docs/testing.md).

## Documentation

Update the README and `docs/` when behaviour changes. `README.md` and `README.pt-BR.md` say the same thing; change both. Product decisions and project status live at <https://buynnex.org/docs/>: link to them instead of copying.

## Commits and pull requests

- Branch from `main`.
- Write commit messages in the form `type(scope): summary`, for example `fix(proof): reject retired key`.
- Fill in the pull request template with the commands you ran.
- CI must pass on Linux and macOS.

## Review

A maintainer reviews every change. Include the commands you ran and their results. There is no guaranteed response time.
