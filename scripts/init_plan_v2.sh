#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
BIN="$ROOT_DIR/bin/pland"
HOME_DIR="$ROOT_DIR/testnet_data"
CHAIN_ID="${CHAIN_ID:-plancoin-2-test-1}"

if [ ! -x "$BIN" ]; then
  echo "ERROR: $BIN not found"
  exit 1
fi

rm -rf "$HOME_DIR"
mkdir -p "$HOME_DIR"

echo "=== 1. INIT PLANCOIN 2.0 GENESIS ($CHAIN_ID, uplan) ==="
"$BIN" init "plancoin2-seed-1" --chain-id "$CHAIN_ID" --default-denom uplan --home "$HOME_DIR" >/dev/null 2>&1

echo "=== 2. CREATE GENESIS ACCOUNTS (8,000,000 PLAN TOTAL — 100% MINING READY) ==="
for acct in validator_core strategic_reserve holder_2022_test testnet_faucet; do
  "$BIN" keys add "$acct" --keyring-backend test --home "$HOME_DIR" >/dev/null 2>&1
done

VAL_ADDR=$("$BIN" keys show validator_core -a --keyring-backend test --home "$HOME_DIR")
VAL_OPER=$("$BIN" keys show validator_core --bech val -a --keyring-backend test --home "$HOME_DIR")
RESERVE_ADDR=$("$BIN" keys show strategic_reserve -a --keyring-backend test --home "$HOME_DIR")
HOLDER_ADDR=$("$BIN" keys show holder_2022_test -a --keyring-backend test --home "$HOME_DIR")
FAUCET_ADDR=$("$BIN" keys show testnet_faucet -a --keyring-backend test --home "$HOME_DIR")

# Exact deterministic Bech32 address of the on-chain x/claim module vault ("claim" -> sha256[:20])
CLAIM_MODULE_ADDR=$(python3 - << 'PY'
import hashlib

CHARSET = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"
def polymod(values):
    GEN = [0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3]
    chk = 1
    for v in values:
        b = chk >> 25
        chk = (chk & 0x1ffffff) << 5 ^ v
        for i in range(5):
            chk ^= GEN[i] if ((b >> i) & 1) else 0
    return chk

def hrp_expand(s):
    return [ord(x) >> 5 for x in s] + [0] + [ord(x) & 31 for x in s]

def convertbits(data, frombits, tobits, pad=True):
    acc, bits, ret = 0, 0, []
    maxv = (1 << tobits) - 1
    for value in data:
        acc = (acc << frombits) | value
        bits += frombits
        while bits >= tobits:
            bits -= tobits
            ret.append((acc >> bits) & maxv)
    if pad and bits:
        ret.append((acc << (tobits - bits)) & maxv)
    return ret

raw = hashlib.sha256(b"claim").digest()[:20]
data5 = convertbits(raw, 8, 5)
values = hrp_expand("plan") + data5
pm = polymod(values + [0, 0, 0, 0, 0, 0]) ^ 1
chk = [(pm >> 5 * (5 - i)) & 31 for i in range(6)]
print("plan1" + "".join(CHARSET[d] for d in data5 + chk))
PY
)

echo "  validator_core    : $VAL_ADDR ($VAL_OPER) — 100,000 PLAN genesis stake"
echo "  x/claim vault     : $CLAIM_MODULE_ADDR — 4,000,000 PLAN (Managed & Mining 2022 Claim Vault)"
echo "  strategic_reserve : $RESERVE_ADDR — 3,850,000 PLAN (Company Treasury & Admin Authority)"
echo "  testnet_faucet    : $FAUCET_ADDR — 50,000 PLAN (Unprivileged Testnet Faucet)"
echo "  holder_2022_test  : $HOLDER_ADDR — Test 2022 holder account"

python3 - "$HOME_DIR/config/genesis.json" "$RESERVE_ADDR" "$VAL_OPER" << 'PY'
import json, sys, time
p, admin_addr, val_oper = sys.argv[1], sys.argv[2], sys.argv[3]
g = json.load(open(p, encoding="utf-8"))
a = g["app_state"]

a["staking"]["params"]["bond_denom"] = "uplan"
a["staking"]["params"]["unbonding_time"] = "1814400s" # 21 days Tier-1 standard
a["mint"]["minter"]["inflation"] = "0.135000000000000000"     # Exact 13.5% initial (~1.15%/mo at 95% bonded)
a["mint"]["params"]["mint_denom"] = "uplan"
a["mint"]["params"]["inflation_min"] = "0.120000000000000000" # 12% APR (~1.0%/mo Tier-1 standard wallet)
a["mint"]["params"]["inflation_max"] = "0.180000000000000000" # 18% APR (~1.5%/mo Tier-1 standard wallet)
a["mint"]["params"]["goal_bonded"] = "0.850000000000000000"   # Calibrated for 85-95% staked supply!
a["mint"]["params"]["blocks_per_year"] = "6311520" # Exact 5.0s block time

if "crisis" in a and "constant_fee" in a["crisis"]:
    a["crisis"]["constant_fee"]["denom"] = "uplan"
if "gov" in a and "params" in a["gov"]:
    for k in ("min_deposit", "expedited_min_deposit"):
        if k in a["gov"]["params"] and isinstance(a["gov"]["params"][k], list):
            for c in a["gov"]["params"][k]:
                c["denom"] = "uplan"

a["bank"]["denom_metadata"] = [{
    "description": "PlanCoin 2.0 (PLAN) — Official 1:1 upgrade of Plancoin (PLA/XPL 2020-2024) on Cosmos SDK & IBC",
    "denom_units": [
        {"denom": "uplan", "exponent": 0, "aliases": ["microplan"]},
        {"denom": "PLAN", "exponent": 6, "aliases": ["plan", "plancoin"]}
    ],
    "base": "uplan",
    "display": "PLAN",
    "name": "PlanCoin 2.0",
    "symbol": "PLAN",
    "uri": "https://github.com/plan-network",
    "uri_hash": ""
}]

a["claim"] = {
    "params": {
        "admin_authority": admin_addr,
        "reward_recipient": admin_addr,
        "claim_start_time": int(time.time()),
        "vesting_quarters": 12,
        "quarter_seconds": 7776000,
        "claims_enabled": True
    },
    "allocations": []
}

a["lockvault"] = {
    "params": {
        "admin_authority": admin_addr,
        "default_validator": val_oper,
        "apr_6m_bps": 1800,
        "apr_12m_bps": 2400,
        "locks_enabled": True,
        "min_lock_uplan": "250000000000",
        "require_certified_operator": True
    },
    "next_lock_id": 1,
    "locks": [],
    "certified_operators": [admin_addr]
}

json.dump(g, open(p, "w", encoding="utf-8"), indent=2, ensure_ascii=False)
print("GENESIS_METADATA_AND_MODULES_OK")
PY

# Exact 8,000,000.000000 PLAN = 8,000,000,000,000 uplan
"$BIN" genesis add-genesis-account "$VAL_ADDR" 100000000000uplan --home "$HOME_DIR"
"$BIN" genesis add-genesis-account "$CLAIM_MODULE_ADDR" 4000000000000uplan --module-name claim --home "$HOME_DIR"
"$BIN" genesis add-genesis-account "$RESERVE_ADDR" 3850000000000uplan --home "$HOME_DIR"
"$BIN" genesis add-genesis-account "$FAUCET_ADDR" 50000000000uplan --home "$HOME_DIR"

"$BIN" genesis gentx validator_core 100000000000uplan \
  --chain-id "$CHAIN_ID" \
  --moniker "plancoin2-core-1" \
  --keyring-backend test \
  --home "$HOME_DIR" >/dev/null 2>&1

"$BIN" genesis collect-gentxs --home "$HOME_DIR" >/dev/null 2>&1
"$BIN" genesis validate-genesis --home "$HOME_DIR"

python3 - "$HOME_DIR/config/config.toml" "$HOME_DIR/config/app.toml" << 'PY'
import re, sys
cfg_p, app_p = sys.argv[1], sys.argv[2]
cfg = open(cfg_p, encoding="utf-8").read()
cfg = re.sub(r'cors_allowed_origins\s*=\s*\[.*?\]', 'cors_allowed_origins = ["*"]', cfg)
cfg = re.sub(r'timeout_commit\s*=\s*".*?"', 'timeout_commit = "5s"', cfg)
open(cfg_p, "w", encoding="utf-8").write(cfg)

app = open(app_p, encoding="utf-8").read()
app = re.sub(r'minimum-gas-prices\s*=\s*".*?"', 'minimum-gas-prices = "0.001uplan"', app)
app = re.sub(r'(\[api\][\s\S]*?enable\s*=\s*)false', r'\1true', app, count=1)
app = re.sub(r'(enabled-unsafe-cors\s*=\s*)false', r'\1true', app)
open(app_p, "w", encoding="utf-8").write(app)
print("CONFIG_5S_BLOCK_OK")
PY
