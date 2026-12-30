# PlanCoin 2.0 (`PLAN`) — Core Layer-1 Blockchain (`plan-core`)

[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](./LICENSE)
[![Release](https://img.shields.io/badge/Release-v2.0.3-a3e635.svg)](https://github.com/plan-network/plan-core/releases/tag/v2.0.3)
[![Cosmos SDK](https://img.shields.io/badge/Cosmos_SDK-v0.50.15-38bdf8.svg)](https://github.com/cosmos/cosmos-sdk)
[![CometBFT](https://img.shields.io/badge/CometBFT-v0.38.27-38bdf8.svg)](https://github.com/cometbft/cometbft)
[![IBC-Go](https://img.shields.io/badge/IBC--Go-v8.8.0-34d399.svg)](https://github.com/cosmos/ibc-go)

Official Layer-1 Proof-of-Stake blockchain of the **PlanCoin 2.0 (`PLAN Network`)** ecosystem, built on security-hardened **Cosmos SDK `v0.50.15`**, **CometBFT `v0.38.27`**, and **IBC-Go `v8.8.0`**.

- **Official Website & Live Public Testnet:** https://plancoin.net
- **Web Wallet & Block Explorer (`v2.0.12`):** https://wallet.plancoin.net
- **Architecture Overview:** [docs/ARCHITECTURE.md](./docs/ARCHITECTURE.md)
- **Tokenomics & Continuity (`PLA/XPL → PLAN`):** [docs/TOKENOMICS.md](./docs/TOKENOMICS.md)
- **Testnet Verification Report (`v2.0.3`):** [docs/TESTNET_VERIFICATION_REPORT_v2.0.3.md](./docs/TESTNET_VERIFICATION_REPORT_v2.0.3.md) · [On-Chain PoE](./docs/PROOF_OF_EXISTENCE.txt)
- **Security Policy:** [SECURITY.md](./SECURITY.md)
- **Web Wallet Repository:** https://github.com/plan-network/plan-wallet
- **Official Telegram:** https://t.me/PlanCoin_2
- **Official YouTube (`4K` Updates):** https://www.youtube.com/@PlanCoin2

---

## Official 1:1 Continuity & Migration Declaration (`PLA / XPL → PLAN`)

**`PlanCoin 2.0` (ticker: `PLAN`, base unit: `uplan`, `1 PLAN = 1,000,000 uplan`)** is the official technological continuation and mainnet upgrade of the **Plancoin** network (historically referenced as `PLA` / `XPL` / `PLAN` during `2020–2024`).

- **1:1 Holder Claim Vault (`4,000,000 PLAN`, Managed & Actively Staked):** Verified historical balances from the **February–April 2022** snapshot are honored **`1:1`** via the on-chain **Claim Vault (`x/claim`)** over a 3-year quarterly schedule (`12` quarters) with optional `1:1` operator acceleration. Vault reserves are actively staked on network validators to secure consensus (`stake-vault` / `harvest-rewards`), while confirmed 2022 allocations are protected on-chain by reserve invariants.
- **Ticker Unification to `PLAN`:** The market ticker is unified under **`PLAN`** (`plan1...` Bech32 prefix) to eliminate ticker collisions with unrelated third-party networks using `XPL`.
- **Governance-Steered Uncapped Supply (Zero Auto-Burn):** Similar to Ethereum and Cosmos Hub (`ATOM`), emission has no hard artificial cap and **zero automatic burn**. Issuance rate is steerable upward or downward all the way to **`0%`** via on-chain **`x/gov`** governance. Unclaimed allocations return to the **Strategic Reserve Multisig (`3-of-5`)**.

---

## Core Network Parameters (`v2.0.3`)

| Parameter | Value |
| :--- | :--- |
| **Binary / Home** | `pland` (`pland.exe` on Windows 10/11) / `~/.pland` |
| **Address Prefix** | `plan1...` / `planvaloper1...` / `planvalcons1...` |
| **Native Coin** | **`PLAN`** (`base: uplan`, `exponent: 6`) |
| **Block Time** | **`5.0s`** (`6,311,520` blocks/year) |
| **Initial Genesis Supply** | **`8,000,000 PLAN`** (`4,000,000 PLAN` Claim Vault + `4,000,000 PLAN` Strategic Reserve & Liquidity) |
| **Tier-1 Delegation (`x/staking`)** | Native Cosmos `x/staking` (`>= 1 PLAN`, `12%–18% APR`, `21`d unbonding, `100%` Keplr / Osmosis / Ping.pub compatible). Manual re-delegation guarded by `Tier1ReinvestGuardDecorator` (`12h` cooldown, `x/authz` auto-compound blocked). |
| **Tier-2 Validator Pool (`x/lockvault`)** | Institutional staking vault (`>= 250,000 PLAN`, `6/12` month lock, active certified validator `24/7`, `authtypes.Minter`, anytime reward claim, optional per-block `auto_reinvest` in `EndBlocker`, governance-steerable down to `0%`). |
| **Cross-Chain DEX** | Native `IBC` (`ics20-1`) to **Osmosis** |

---

## Reproducible Build from Source

Requires **Go `1.23+`**. All release binaries are built statically with `CGO_ENABLED=0` and `-trimpath` (zero host paths embedded):

```bash
# macOS / Linux native build
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X github.com/cosmos/cosmos-sdk/version.Version=v2.0.3" -o bin/pland ./cmd/pland

# Cross-compile Linux amd64 (VPS validators)
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X github.com/cosmos/cosmos-sdk/version.Version=v2.0.3" -o bin/linux_amd64/pland ./cmd/pland

# Cross-compile Windows 10/11 amd64
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X github.com/cosmos/cosmos-sdk/version.Version=v2.0.3" -o bin/windows_amd64/pland.exe ./cmd/pland
```

Verify test suite:

```bash
go test ./...
```

---

## License

Licensed under the [Apache License 2.0](./LICENSE).
