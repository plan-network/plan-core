@echo off
chcp 65001 >nul
title PlanCoin 2.0 (PLAN) — Testnet Node (Windows 10)
echo ==========================================================
echo   PLANCOIN 2.0 (PLAN) — ЗАПУСК ТЕСТОВОЙ НОДЫ (WINDOWS 10)
echo ==========================================================

set NODE_HOME=%USERPROFILE%\.pland
set CHAIN_ID=plancoin-2-test-1

if not exist "%~dp0pland.exe" (
    echo [ОШИБКА] Положите pland.exe в одну папку с этим файлом!
    pause
    exit /b 1
)

if not exist "%NODE_HOME%\config\genesis.json" (
    echo [1/2] Первичная инициализация узла в %NODE_HOME% ...
    "%~dp0pland.exe" init "roman-win10-node" --chain-id %CHAIN_ID% --default-denom uplan --home "%NODE_HOME%"
    echo Готово! Замените %NODE_HOME%\config\genesis.json на общий файл тестовой сети и пропишите persistent_peers.
    pause
    exit /b 0
)

echo [2/2] Запуск узла PlanCoin 2.0 (PLAN)...
"%~dp0pland.exe" start --home "%NODE_HOME%" --minimum-gas-prices="0.001uplan"
pause
