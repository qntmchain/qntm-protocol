#!/usr/bin/env bash
# setup-cometbft-fork.sh — Clone CometBFT and prepare the QNTM fork baseline
#
# Run once to set up the CometBFT fork in node/. The consensus/ module
# implements the ML-DSA key types; node/ contains the patched CometBFT source.
#
# Decision rationale (ADR-002):
#   DoraFactory PQC-Cosmos targets CometBFT v0.37 (2022) and is no longer maintained.
#   We fork from current CometBFT (v0.38+) directly, applying ML-DSA patches ourselves.
#   This gives us a clean, auditable diff and full control over the upgrade path.
#
# Usage:
#   bash consensus/scripts/setup-cometbft-fork.sh

set -euo pipefail

COMETBFT_VERSION="v0.38.6"
COMETBFT_REPO="https://github.com/cometbft/cometbft.git"
TARGET_DIR="$(git rev-parse --show-toplevel)/node/cometbft"

echo "==> Cloning CometBFT ${COMETBFT_VERSION} into ${TARGET_DIR}..."
if [ -d "${TARGET_DIR}" ]; then
  echo "  Already exists — skipping clone. Run 'git fetch' to update."
  exit 0
fi

git clone --depth 1 --branch "${COMETBFT_VERSION}" "${COMETBFT_REPO}" "${TARGET_DIR}"

echo "==> Setting up QNTM fork remote..."
cd "${TARGET_DIR}"
git remote rename origin upstream
# git remote add origin git@github.com:qntmchain/cometbft.git  # add when org is set up

echo "==> Running Ed25519 audit..."
bash "$(git rev-parse --show-toplevel)/consensus/scripts/audit-ed25519.sh" "${TARGET_DIR}"

echo ""
echo "CometBFT fork baseline ready at: ${TARGET_DIR}"
echo "Next steps:"
echo "  1. Review consensus/docs/ed25519-findings.md for all replacement targets"
echo "  2. Apply ML-DSA patches per consensus/docs/migration-guide.md"
echo "  3. Run: cd node && go build ./cmd/qntmd"
