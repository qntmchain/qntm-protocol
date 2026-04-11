#!/usr/bin/env bash
# test-testnet.sh — Integration tests for the QNTM Docker testnet
#
# Requires: running testnet (docker compose up)
# Usage: bash tests/integration/test-testnet.sh
#
# Tests:
#   1. Node RPC is responding
#   2. Blocks are being produced
#   3. Correct chain-id
#   4. Validator is active
#   5. Bank module query works
#   6. Faucet health endpoint works
#   7. Faucet drip returns a tx hash

set -euo pipefail

RPC="${RPC:-http://localhost:26657}"
FAUCET="${FAUCET:-http://localhost:8080}"
CHAIN_ID="${CHAIN_ID:-qntm-testnet-1}"

PASS=0
FAIL=0

pass() { echo "  ✓ $1"; PASS=$((PASS + 1)); }
fail() { echo "  ✗ $1"; FAIL=$((FAIL + 1)); }

test_rpc() {
  echo "── Node RPC ──"

  # 1. Health endpoint
  if curl -sf "${RPC}/health" > /dev/null 2>&1; then
    pass "RPC health endpoint responds"
  else
    fail "RPC health endpoint not responding"
    return
  fi

  # 2. Status returns correct chain-id
  STATUS=$(curl -sf "${RPC}/status")
  NETWORK=$(echo "$STATUS" | jq -r '.result.node_info.network')
  if [ "$NETWORK" = "$CHAIN_ID" ]; then
    pass "Chain ID is ${CHAIN_ID}"
  else
    fail "Chain ID expected ${CHAIN_ID}, got ${NETWORK}"
  fi

  # 3. Blocks are being produced (height > 0)
  HEIGHT=$(echo "$STATUS" | jq -r '.result.sync_info.latest_block_height')
  if [ "$HEIGHT" -gt 0 ] 2>/dev/null; then
    pass "Blocks produced (height: ${HEIGHT})"
  else
    fail "No blocks produced (height: ${HEIGHT})"
  fi

  # 4. Node is not catching up
  CATCHING_UP=$(echo "$STATUS" | jq -r '.result.sync_info.catching_up')
  if [ "$CATCHING_UP" = "false" ]; then
    pass "Node is synced (not catching up)"
  else
    fail "Node is catching up"
  fi
}

test_validators() {
  echo "── Validators ──"

  # 5. At least one validator is active
  VALIDATORS=$(curl -sf "${RPC}/validators" | jq '.result.validators | length')
  if [ "$VALIDATORS" -gt 0 ] 2>/dev/null; then
    pass "Active validators: ${VALIDATORS}"
  else
    fail "No active validators"
  fi
}

test_abci() {
  echo "── ABCI Info ──"

  # 6. App info returns QNTM
  APP_DATA=$(curl -sf "${RPC}/abci_info" | jq -r '.result.response.data // empty')
  if echo "$APP_DATA" | grep -qi "qntm"; then
    pass "ABCI app identifies as QNTM"
  else
    fail "ABCI app data: ${APP_DATA}"
  fi
}

test_faucet() {
  echo "── Faucet ──"

  # 7. Faucet health
  HEALTH=$(curl -sf "${FAUCET}/health" 2>/dev/null | jq -r '.status // empty')
  if [ "$HEALTH" = "ok" ]; then
    pass "Faucet health endpoint responds"
  else
    fail "Faucet health not responding"
    return
  fi

  # 8. Faucet drip — generates a fresh key for each test run
  FRESH_ADDR=$(docker exec qntm-validator-0 sh -c "
    KEY=test-\$(date +%s)
    qntmd keys add \$KEY --keyring-backend test --home /home/qntm/.qntmd 2>/dev/null
    qntmd keys show \$KEY -a --keyring-backend test --home /home/qntm/.qntmd
  " 2>/dev/null | tail -1)
  if [ -z "$FRESH_ADDR" ]; then
    fail "Could not generate test address"
    return
  fi
  DRIP=$(curl -sf "${FAUCET}/request?address=${FRESH_ADDR}" 2>/dev/null)
  TX_HASH=$(echo "$DRIP" | jq -r '.txHash // empty')
  if [ -n "$TX_HASH" ]; then
    pass "Faucet drip returned tx hash: ${TX_HASH}"
  else
    ERROR=$(echo "$DRIP" | jq -r '.error // empty')
    fail "Faucet drip failed: ${ERROR}"
  fi
}

echo "=== QNTM Testnet Integration Tests ==="
echo ""

test_rpc
test_validators
test_abci
test_faucet

echo ""
echo "=== Results: ${PASS} passed, ${FAIL} failed ==="

if [ "$FAIL" -gt 0 ]; then
  exit 1
fi
