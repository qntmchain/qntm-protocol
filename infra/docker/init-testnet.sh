#!/usr/bin/env bash
# init-testnet.sh — Initialize a 3-validator QNTM testnet using Docker
#
# Run once before first `docker compose up`.
# Generates genesis.json with ML-DSA-65 validator keys for all 3 validators,
# distributes config to each validator's data volume.
#
# Usage:
#   bash infra/docker/init-testnet.sh
#
# After this:
#   docker compose -f infra/docker/docker-compose.yml up -d

set -euo pipefail

CHAIN_ID="${CHAIN_ID:-qntm-testnet-1}"
COMPOSE_FILE="$(dirname "$0")/docker-compose.yml"
IMAGE="qntm/node:latest"

log() { echo "[$(date -u +%H:%M:%S)] $*"; }

# ── 1. Build the node image ───────────────────────────────────────────────────
log "Building node image..."
docker compose -f "${COMPOSE_FILE}" build validator-0

# ── 2. Initialize each validator's config in its volume ──────────────────────
for i in 0 1 2; do
  log "Initializing validator-${i}..."
  docker run --rm \
    -v "qntm-validator-${i}-data:/home/qntm/.qntmd" \
    "${IMAGE}" \
    init "validator-${i}" --chain-id "${CHAIN_ID}"
done

# ── 3. Collect validator keys and build genesis ───────────────────────────────
log "Collecting validator public keys..."

V0_PUBKEY=$(docker run --rm \
  -v qntm-validator-0-data:/home/qntm/.qntmd \
  "${IMAGE}" tendermint show-validator)

V1_PUBKEY=$(docker run --rm \
  -v qntm-validator-1-data:/home/qntm/.qntmd \
  "${IMAGE}" tendermint show-validator)

V2_PUBKEY=$(docker run --rm \
  -v qntm-validator-2-data:/home/qntm/.qntmd \
  "${IMAGE}" tendermint show-validator)

log "  validator-0: ${V0_PUBKEY}"
log "  validator-1: ${V1_PUBKEY}"
log "  validator-2: ${V2_PUBKEY}"

# ── 4. Generate genesis with all 3 validators ────────────────────────────────
log "Building genesis.json..."
GENESIS_WORK=$(mktemp -d)

# Use validator-0's config as the genesis base
docker run --rm \
  -v qntm-validator-0-data:/home/qntm/.qntmd \
  -v "${GENESIS_WORK}:/tmp/genesis" \
  "${IMAGE}" sh -c "cp -r /home/qntm/.qntmd/config /tmp/genesis/"

# Add faucet genesis account (100M QNTM for dripping)
docker run --rm \
  -v "${GENESIS_WORK}/config:/home/qntm/.qntmd/config" \
  "${IMAGE}" genesis add-genesis-account \
    qntm1faucet000000000000000000000000000000 \
    100000000000000uqntm

# Collect gentxs (all 3 validators stake 5M QNTM each)
for i in 0 1 2; do
  PUBKEY_VAR="V${i}_PUBKEY"
  docker run --rm \
    -v "qntm-validator-${i}-data:/home/qntm/.qntmd" \
    -v "${GENESIS_WORK}/config/gentx:/home/qntm/.qntmd/config/gentx" \
    "${IMAGE}" genesis gentx "validator-${i}" 5000000000000uqntm \
      --chain-id "${CHAIN_ID}" \
      --pubkey "${!PUBKEY_VAR}" \
      --moniker "validator-${i}"
done

docker run --rm \
  -v "${GENESIS_WORK}/config:/home/qntm/.qntmd/config" \
  "${IMAGE}" genesis collect-gentxs

GENESIS="${GENESIS_WORK}/config/genesis.json"
log "Genesis generated at: ${GENESIS}"

# ── 5. Distribute genesis to all validators ───────────────────────────────────
log "Distributing genesis.json..."
for i in 0 1 2; do
  docker run --rm \
    -v "qntm-validator-${i}-data:/home/qntm/.qntmd" \
    -v "${GENESIS}:/tmp/genesis.json:ro" \
    "${IMAGE}" sh -c "cp /tmp/genesis.json /home/qntm/.qntmd/config/genesis.json"
done

# ── 6. Collect node IDs and configure peers ───────────────────────────────────
log "Configuring persistent peers..."
V0_ID=$(docker run --rm -v qntm-validator-0-data:/home/qntm/.qntmd "${IMAGE}" tendermint show-node-id)
V1_ID=$(docker run --rm -v qntm-validator-1-data:/home/qntm/.qntmd "${IMAGE}" tendermint show-node-id)
V2_ID=$(docker run --rm -v qntm-validator-2-data:/home/qntm/.qntmd "${IMAGE}" tendermint show-node-id)

# In Docker network, containers reach each other by service name
PEERS="${V0_ID}@validator-0:26656,${V1_ID}@validator-1:26656,${V2_ID}@validator-2:26656"
log "Peers: ${PEERS}"

for i in 0 1 2; do
  docker run --rm \
    -v "qntm-validator-${i}-data:/home/qntm/.qntmd" \
    ubuntu:22.04 \
    sed -i "s/persistent_peers = \"\"/persistent_peers = \"${PEERS}\"/" \
      /home/qntm/.qntmd/config/config.toml
done

rm -rf "${GENESIS_WORK}"

log "=== Testnet initialized ==="
log "Start: docker compose -f ${COMPOSE_FILE} up -d"
log "RPC:   http://localhost:26657"
log "Logs:  docker compose -f ${COMPOSE_FILE} logs -f"
