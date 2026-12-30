#!/usr/bin/env bash
set -euo pipefail

# ==============================================================================
# PLANCOIN 2.0 (PLAN) — АВТОУСТАНОВЩИК КРУГЛОСУТОЧНОГО УЗЛА-ВАЛИДАТОРА (LINUX)
# Поддержка: Ubuntu 22.04 / 24.04 LTS, Debian 12 (x86_64)
# ==============================================================================

MONIKER="${1:-plancoin2-validator}"
CHAIN_ID="${CHAIN_ID:-plancoin-2-test-1}"
NODE_HOME="${NODE_HOME:-$HOME/.pland}"
BIN_SRC="${BIN_SRC:-./pland}"

echo "============================================================"
echo "  PLANCOIN 2.0 (PLAN) — УСТАНОВКА УЗЛА ($MONIKER)"
echo "============================================================"

if [ ! -f "$BIN_SRC" ]; then
  echo "[!] Положите бинарник linux_amd64/pland рядом со скриптом (или укажите BIN_SRC=/путь/к/pland)"
  exit 1
fi

sudo install -m 0755 "$BIN_SRC" /usr/local/bin/pland
echo "[1/4] Установлен /usr/local/bin/pland: $(/usr/local/bin/pland version)"

if [ ! -f "$NODE_HOME/config/genesis.json" ]; then
  /usr/local/bin/pland init "$MONIKER" --chain-id "$CHAIN_ID" --default-denom uplan --home "$NODE_HOME" >/dev/null 2>&1
  echo "[2/4] Инициализирован каталог $NODE_HOME (блок 5.0с, min-gas 0.001uplan)"
fi

if [ -f "./genesis.json" ]; then
  cp ./genesis.json "$NODE_HOME/config/genesis.json"
  echo "[3/4] Подключён единый genesis.json сети $CHAIN_ID"
fi

if [ -n "${PEERS:-}" ]; then
  sed -i -E "s|^persistent_peers = .*|persistent_peers = \"$PEERS\"|" "$NODE_HOME/config/config.toml"
  echo "[3.1] Прописаны persistent_peers: $PEERS"
fi

sudo tee /etc/systemd/system/pland.service >/dev/null <<EOF
[Unit]
Description=PlanCoin 2.0 (PLAN) Validator Node
After=network-online.target
Wants=network-online.target

[Service]
User=$USER
ExecStart=/usr/local/bin/pland start --home $NODE_HOME --minimum-gas-prices=0.001uplan
Restart=always
RestartSec=3
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
EOF

sudo systemctl daemon-reload
sudo systemctl enable pland
echo "[4/4] Служба systemd 'pland' готова! Запуск: sudo systemctl start pland && journalctl -u pland -f"
