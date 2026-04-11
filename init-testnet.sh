#!/usr/bin/env bash
# init-testnet.sh — Initialize a 3-validator QNTM testnet using Docker
#
# Uses Cosmos SDK genesis commands (init, add-genesis-account, gentx, collect-gentxs).
#
# Usage:
#   bash init-testnet.sh
#
# After this:
#   docker compose up -d

set -euo pipefail

CHAIN_ID="${CHAIN_ID:-qntm-testnet-1}"
COMPOSE_FILE="$(dirname "$0")/docker-compose.yml"
IMAGE="qntm/node:latest"
STAKE="5000000000000${BOND_DENOM:-uqntm}"
FAUCET_AMOUNT="100000000000000${BOND_DENOM:-uqntm}"

log() { echo "[$(date -u +%H:%M:%S)] $*"; }

# ── Security notice ───────────────────────────────────────────────────────────
# This script uses --keyring-backend test which stores private keys as plaintext
# JSON files in the data volume. This is acceptable for testnet bootstrapping.
#
# NEVER use --keyring-backend test in production. For production deployments:
#   - Use --keyring-backend file with an encrypted password from a secrets manager
#   - Or use an HSM / cloud KMS-backed keyring
# ─────────────────────────────────────────────────────────────────────────────

# ── 1. Build the node image ───────────────────────────────────────────────────
log "Building node image..."
docker compose -f "${COMPOSE_FILE}" build validator-0

# ── 2. Initialize each validator ─────────────────────────────────────────────
for i in 0 1 2; do
  VOL="qntm-validator-${i}-data"

  # Fix volume ownership (new volumes are root-owned, node runs as qntm/1000)
  docker run --rm --user root --entrypoint chown \
    -v "${VOL}:/home/nonroot/.qntmd" "${IMAGE}" -R 65532:65532 /home/nonroot/.qntmd

  log "Initializing validator-${i}..."
  docker run --rm -v "${VOL}:/home/nonroot/.qntmd" \
    "${IMAGE}" init "validator-${i}" --chain-id "${CHAIN_ID}"
done

# ── 3. Use validator-0 as the genesis coordinator ────────────────────────────
log "Setting up genesis on validator-0..."

# Add a genesis account for validator-0 with staking tokens
docker run --rm -v "qntm-validator-0-data:/home/nonroot/.qntmd" \
  --entrypoint sh "${IMAGE}" -c "
    qntmd keys add validator-0-key --keyring-backend test --home /home/nonroot/.qntmd 2>&1 | tail -1
  "

V0_ADDR=$(docker run --rm -v "qntm-validator-0-data:/home/nonroot/.qntmd" \
  --entrypoint sh "${IMAGE}" -c "
    qntmd keys show validator-0-key -a --keyring-backend test --home /home/nonroot/.qntmd
  ")
log "  validator-0 address: ${V0_ADDR}"

# Set the bond denom to uqntm (default is 'stake')
docker run --rm --entrypoint sh \
  -v "qntm-validator-0-data:/home/nonroot/.qntmd" \
  "${IMAGE}" -c "
    GENESIS=/home/nonroot/.qntmd/config/genesis.json
    cat \$GENESIS | jq '.app_state.staking.params.bond_denom = \"uqntm\" | .app_state.mint.params.mint_denom = \"uqntm\" | .app_state.gov.params.min_deposit[0].denom = \"uqntm\"' > \$GENESIS.tmp && mv \$GENESIS.tmp \$GENESIS
  "

# Add genesis accounts with balances
docker run --rm -v "qntm-validator-0-data:/home/nonroot/.qntmd" \
  --entrypoint sh "${IMAGE}" -c "
    qntmd genesis add-genesis-account ${V0_ADDR} ${STAKE},${FAUCET_AMOUNT} --home /home/nonroot/.qntmd
  " 2>/dev/null || {
  # Fallback: use the add-genesis-account subcommand directly
  docker run --rm -v "qntm-validator-0-data:/home/nonroot/.qntmd" \
    --entrypoint sh "${IMAGE}" -c "
      qntmd add-genesis-account ${V0_ADDR} ${STAKE} --home /home/nonroot/.qntmd
    "
}

# Create gentx for validator-0
docker run --rm -v "qntm-validator-0-data:/home/nonroot/.qntmd" \
  --entrypoint sh "${IMAGE}" -c "
    qntmd genesis gentx validator-0-key ${STAKE} \
      --chain-id ${CHAIN_ID} \
      --moniker validator-0 \
      --keyring-backend test \
      --home /home/nonroot/.qntmd
  " 2>/dev/null || {
  docker run --rm -v "qntm-validator-0-data:/home/nonroot/.qntmd" \
    --entrypoint sh "${IMAGE}" -c "
      qntmd gentx validator-0-key ${STAKE} \
        --chain-id ${CHAIN_ID} \
        --moniker validator-0 \
        --keyring-backend test \
        --home /home/nonroot/.qntmd
    "
}

# Collect gentxs
docker run --rm -v "qntm-validator-0-data:/home/nonroot/.qntmd" \
  --entrypoint sh "${IMAGE}" -c "
    qntmd genesis collect-gentxs --home /home/nonroot/.qntmd 2>/dev/null || \
    qntmd collect-gentxs --home /home/nonroot/.qntmd
  "

# ── 3b. Create faucet key and fund it ─────────────────────────────────────────
log "Setting up faucet account..."

# Create faucet volume and fix ownership
docker run --rm --user root --entrypoint chown \
  -v "qntm-faucet-data:/home/nonroot/.qntmd" "${IMAGE}" -R 65532:65532 /home/nonroot/.qntmd

# Initialize faucet home directory (just for keyring, not a full node)
docker run --rm -v "qntm-faucet-data:/home/nonroot/.qntmd" \
  "${IMAGE}" init faucet --chain-id "${CHAIN_ID}" 2>/dev/null || true

# Create faucet key
docker run --rm -v "qntm-faucet-data:/home/nonroot/.qntmd" \
  --entrypoint sh "${IMAGE}" -c "
    qntmd keys add faucet-key --keyring-backend test --home /home/nonroot/.qntmd 2>&1 | tail -1
  "

FAUCET_ADDR=$(docker run --rm -v "qntm-faucet-data:/home/nonroot/.qntmd" \
  --entrypoint sh "${IMAGE}" -c "
    qntmd keys show faucet-key -a --keyring-backend test --home /home/nonroot/.qntmd
  ")
log "  faucet address: ${FAUCET_ADDR}"

# Fund the faucet account in genesis (on validator-0's genesis)
docker run --rm -v "qntm-validator-0-data:/home/nonroot/.qntmd" \
  --entrypoint sh "${IMAGE}" -c "
    qntmd add-genesis-account ${FAUCET_ADDR} ${FAUCET_AMOUNT} --home /home/nonroot/.qntmd
  "

# Validate genesis
docker run --rm -v "qntm-validator-0-data:/home/nonroot/.qntmd" \
  --entrypoint sh "${IMAGE}" -c "
    qntmd genesis validate-genesis --home /home/nonroot/.qntmd 2>/dev/null || \
    qntmd validate-genesis --home /home/nonroot/.qntmd
  "

log "Genesis validated."

# ── 4. Distribute genesis to other validators ─────────────────────────────────
log "Distributing genesis.json..."

# Read genesis from validator-0
GENESIS_FILE=$(mktemp)
docker run --rm --entrypoint cat \
  -v "qntm-validator-0-data:/home/nonroot/.qntmd" \
  "${IMAGE}" /home/nonroot/.qntmd/config/genesis.json > "$GENESIS_FILE"

for i in 1 2; do
  docker run --rm --entrypoint cp \
    -v "qntm-validator-${i}-data:/home/nonroot/.qntmd" \
    -v "${GENESIS_FILE}:/tmp/genesis.json:ro" \
    "${IMAGE}" /tmp/genesis.json /home/nonroot/.qntmd/config/genesis.json
done

# Also copy genesis to faucet (needed for qntmd tx commands)
docker run --rm --entrypoint cp \
  -v "qntm-faucet-data:/home/nonroot/.qntmd" \
  -v "${GENESIS_FILE}:/tmp/genesis.json:ro" \
  "${IMAGE}" /tmp/genesis.json /home/nonroot/.qntmd/config/genesis.json

rm -f "$GENESIS_FILE"

# ── 5. Configure persistent peers ────────────────────────────────────────────
log "Configuring persistent peers..."

read_node_id() {
  docker run --rm \
    -v "qntm-validator-${1}-data:/home/nonroot/.qntmd" \
    "${IMAGE}" tendermint show-node-id 2>/dev/null || \
  docker run --rm --entrypoint sh \
    -v "qntm-validator-${1}-data:/home/nonroot/.qntmd" \
    "${IMAGE}" -c "cat /home/nonroot/.qntmd/config/node_key.json | jq -r '.id // empty'"
}

V0_ID=$(read_node_id 0)
V1_ID=$(read_node_id 1)
V2_ID=$(read_node_id 2)

PEERS="${V0_ID}@validator-0:26656,${V1_ID}@validator-1:26656,${V2_ID}@validator-2:26656"
log "Peers: ${PEERS}"

for i in 0 1 2; do
  docker run --rm --entrypoint sed \
    -v "qntm-validator-${i}-data:/home/nonroot/.qntmd" \
    "${IMAGE}" -i \
    -e "s|persistent_peers = \"\"|persistent_peers = \"${PEERS}\"|" \
    -e 's|laddr = "tcp://127.0.0.1:26657"|laddr = "tcp://0.0.0.0:26657"|' \
    -e 's|addr_book_strict = true|addr_book_strict = false|' \
    -e 's|allow_duplicate_ip = false|allow_duplicate_ip = true|' \
    /home/nonroot/.qntmd/config/config.toml

  # Create app.toml to disable IAVL FastNode (fixes state query errors)
  # and enable gRPC. The Cosmos SDK creates app.toml on first start, but
  # we need to pre-configure it.
  docker run --rm --entrypoint sh \
    -v "qntm-validator-${i}-data:/home/nonroot/.qntmd" \
    "${IMAGE}" -c "
      # Do a quick start+stop to generate app.toml with defaults
      timeout 3 qntmd start --home /home/nonroot/.qntmd --minimum-gas-prices 0uqntm 2>/dev/null || true
    "
  docker run --rm --entrypoint sed \
    -v "qntm-validator-${i}-data:/home/nonroot/.qntmd" \
    "${IMAGE}" -i \
    -e 's|iavl-disable-fastnode = false|iavl-disable-fastnode = true|' \
    -e 's|address = "localhost:9090"|address = "0.0.0.0:9090"|' \
    -e 's|address = "tcp://localhost:1317"|address = "tcp://0.0.0.0:1317"|' \
    /home/nonroot/.qntmd/config/app.toml
done

log "=== Testnet initialized ==="
log "Start: docker compose -f ${COMPOSE_FILE} up -d"
log "RPC:   http://localhost:26657"
log "Logs:  docker compose -f ${COMPOSE_FILE} logs -f"
