# PlanCoin 2.0 (`pland v2.0.3`) — Public Testnet Verification & Audit Report

> **Document ID:** `PLAN-AUDIT-2026-12-30-V203`  
> **Network:** `plancoin-2-test-1` (Live Testnet: https://xpl.sib-line.net)  
> **Software Stack:** `Cosmos SDK v0.50.15` · `CometBFT v0.38.27` · `IBC-Go v8.8.0` · `Go 1.24+` (`CGO_ENABLED=0 -trimpath`)  
> **Maintainer:** `Gagarin-pro` / `PLAN Network Core Team` (`https://github.com/plan-network`)  
> **Status:** **`100% PASS`** (All Consensus, Crash Recovery, `3-of-5` Multisig, Module E2E & Gateway Security Checks Verified On-Chain)

---

## 1. Executive Summary (EN / RU)

**EN:** Prior to Mainnet (`plancoin-1`) launch and external registry submissions (`cosmos/chain-registry`, `Osmosis`, `Keplr`, `CoinGecko`), the `pland v2.0.3` binary and `plan-wallet v2.0.12` gateway underwent full multi-validator consensus testing, live process-kill crash testing, live `3-of-5` on-chain multisig enforcement, Go module integration testing, and reproducible binary verification. Every on-chain transaction hash below is publicly verifiable on the live Explorer at `https://xpl.sib-line.net/?tx=<HASH>`.

**RU:** Перед запуском основной сети `Mainnet (plancoin-1)` и подачей заявок в мировые реестры (`cosmos/chain-registry`, `Osmosis`, `Keplr`, `CoinGecko`) ядро `pland v2.0.3` и шлюз `plan-wallet v2.0.12` прошли полный боевой экзамен: одновременную работу `5` живых валидаторов, жёсткий краш-тест `kill -9`, боевую проверку ончейн-мультиподписи `3 из 5`, сквозные Go E2E-тесты кастомных модулей и аудит воспроизводимости сборок. Каждый указанный ниже хеш транзакции открыто проверяется в живом Эксплорере по ссылке `https://xpl.sib-line.net/?tx=<HASH>`.

---

## 2. Reproducible Release Artifacts (`v2.0.3` SHA-256 Checksums)

All three release binaries were compiled with `CGO_ENABLED=0 -trimpath -ldflags="-s -w"` and verified to contain **zero local workstation paths**:

| Target Platform | Artifact Filename | SHA-256 Checksum |
| :--- | :--- | :--- |
| **Linux `amd64` (VPS)** | `pland-v2.0.3-linux-amd64` | `6dd4d776b2a8afd04339fea4aac679b157cc30f42b436b40cdc9e72abcd0910c` |
| **Windows `amd64` (Win10/11)** | `pland-v2.0.3-windows-amd64.exe` | `2703142edccbbcd112d7d14e3655af1c8e7e08d4c60a2272f325f7e58b5ecfd7` |
| **macOS `arm64` (Apple Silicon)** | `pland-v2.0.3-darwin-arm64` | `35b4eaf1ef89d6d004de1d67e4f9cbf95a465f4ba89debe7d851278c1eabcf50` |

---

## 3. Live Multi-Validator Consensus & State Sync Verification (`29–30 Dec 2026`)

- **State Sync (`snapshot-interval = 20`, `snapshot-keep-recent = 5`):** Newly bootstrapped validator nodes synchronized from genesis to live block height (`#50,764+`) in **`~15 seconds`** via CometBFT State Sync over HTTPS RPC (`https://xpl.sib-line.net:443/rpc`).
- **Active 5-Validator Quorum Verification:** Five distinct validator nodes (`plancoin2-core-1` cloud seed + `plan-validator-2` through `plan-validator-5`) joined consensus simultaneously:
  - Validator #2 registration (`code: 0`): [`49007D0C69D74E4A5C650C0A9A1312C83D363BB20859623489BC1044F17E2F97`](https://xpl.sib-line.net/?tx=49007D0C69D74E4A5C650C0A9A1312C83D363BB20859623489BC1044F17E2F97)
  - Validator #3 registration (`code: 0`): [`A5EFC230...`](https://xpl.sib-line.net/?tab=explorer) (confirmed in block `#52,126`)
  - Validator #4 registration (`code: 0`): [`FDD7AFF1...`](https://xpl.sib-line.net/?tab=explorer) (confirmed in block `#52,128`)
  - Validator #5 registration (`code: 0`): [`73FA75E3...`](https://xpl.sib-line.net/?tab=explorer) (confirmed in block `#52,130`)
- **External Geographic Windows 10 Peer (`30 Dec 2026`):** Independent external Windows 10 node (`srv-pc`) bootstrapped via the automated State Sync bundle and sustained stable P2P peering with the cloud seed (`plancoin2-core-1`).

---

## 4. Live Fault-Tolerance Crash Test (`kill -9`)

- **Procedure:** With `5` active validators signing blocks every `5.0s`, Validator #5 (`plan-validator-5`) was forcibly terminated (`kill -9`) at block **`#52,132`**.
- **Result (`PASS`):**
  - Consensus did **not** stall: blocks **`#52,132 → #52,135`** produced smoothly in **`16 seconds`** (`5.0s` cadence maintained with `0` missed rounds).
  - Upon restart, Validator #5 automatically caught up via P2P block sync to **`#52,137`** (`catching_up = false`) and resumed signing.

---

## 5. Live On-Chain `3-of-5` Treasury Multisig Verification

- **Multisig Vault Address:** `plan1c862r9289nt38ugmgkymrhzfgn6zlagv2fy8y3` (`threshold = 3`, `5` distinct secp256k1 signers).
- **Negative Security Test (`2 of 5` signatures):**
  - Broadcast of a `1 PLAN` transfer signed by only `2` keys was **hard-rejected by the blockchain** with **`code = 4` (`unauthorized / signature verification failed`)**.
- **Positive Quorum Test (`3 of 5` signatures):**
  - Broadcast of the same transfer signed by `3` keys succeeded with **`code = 0`**:
  - **Verifiable On-Chain TxHash:** [`20C485E9C629885ED3F4CD1ACFC3644B4E21E1C911F69922CCE6EF2AB554CFBC`](https://xpl.sib-line.net/?tx=20C485E9C629885ED3F4CD1ACFC3644B4E21E1C911F69922CCE6EF2AB554CFBC) (block `#52,140`).

---

## 6. Custom Module & AnteHandler E2E Verification (`go test ./...`)

| Test Case | Module / Scope | Result |
| :--- | :--- | :---: |
| `TestLockVaultMinterAndAnytimeClaim` | `x/lockvault` (`authtypes.Minter`, `>= 250k PLAN` threshold, `6/12m` lock, certified active validator guard, anytime reward claim) | **PASS** |
| `TestLockVaultMinterAutoHealExistingAccount` | In-place `ModuleAccount` permission migration preserving `AccountNumber` | **PASS** |
| `TestTwoTierReinvestPolicyEndToEnd` | `app/ante.go` (`Tier1ReinvestGuardDecorator`: `43,200s` / `12h` manual cooldown + on-chain block of `x/authz` auto-compound) & Tier-2 `EndBlocker` `auto_reinvest` | **PASS** |
| `x/claim` Unit & Invariant Suite | `4M PLAN` Claim Vault staking (`stake-vault` / `harvest-rewards`), confirmed 2022 allocation reserve protection, zero auto-burn | **PASS** |

---

## 7. Web Gateway & Explorer Security Audit (`plan-wallet v2.0.12`)

- **SSRF Protection:** `/rest//...` returns **`HTTP 403`**.
- **Path Traversal Protection:** `/rpc/..` returns **`HTTP 403`**.
- **JSON-RPC Allowlist:** Sensitive RPC methods (`/net_info`, `/genesis`) blocked (`HTTP 403`); read/broadcast methods allowed with `4.5s` caching against fork-DoS.
- **Supply Endpoints for CoinGecko:** Fail-closed (`HTTP 503` on upstream error) live endpoints `/api/supply/total` and `/api/supply/circulating`.
- **On-Chain Supply Reconciliation (`29 Dec 2026`):** `Total Supply = 8,008,745 PLAN` (`95.0%` bonded = `7,608,459 PLAN` + `400,286 PLAN` liquid across reserve/faucet/distribution/test accounts) — reconciled to `1 uplan`.

---

## 8. Cryptographic Proof-of-Existence

The SHA-256 hash of this report (`docs/TESTNET_VERIFICATION_REPORT_v2.0.3.md`) is anchored permanently on-chain in the `Memo` field of a live transaction on `plancoin-2-test-1` (recorded in [`docs/PROOF_OF_EXISTENCE.txt`](./PROOF_OF_EXISTENCE.txt) and the `v2.0.3` GitHub Release notes), making retroactive tampering mathematically impossible.
