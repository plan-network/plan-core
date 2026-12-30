# PlanCoin 2.0 (`PLAN`) — Tokenomics & Continuity Model

> **Native Coin:** `PLAN` (`base: uplan`, `exponent: 6`, `1 PLAN = 1,000,000 uplan`)  
> **Initial Genesis Supply:** **`8,000,000 PLAN`**  
> **Emission Model:** Governance-steered uncapped PoS supply (Ethereum / Cosmos `ATOM` paradigm), **zero automatic burn**.

---

## 1. Initial Genesis Allocation (`8,000,000 PLAN`)

| Pool / Allocation | Amount (`PLAN`) | Share | Control & On-Chain Rules |
| :--- | ---: | ---: | :--- |
| **2022 Continuity Claim Vault (`x/claim`)** | `4,000,000` | `50.0%` | Reserved `1:1` for verified `2022` snapshot participants (`12`-quarter release schedule + optional acceleration). Actively staked on validators; unclaimed remainder returns to the Strategic Reserve via governance. |
| **Strategic Reserve & Ecosystem Liquidity** | `4,000,000` | `50.0%` | Controlled by on-chain **`3-of-5` multisig**. Funds initial DEX liquidity (`Osmosis PLAN/USDC`), validator security bootstrap, ecosystem grants, and infrastructure. |
| **Total Genesis Supply** | **`8,000,000`** | **`100.0%`** | Transparent and auditable in real time via `/api/supply/total` and `/api/supply/circulating`. |

---

## 2. Two-Tier Proof-of-Stake Emission Architecture

PlanCoin 2.0 separates everyday open-market delegation from institutional validator infrastructure:

1. **Tier 1 — Standard Public Delegation (`x/staking`):**
   - Entry threshold: **`>= 1 PLAN`** (open to any holder via `wallet.plancoin.net` or `Keplr`).
   - Unbonding period: **`21` days** (standard Cosmos security model).
   - Manual re-delegation guarded by a **`12`-hour** cooldown (`Tier1ReinvestGuardDecorator`) with on-chain protection against `x/authz` compounding bots.
   - Standard network inflation parameters (`12%–18% APR` range in public defaults), dynamically adjustable by **`x/gov`**.
2. **Tier 2 — Validator Pool Vault (`x/lockvault`):**
   - Entry threshold: **`>= 250,000 PLAN`** + **`6` or `12` month** lock + **active `24/7` certified validator**.
   - Designed for ecosystem infrastructure operators; rewards are freely claimable daily and support optional per-block `auto_reinvest` in `EndBlocker`.
   - Public default parameters are conservative (`18% / 24% APR`) and fully governable via on-chain **`x/gov`**.

---

## 3. Supply Governance & Transparency

- **No Artificial Supply Ceiling & Zero Auto-Burn:** Following Ethereum and Cosmos Hub (`ATOM`), PlanCoin 2.0 avoids rigid deflationary cliffs or destructive auto-burn scripts that could starve validator security budgets.
- **Full Governance Control Down to `0%`:** Token holders and validators can steer issuance rates upward or downward — all the way to **`0%`** — at any time through transparent on-chain **`x/gov`** proposals.
- **Real-Time Supply Endpoints (CoinGecko / Explorer Compatible):**
  - Total Supply: `https://plancoin.net/api/supply/total`
  - Circulating Supply: `https://plancoin.net/api/supply/circulating`
