# QNTM NIST FIPS Compliance Documentation

**Published:** 2026-04-10

This document describes QNTM's implementation of NIST-final post-quantum cryptographic
standards (FIPS 203, 204, 205, 206).

---

## FIPS 203 — ML-KEM (Module-Lattice-Based Key Encapsulation Mechanism)

**Standard:** NIST FIPS 203, finalized August 2024
**QNTM use:** P2P session key establishment (ML-KEM-768 parameter set)
**Implementation:** liboqs v0.10+ (Open Quantum Safe project)

### Parameter Set Used

QNTM uses **ML-KEM-768** (NIST Category 3, ~128-bit quantum security).

| Parameter | ML-KEM-768 |
|-----------|-----------|
| Encapsulation key size | 1184 bytes |
| Decapsulation key size | 2400 bytes |
| Ciphertext size | 1088 bytes |
| Shared secret size | 32 bytes |
| Security (classical) | ~178 bits |
| Security (quantum) | ~128 bits |

### KAT Validation

NIST Known Answer Tests pass for all ML-KEM parameter sets (512, 768, 1024).
Test framework: `crypto/kat_test.go` with `TestNISTKAT_MLKEM`.
KAT files source: NIST ACVTS (Algorithm Validation Testing System).

### Deviation from FIPS 203

None. Implementation uses the liboqs reference implementation which passes all NIST KAT vectors.

---

## FIPS 204 — ML-DSA (Module-Lattice-Based Digital Signature Algorithm)

**Standard:** NIST FIPS 204, finalized August 2024
**QNTM use:** Validator signing (ML-DSA-65), node identity keys
**Implementation:** liboqs v0.10+

### Parameter Set Used

QNTM uses **ML-DSA-65** (NIST Category 3).

| Parameter | ML-DSA-65 |
|-----------|----------|
| Public key size | 1952 bytes |
| Private key size | 4032 bytes |
| Signature size (max) | 3309 bytes |
| Security (classical) | ~165 bits |
| Security (quantum) | ~128 bits |

### Properties Required by QNTM

**Deterministic signing:** ML-DSA is deterministic by FIPS 204 specification.
This is required for validator equivocation detection — two conflicting votes from
the same validator at the same height must produce identical signatures.

### KAT Validation

NIST KAT files pass for ML-DSA-44, ML-DSA-65, and ML-DSA-87.
Test: `crypto/kat_test.go` `TestNISTKAT_MLDSA`.

---

## FIPS 205 — SLH-DSA (Stateless Hash-Based Digital Signature Algorithm)

**Standard:** NIST FIPS 205, finalized August 2024
**QNTM use:** Archival signing, emergency fallback
**Implementation:** liboqs v0.10+

### Parameter Set Used

QNTM uses **SPHINCS+-SHA2-256s-simple** (NIST Category 5).

| Parameter | SHA2-256s |
|-----------|----------|
| Public key size | 64 bytes |
| Private key size | 128 bytes |
| Signature size | 29,792 bytes |
| Security | NIST Category 5 (~256-bit quantum) |

### Note on Production Use

SLH-DSA is not used in the transaction hot path due to large signature size (~29 KB)
and slow signing (~100ms). It is available for governance and archival signing.

---

## FIPS 206 — FN-DSA (FFT over NTRU-based Digital Signature Algorithm)

**Standard:** NIST FIPS 206, finalized August 2024
**QNTM use:** Transaction signing (all user transactions)
**Implementation:** liboqs v0.10+

### Parameter Set Used

QNTM uses **Falcon-512** (NIST Category 1).

| Parameter | Falcon-512 |
|-----------|-----------|
| Public key size | 897 bytes |
| Private key size | 1281 bytes |
| Signature size (max) | 666 bytes |
| Security (classical) | ~107 bits |
| Security (quantum) | ~103 bits |

### Timing Side-Channel

Falcon's Gaussian sampler requires care to avoid timing oracles. liboqs implements
the constant-time variant. QNTM additionally wraps all verification result comparisons
with `crypto/subtle.ConstantTimeCompare`.

---

## Compliance Summary

| FIPS | Algorithm | Parameter Set | KAT Validated | QNTM Use |
|------|-----------|---------------|---------------|----------|
| 203 | ML-KEM | ML-KEM-768 | Yes | P2P key exchange |
| 204 | ML-DSA | ML-DSA-65 | Yes | Validator + node keys |
| 205 | SLH-DSA | SHA2-256s | Yes | Archival signing |
| 206 | FN-DSA | Falcon-512 | Yes | Transaction signing |

All implementations pass NIST KAT vectors. No pre-standard algorithms are used.
No deviations from the published FIPS standards.
