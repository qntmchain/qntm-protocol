# ADR-001: PQC Algorithm Selection

**Status:** Accepted
**Date:** 2026-04-10
**Author:** qntmchain.ai

---

## Context

QNTM is a blockchain designed to be secure against quantum computers. Every security-critical
operation — transaction signing, validator consensus, and node-to-node encryption — must use
post-quantum cryptography. The question is: which algorithms?

NIST completed its Post-Quantum Cryptography standardization in August 2024, publishing four
final standards: FIPS 203, 204, 205, and 206. Before this, only draft algorithms existed.

## Decision

**Use only NIST-final PQC algorithms. No pre-standard algorithms. No exceptions.**

The specific choices:

| Operation | Algorithm | FIPS | Rationale |
|-----------|-----------|------|-----------|
| Transaction signing | FN-DSA-512 (Falcon-512) | 206 | Smallest signatures (~666B) — critical for block space |
| Validator signing | ML-DSA-65 (Dilithium3) | 204 | Deterministic — required for equivocation detection |
| P2P key exchange | ML-KEM-768 (Kyber768) | 203 | Only NIST KEM finalist; well-studied |
| Archival signing | SLH-DSA-SHA2-256s (SPHINCS+) | 205 | Hash-based — no lattice assumptions; diversity hedge |

### Why NIST-final only?

Pre-standard algorithms carry regulatory risk, patent risk, and implementation risk.
A blockchain that ships with draft-standard PQC will need a painful migration when those
algorithms are superseded or broken. Starting with final standards eliminates this.

The April 2022 NIST Round 3 report stated: "NIST does not plan to standardize NTRU, NTRU Prime,
or any other Round 3 alternate KEM." Using non-NIST-standardized algorithms would disqualify
QNTM from FIPS 140-3 compliance — a requirement for institutional and government adoption.

### Why FN-DSA for transactions, not ML-DSA?

Signature size directly impacts block throughput. At 1,000 tx/block:
- FN-DSA-512: ~666 bytes/sig → ~666 KB/block in signatures
- ML-DSA-65: ~3,309 bytes/sig → ~3.3 MB/block in signatures

The 5x size difference becomes ~1.75 MB/block overhead at scale. FN-DSA is the only
NIST-final signature algorithm with compact signatures.

Trade-off accepted: FN-DSA signing is randomised (acceptable for transactions).
ML-DSA is deterministic (required for validators — a validator signing two different
blocks at the same height with the same key must be detectable from the signatures alone).

### Why ML-DSA for validators, not FN-DSA?

Validator equivocation detection requires deterministic signing. If a validator signs
two conflicting votes at the same height and round with the same private key, both
signatures must be verifiable — and they must be distinguishable from each other only
by the message content, not by randomness in the signature algorithm.

ML-DSA is deterministic by specification (FIPS 204 §3). FN-DSA uses randomness.

### Why SLH-DSA for archival?

SLH-DSA (SPHINCS+) is the only NIST-final algorithm whose security depends **only** on
hash function properties — not on lattice assumptions. If lattice-based cryptography is
ever broken (unexpected mathematical breakthrough), SLH-DSA remains secure as long as
SHA-256/SHA-3 is not broken.

QNTM uses SLH-DSA as a diversity hedge for:
- Long-term archival signing (protocol governance, protocol specification)
- Emergency fallback key type (not in the hot path — signing is ~100x slower)

## Consequences

- All validator keys are ML-DSA-65 (1952-byte public keys, 4032-byte private keys)
- All transaction signatures are FN-DSA-512 (≤666 bytes — variable length)
- Block and bandwidth requirements are higher than classical chains (~3-10x for signatures)
- No secp256k1, Ed25519, or X25519 anywhere in the security-critical path
- Implementations must use liboqs (NIST reference implementation wrapper) until audited standalone implementations exist

## Alternatives Considered

**CRYSTALS-Kyber (pre-standard):** Rejected — draft standard only until August 2024.
**BIKE / HQC / Classic McEliece:** NIST alternates, not selected for standardization.
**secp256k1 + PQC hybrid:** Rejected — dual-algorithm schemes double implementation surface and audit cost.
**Picnic:** NIST Round 3 alternate, not standardized.
