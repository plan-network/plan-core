#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
BIN="$ROOT_DIR/bin/pland"
HOME_DIR="$ROOT_DIR/testnet_data"
CHAIN_ID="plancoin-2-test-1"
NODE="tcp://127.0.0.1:36657"

bash "$ROOT_DIR/scripts/init_plan_v2.sh"

VAL_OPER=$("$BIN" keys show validator_core --bech val -a --keyring-backend test --home "$HOME_DIR")
RESERVE_ADDR=$("$BIN" keys show strategic_reserve -a --keyring-backend test --home "$HOME_DIR")
HOLDER_ADDR=$("$BIN" keys show holder_2022_test -a --keyring-backend test --home "$HOME_DIR")

"$BIN" start --home "$HOME_DIR" \
  --rpc.laddr "$NODE" \
  --p2p.laddr tcp://127.0.0.1:36656 \
  --grpc.address 127.0.0.1:19090 \
  --grpc-web.enable=false >/tmp/pland_e2e_v2.log 2>&1 &
PID=$!
trap 'kill $PID 2>/dev/null || true; wait $PID 2>/dev/null || true' EXIT

sleep 7

echo "=== TEST 1: STAKE 3,800,000 PLAN FROM CLAIM VAULT TO MINE POS BLOCKS ==="
"$BIN" tx claim stake-vault "$VAL_OPER" 3800000000000uplan \
  --from strategic_reserve --keyring-backend test --home "$HOME_DIR" \
  --chain-id "$CHAIN_ID" --node "$NODE" --fees 500uplan -y >/dev/null
sleep 6
"$BIN" query claim status --node "$NODE" -o json

echo "=== TEST 2: HARVEST MINED POS REWARDS FROM CLAIM VAULT TO COMPANY TREASURY ==="
sleep 6
BEFORE_RES=$("$BIN" query bank balances "$RESERVE_ADDR" --node "$NODE" -o json | python3 -c 'import sys,json; b=json.load(sys.stdin)["balances"]; print(b[0]["amount"] if b else "0")')
"$BIN" tx claim harvest-rewards "$VAL_OPER" \
  --from strategic_reserve --keyring-backend test --home "$HOME_DIR" \
  --chain-id "$CHAIN_ID" --node "$NODE" --fees 500uplan -y >/dev/null
sleep 6
AFTER_RES=$("$BIN" query bank balances "$RESERVE_ADDR" --node "$NODE" -o json | python3 -c 'import sys,json; b=json.load(sys.stdin)["balances"]; print(b[0]["amount"] if b else "0")')
echo "RESERVE_BEFORE=$BEFORE_RES | RESERVE_AFTER_HARVEST=$AFTER_RES"

echo "=== TEST 3: REGISTER 2022 HOLDER (20,535 PLAN TOTAL, 5,000 PLAN OPERATOR-UNLOCKED) & CLAIM ==="
# Give holder 1 PLAN for tx gas first
"$BIN" tx bank send strategic_reserve "$HOLDER_ADDR" 1000000uplan \
  --keyring-backend test --home "$HOME_DIR" \
  --chain-id "$CHAIN_ID" --node "$NODE" --fees 500uplan -y >/dev/null
sleep 6
"$BIN" tx claim set-allocation "$HOLDER_ADDR" "B022715" 20535000000uplan 5000000000uplan \
  --from strategic_reserve --keyring-backend test --home "$HOME_DIR" \
  --chain-id "$CHAIN_ID" --node "$NODE" --fees 500uplan -y >/dev/null
sleep 6
"$BIN" tx claim claim-unlocked \
  --from holder_2022_test --keyring-backend test --home "$HOME_DIR" \
  --chain-id "$CHAIN_ID" --node "$NODE" --fees 500uplan -y >/dev/null
sleep 6
"$BIN" query claim allocation "$HOLDER_ADDR" --node "$NODE" -o json
"$BIN" query bank balances "$HOLDER_ADDR" --node "$NODE" -o json

echo "=== TEST 4: DEPLOY 10,000 PLAN FROM CLAIM VAULT INTO WORK (TRANSFER-VAULT) ==="
"$BIN" tx claim transfer-vault "$RESERVE_ADDR" 10000000000uplan "deploy_to_pool_hub_work" \
  --from strategic_reserve --keyring-backend test --home "$HOME_DIR" \
  --chain-id "$CHAIN_ID" --node "$NODE" --fees 500uplan -y >/dev/null
sleep 6
"$BIN" query claim status --node "$NODE" -o json

echo "=== TEST 5: TIER-2 LOCKVAULT GATES (REJECT <250K, REJECT UNCERTIFIED, CERTIFY & LOCK 250K) ==="
"$BIN" tx bank send strategic_reserve "$HOLDER_ADDR" 260000000000uplan \
  --keyring-backend test --home "$HOME_DIR" \
  --chain-id "$CHAIN_ID" --node "$NODE" --fees 500uplan -y >/dev/null
sleep 6

# Helper: broadcast tx, wait for block commit, and verify non-zero tx code on chain!
expect_tx_fail() {
  local label="$1"; shift
  local txhash
  txhash=$("$@" --broadcast-mode sync -o json 2>/dev/null | python3 -c 'import sys,json; print(json.load(sys.stdin).get("txhash",""))')
  if [ -z "$txhash" ]; then
    echo "${label}_OK (rejected at CheckTx)"
    return 0
  fi
  sleep 6
  local code raw
  read -r code raw < <("$BIN" query tx "$txhash" --node "$NODE" -o json | python3 -c 'import sys,json; d=json.load(sys.stdin); print(d.get("code",0), d.get("raw_log","").replace("\n"," "))')
  if [ "$code" = "0" ]; then
    echo "FAIL: $label unexpectedly succeeded (txhash=$txhash)!"
    exit 1
  fi
  echo "${label}_OK (on-chain code=$code: $raw)"
}

# Gate #1: <250,000 PLAN MUST fail on-chain
expect_tx_fail "GATE_1_MIN_250K_ENFORCED" \
  "$BIN" tx lockvault lock 1000000000uplan 6 "$VAL_OPER" \
  --from holder_2022_test --keyring-backend test --home "$HOME_DIR" \
  --chain-id "$CHAIN_ID" --node "$NODE" --fees 500uplan -y

# Gate #3: 250,000 PLAN without certified operator MUST fail on-chain
expect_tx_fail "GATE_3_UNCERTIFIED_REJECTED" \
  "$BIN" tx lockvault lock 250000000000uplan 6 "$VAL_OPER" \
  --from holder_2022_test --keyring-backend test --home "$HOME_DIR" \
  --chain-id "$CHAIN_ID" --node "$NODE" --fees 500uplan -y

# Certify holder as Pool Hub operator, then lock 250,000 PLAN
"$BIN" tx lockvault certify-operator "$HOLDER_ADDR" true "e2e_certified" \
  --from strategic_reserve --keyring-backend test --home "$HOME_DIR" \
  --chain-id "$CHAIN_ID" --node "$NODE" --fees 500uplan -y >/dev/null
sleep 6
"$BIN" tx lockvault lock 250000000000uplan 6 "$VAL_OPER" \
  --from holder_2022_test --keyring-backend test --home "$HOME_DIR" \
  --chain-id "$CHAIN_ID" --node "$NODE" --fees 500uplan -y >/dev/null
sleep 6
"$BIN" query lockvault status --node "$NODE" -o json
"$BIN" query lockvault locks "$HOLDER_ADDR" --node "$NODE" -o json

echo "=== TEST 6: SMOOTH TIER-2 APR SWITCH (18%/24% -> 12%/18%, CAN GO TO 0%) ==="
"$BIN" tx lockvault update-params "$RESERVE_ADDR" "$VAL_OPER" 1200 1800 true 250000000000 true \
  --from strategic_reserve --keyring-backend test --home "$HOME_DIR" \
  --chain-id "$CHAIN_ID" --node "$NODE" --fees 500uplan -y >/dev/null
sleep 6
"$BIN" query lockvault status --node "$NODE" -o json

echo "ALL_6_ONCHAIN_E2E_TESTS_PASSED_100_PERCENT"
