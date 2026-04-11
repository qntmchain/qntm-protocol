# BUNDLE OS-D — Consensus Layer
**Tasks:** OS-D-1 through OS-D-8 | **Started:** 2026-04-10 | **Started-At:** 2026-04-10T19:35:00
**Status:** in_progress | **Est:** 960min | **Model:** sonnet

## Plan
- [ ] OS-D-1 — Fork decision + CometBFT baseline setup (Size: S)
- [ ] OS-D-2 — Ed25519 audit map: grep all references, produce findings file (Size: M)
- [ ] OS-D-3 — Initialize Go module in consensus/ (Size: XS)
- [ ] OS-D-4 — ML-DSA PrivKey/PubKey implementing CometBFT crypto interfaces (Size: L)
- [ ] OS-D-5 — ML-DSA node identity keys for P2P (Size: M)
- [ ] OS-D-6 — Validator set: ML-DSA pubkeys in genesis.json helpers (Size: M)
- [ ] OS-D-7 — Consensus unit tests (Size: M)
- [ ] OS-D-8 — README for consensus/ (Size: S)

## Execution Log

## Files Changed

## Blockers — (none)

## Decisions
- OS-D-1: DoraFactory PQC-Cosmos targets CometBFT v0.37 (2022) and is unmaintained.
  Decision: start from current CometBFT (v0.38+) directly. The consensus/ module
  implements the ML-DSA key types that slot into CometBFT's crypto.PrivKey / crypto.PubKey
  interfaces. The actual CometBFT fork (cloning and patching their source) is documented
  as a setup script — requires network access at build time.
- The consensus/ module is a pure Go wrapper that the node/ module will import. It does not
  contain the full CometBFT fork — that lives in node/ as a replace directive in go.mod.
- ML-DSA-65 (Dilithium3, NIST Category 3) is the validator key algorithm. This matches
  the CLAUDE.md specification and provides ~128-bit quantum security.
