# Security Policy — PlanCoin 2.0 (`PLAN Network`)

## Supported Versions

| Version | Network | Supported |
| :--- | :--- | :---: |
| `v2.0.3` | `plancoin-2-test-1` (Public Testnet) / Mainnet Candidate | ✅ Yes |
| `< v2.0.3` | Legacy test builds | ❌ No |

---

## Core Security Guarantees (Verified in `v2.0.3`)

1. **Reproducible Static Binaries:** All official release artifacts (`Linux amd64`, `Windows amd64`, `macOS arm64`) are compiled with `CGO_ENABLED=0 -trimpath -ldflags="-s -w"` and published with verifiable `SHA256SUMS.txt`.
2. **Treasury Multisig (`3-of-5`):** Strategic Reserve and governance/admin operations are secured by an on-chain `3-of-5` secp256k1 multisig threshold (tested live: `2/5` rejected with `code=4`, `3/5` passed with `code=0`).
3. **Custom Module Invariants:**
   - `x/claim`: confirmed 2022 holder allocations are protected on-chain by reserve invariants; zero auto-burn.
   - `x/lockvault`: enforces minimum threshold (`>= 250,000 PLAN`), lock duration (`6/12` months), and active certified `24/7` validator status; automatic emission pause on node downtime/slashing.
   - `app/ante.go` (`Tier1ReinvestGuardDecorator`): enforces a `12`-hour (`43,200s`) manual re-delegation cooldown on Tier-1 accounts and blocks automated `x/authz` compounding bots.
4. **Web Gateway Hardening (`plan-wallet v2.0.12`):** Strict SSRF (`/rest//... → 403`), path traversal (`/rpc/.. → 403`), JSON-RPC allowlist, `4.5s` DoS-mitigating response cache, and fail-closed CoinGecko supply endpoints.

---

## Responsible Disclosure

If you discover a vulnerability in `plan-core`, `plan-wallet`, or any public `plancoin.net` infrastructure:

1. **Do not** disclose the issue publicly or exploit it on live networks.
2. Open a private security advisory via GitHub Security Advisories on `https://github.com/plan-network/plan-core/security/advisories/new`.
3. Include clear reproduction steps, affected component/version, and impact assessment.

The `PLAN Network Core Team` acknowledges valid reports within **48 hours** and coordinates patch releases prior to public disclosure.
