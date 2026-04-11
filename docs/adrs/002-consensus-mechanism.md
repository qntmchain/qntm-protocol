# ADR-002: Consensus Mechanism

**Status:** Accepted
**Date:** 2026-04-10

---

## Context

QNTM needs a consensus mechanism that: (a) is BFT (Byzantine Fault Tolerant), (b) supports
replacing Ed25519 with ML-DSA-65, and (c) is compatible with Cosmos SDK and Ethermint.

## Decision

**Fork CometBFT v0.38 and replace Ed25519 with ML-DSA-65.**

CometBFT is the consensus engine for the Cosmos ecosystem. It implements Tendermint BFT
(2/3+ honest validators required, deterministic finality, ~1-5 second block time).

The QNTM fork replaces:
- `crypto/ed25519/` package → `consensus/validator/` (ML-DSA-65 keys)
- P2P node identity keys → ML-DSA-65 (see ADR-004)
- P2P session key exchange → ML-KEM-768 (replaces X25519 DH in SecretConnection)

**Why CometBFT over alternatives?**

| Alternative | Rejected because |
|-------------|-----------------|
| Ethereum's PoS (Gasper) | No finality guarantees; fork choice rule incompatible with BFT |
| HotStuff / DiemBFT | No production Cosmos SDK integration |
| Snowflake/Avalanche | Probabilistic finality; not suitable for DeFi (settlement risk) |
| Narwhal+Tusk | High-throughput but complex; no Cosmos SDK ecosystem |
| DoraFactory PQC-Cosmos | Targets CometBFT v0.37 (2022); unmaintained |

CometBFT v0.38 provides: deterministic finality, proven BFT security, Cosmos SDK integration,
Ethermint compatibility, and an active upstream maintainer (Informal Systems).

**Why fork instead of upstream patch?**

CometBFT's roadmap does not include PQC key type support. The changes required (replacing the
`crypto.PrivKey` and `crypto.PubKey` interface implementations) are self-contained and can be
maintained as a thin fork. Upstream divergence risk is low for these specific files.

## Consequences

- Validators must generate ML-DSA-65 keys (larger than Ed25519 — 1952-byte public key vs 32 bytes)
- Validator set serialisation in genesis.json uses `tendermint/PubKeyMLDSA65` amino type
- Existing CometBFT-compatible tooling (block explorers, monitoring) needs ML-DSA key type support
- Block headers contain ML-DSA-65 validator signatures (each ~3309 bytes vs 64 bytes for Ed25519)
- At 100 validators, commit signatures per block = ~330 KB (vs ~6.4 KB for Ed25519)
