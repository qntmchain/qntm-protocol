# BUNDLE OS-E — Node (Core Blockchain)
**Tasks:** OS-E-1 through OS-E-11 | **Started:** 2026-04-10 | **Started-At:** 2026-04-10T20:40:00
**Status:** in_progress | **Est:** 2880min | **Model:** sonnet

## Plan
- [ ] OS-E-1 — Initialize Go module in node/: go.mod, cmd/qntmd/ entry point (Size: S)
- [ ] OS-E-2 — FN-DSA (Falcon-512) for all user transaction signing (Size: L)
- [ ] OS-E-3 — ML-KEM (Kyber-768) for node-to-node TLS: replace ECDH in P2P (Size: M)
- [ ] OS-E-4 — Integrate Ethermint for EVM compatibility (Size: L)
- [ ] OS-E-5 — Configure genesis.json: chain ID, validator set, token params (Size: M)
- [ ] OS-E-6 — PQC-compatible address format: ML-DSA pubkey → bech32 qntm1... (Size: M)
- [ ] OS-E-7 — Mempool validation: reject non-PQC signatures (Size: S)
- [ ] OS-E-8 — Node integration tests: full transaction lifecycle (Size: M)
- [ ] OS-E-9 — Node setup guide (docs/guides/node-setup.md) (Size: M)
- [ ] OS-E-10 — Validator guide (docs/guides/validator-guide.md) (Size: M)
- [ ] OS-E-11 — README for node/ (Size: M)

## Execution Log

## Files Changed

## Blockers — (none)

## Decisions
- OS-E-4 Ethermint: Ethermint is the standard EVM runtime for Cosmos SDK chains.
  It is imported as a module dependency, not forked. The PQC signature changes are
  at the Cosmos SDK / CometBFT layer; Ethermint's EVM execution is signature-agnostic.
- bech32 address prefix: "qntm" (qntm1...). Derived from ML-DSA-65 public key hash
  using the same tmhash.SumTruncated as CometBFT, then bech32-encoded.
- Mempool validation: AnteHandler checks signature scheme type. Transactions with
  non-FN-DSA signatures are rejected before entering the mempool.
