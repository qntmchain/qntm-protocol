#!/usr/bin/env bash
# build-wasm.sh — Build the custom QNTM liboqs WASM module and copy artifacts
#                 into wallet/typescript/src/wasm/.
#
# Requires: Docker (with BuildKit enabled)
#
# Usage:
#   bash wallet/typescript/scripts/build-wasm.sh
#
# The build takes ~10-15 minutes on first run (compiling liboqs with Emscripten).
# Subsequent runs reuse Docker layer cache and complete in seconds.
#
# Output:
#   wallet/typescript/src/wasm/qntm-keygen.js
#   wallet/typescript/src/wasm/qntm-keygen.wasm

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/../../.." && pwd)"
OUT_DIR="${REPO_ROOT}/wallet/typescript/src/wasm"
IMAGE="qntm/wasm-artifacts:latest"
CONTAINER="qntm-wasm-tmp-$$"

log() { echo "[build-wasm] $*"; }

# ── Build ─────────────────────────────────────────────────────────────────────
log "Building WASM module (this may take a while on first run)..."
DOCKER_BUILDKIT=1 docker build \
    -f "${REPO_ROOT}/Dockerfile.wasm-build" \
    --target artifacts \
    -t "${IMAGE}" \
    "${REPO_ROOT}"

# ── Extract artifacts ─────────────────────────────────────────────────────────
# Use docker create + docker cp — works on distroless images (no shell needed).
log "Extracting artifacts to ${OUT_DIR}..."
docker create --name "${CONTAINER}" "${IMAGE}" > /dev/null

cleanup() { docker rm -f "${CONTAINER}" > /dev/null 2>&1 || true; }
trap cleanup EXIT

docker cp "${CONTAINER}:/wasm/qntm-keygen.js"   "${OUT_DIR}/qntm-keygen.js"
docker cp "${CONTAINER}:/wasm/qntm-keygen.wasm" "${OUT_DIR}/qntm-keygen.wasm"

log "Done."
log "  ${OUT_DIR}/qntm-keygen.js"
log "  ${OUT_DIR}/qntm-keygen.wasm"
log ""
log "Commit these files to the repo. They are reproducible from Dockerfile.wasm-build"
log "and the liboqs tag pinned in that Dockerfile."
