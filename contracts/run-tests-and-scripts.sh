#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEPLOYMENTS_FILE="$ROOT_DIR/deployments/base-sepolia.json"

require_cmd() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "[ERROR] Missing required command: $1"
    exit 1
  fi
}

require_env() {
  local name="$1"
  if [[ -z "${!name:-}" ]]; then
    echo "[ERROR] Missing required environment variable: $name"
    exit 1
  fi
}

read_json_key() {
  local key="$1"
  jq -r "$key" "$DEPLOYMENTS_FILE"
}

require_cmd forge
require_cmd jq

require_env RPC_URL
require_env PRIVATE_KEY

echo "[1/6] Running tests"
forge test -vv

echo "[2/6] Deploying contracts"
forge script script/Deploy.s.sol:Deploy --rpc-url "$RPC_URL" --broadcast

if [[ ! -f "$DEPLOYMENTS_FILE" ]]; then
  echo "[ERROR] Deployments file not found: $DEPLOYMENTS_FILE"
  exit 1
fi

export WAT_ADDRESS="$(read_json_key '.wat')"
export USDC_ADDRESS="$(read_json_key '.mock_usdc')"
export REGISTRY_ADDRESS="$(read_json_key '.compliance_registry')"

if [[ "$WAT_ADDRESS" == "null" || "$USDC_ADDRESS" == "null" || "$REGISTRY_ADDRESS" == "null" ]]; then
  echo "[ERROR] Missing required addresses in $DEPLOYMENTS_FILE"
  exit 1
fi

echo "[3/6] Initializing and seeding Uniswap pool"
forge script script/PoolInitAndSeed.s.sol:PoolInitAndSeed --rpc-url "$RPC_URL" --broadcast

echo "[4/6] Writing pool to deployments"
forge script script/WritePoolToDeployments.s.sol:WritePoolToDeployments --rpc-url "$RPC_URL" --broadcast

echo "[5/6] Configuring Oracle pool"
forge script script/PostDeploySetup.s.sol:PostDeploySetup --rpc-url "$RPC_URL" --broadcast

if [[ "${RUN_MICRO_SWAP:-0}" == "1" ]]; then
  echo "[6/6] Running MicroSwap"
  forge script script/MicroSwap.s.sol:MicroSwap --rpc-url "$RPC_URL" --broadcast
else
  echo "[6/6] Skipping MicroSwap (set RUN_MICRO_SWAP=1 to run it)"
fi

echo "[OK] Tests + scripts completed successfully"
