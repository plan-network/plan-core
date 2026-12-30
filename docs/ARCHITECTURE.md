# PlanCoin 2.0 (`PLAN`) — Technical Architecture

> **Core Stack:** `Cosmos SDK v0.50.15` · `CometBFT v0.38.27` · `IBC-Go v8.8.0` · `Go 1.24+`  
> **Native Asset:** `PLAN` (`base: uplan`, `1 PLAN = 1,000,000 uplan`, Bech32 prefix: `plan1...`)

---

## 1. Layered Network Architecture

```text
+-----------------------------------------------------------------------+
|                   Ecosystem & Cross-Chain Interfaces                  |
|   Web Wallet & Explorer (wallet.plancoin.net) | Keplr | Osmosis DEX   |
+-----------------------------------+-----------------------------------+
                                    | HTTPS / WSS / REST / IBC (ics20-1)
+-----------------------------------v-----------------------------------+
|                     PlanCoin 2.0 Application Layer                    |
|  Standard Cosmos Modules: x/auth, x/bank, x/staking, x/distribution,  |
|                           x/slashing, x/gov, x/mint, x/authz, ibc-go  |
|  Custom Modules:          x/claim (2022 Continuity Vault)             |
|                           x/lockvault (Tier-2 Validator Pool Vault)   |
|  Custom AnteHandler:      Tier1ReinvestGuardDecorator (app/ante.go)   |
+-----------------------------------+-----------------------------------+
                                    | ABCI 2.0
+-----------------------------------v-----------------------------------+
|                 CometBFT v0.38.27 BFT Consensus Engine                |
|     5.0s Block Time | Instant Finality | State Sync (~15s bootstrap)  |
+-----------------------------------------------------------------------+
```

---

## 2. Custom On-Chain Modules

### A. `x/claim` — 2022 Holder Continuity Vault (`4,000,000 PLAN`)
- Preserves **`1:1`** continuity for verified historical `PLA / XPL` holders from the **February–April 2022** snapshot.
- Supports quarterly scheduled release (`12` quarters / `3` years) and optional operator acceleration.
- **Actively Staked Vault:** Vault funds participate in consensus via `stake-vault` and route earned staking rewards to the network treasury (`harvest-rewards`), while on-chain invariants guarantee that confirmed 2022 holder allocations can never be overspent.

### B. `x/lockvault` — Tier-2 Validator Pool Vault (`authtypes.Minter`)
- Designed for institutional validators and ecosystem pool operators backing real network infrastructure.
- Enforces **three simultaneous on-chain gates**:
  1. Minimum locked stake: **`>= 250,000 PLAN`**.
  2. Time lock commitment: **`6`** or **`12` months**.
  3. Active certified validator status (`24/7` uptime license; rewards automatically pause to `0%` if the validator goes offline or is jailed).
- Accrued rewards can be claimed at any time (`ClaimLockRewards`), reinvested manually (`reinvest-rewards`), or auto-compounded in `EndBlocker` (`auto_reinvest = true`). All parameters are steerable via on-chain **`x/gov`**, including downward adjustment all the way to **`0%`**.

### C. `Tier1ReinvestGuardDecorator` (`app/ante.go`)
- Protects organic human participation on Tier-1 (`x/staking`):
  - Enforces a **`12`-hour (`43,200s`)** cooldown between manual reward-claim / re-delegation cycles.
  - Blocks automated compounding via `x/authz` (`MsgExec`) on Tier-1 wallets.

---

## 3. Interoperability & Node Operations

- **IBC (`ics20-1`):** Native cross-chain token transfers via `Hermes` relayer to **Osmosis** and the broader Cosmos ecosystem.
- **State Sync:** Enabled (`snapshot-interval = 20`), allowing new Linux, Windows 10/11, and macOS nodes to sync from zero to live chain head in **`~15 seconds`**.
- **Public Verification:** All testnet consensus, `kill -9` crash recovery, `3-of-5` multisig, and module E2E results are documented in [TESTNET_VERIFICATION_REPORT_v2.0.3.md](./TESTNET_VERIFICATION_REPORT_v2.0.3.md) and anchored on-chain in [PROOF_OF_EXISTENCE.txt](./PROOF_OF_EXISTENCE.txt).
