# Changelog

There are no releases or version tags yet. Entries below summarize the development history of the source this edition was prepared from. Dates are commit dates.

## Unreleased

### 2026-12-15 to 2026-12-16
- Added the `x/proof` module: issuers, attestations, batches and status lists.
- Enforced the supply limit, cashback eligibility and real balance checks.
- Updated CometBFT, the Cosmos SDK and libraries to fix known vulnerabilities; removed the deprecated OpenPGP library.
- Applied independent review findings and rehearsed the upgrade.

### 2026-12-07
- Added the `x/exchange` on-chain order book module and its upgrade.

### 2026-12-05
- Added client-side gas price settings for development (not a consensus parameter) and prepared a private development network profile.
