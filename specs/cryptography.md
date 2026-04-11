# QNTM Cryptography Specification

**Version:** 0.1.0-testnet
**Last updated:** 2026-04-10

This document specifies the post-quantum cryptographic algorithms used by QNTM,
their parameters, FIPS references, and key/signature sizes.

---

## Algorithm Registry

All algorithms are NIST-final. Pre-standard algorithms are not used at any layer.

| ID | FIPS | Algorithm | Security Level | Use in QNTM |
|----|------|-----------|----------------|-------------|
| ML-DSA-65 | FIPS 204 | Module-Lattice-Based Digital Signature | NIST Cat. 3 | Validator signing, node identity |
| FN-DSA-512 | FIPS 206 | FFT over NTRU-based Digital Signature | NIST Cat. 1 | Transaction signing |
| ML-KEM-768 | FIPS 203 | Module-Lattice-Based Key Encapsulation | NIST Cat. 3 | P2P session keys |
| SLH-DSA-SHA2-256s | FIPS 205 | Stateless Hash-Based Digital Signature | NIST Cat. 5 | Archival signing |

---

## ML-DSA-65 (FIPS 204)

**Algorithm:** Module-Lattice Digital Signature (formerly CRYSTALS-Dilithium3)
**Standard:** NIST FIPS 204 (finalized August 2024)
**Security:** NIST Category 3 — estimated ~128-bit quantum security

### Key Sizes

| Parameter | Size |
|-----------|------|
| Public key | 1952 bytes |
| Private key | 4032 bytes |
| Signature (max) | 3309 bytes |

### Security Assumptions

Based on the hardness of Module Learning With Errors (MLWE) and Module Short Integer
Solution (MSIS) problems over module lattices. No known polynomial-time quantum algorithm
breaks MLWE or MSIS.

### Implementation

liboqs algorithm string: `"ML-DSA-65"`
Alternative (legacy): `"Dilithium3"`

### Signing Properties

- **Deterministic:** same (key, message) pair always produces the same signature
- **Strong EUF-CMA secure** (existential unforgeability under chosen-message attack)
- Not strongly randomized — no per-signature randomness

---

## FN-DSA-512 (FIPS 206)

**Algorithm:** FFT over NTRU-based Digital Signature (formerly Falcon-512)
**Standard:** NIST FIPS 206 (finalized August 2024)
**Security:** NIST Category 1 — estimated ~128-bit quantum security

### Key Sizes

| Parameter | Size |
|-----------|------|
| Public key | 897 bytes |
| Private key | 1281 bytes |
| Signature (max) | 666 bytes |

### Security Assumptions

Based on the hardness of the Short Integer Solution (SIS) problem over NTRU lattices,
and the hardness of the NTRU problem (finding the short polynomial basis of an NTRU lattice).

### Implementation

liboqs algorithm string: `"Falcon-512"`

### Signing Properties

- **Randomized:** different signatures for the same (key, message) pair
- Gaussian sampling-based compression produces variable-length signatures
- Constant-time implementation in liboqs (timing side-channel resistant)

---

## ML-KEM-768 (FIPS 203)

**Algorithm:** Module-Lattice Key Encapsulation Mechanism (formerly CRYSTALS-Kyber768)
**Standard:** NIST FIPS 203 (finalized August 2024)
**Security:** NIST Category 3 — estimated ~128-bit quantum security

### Key Sizes

| Parameter | Size |
|-----------|------|
| Public key (encapsulation key) | 1184 bytes |
| Private key (decapsulation key) | 2400 bytes |
| Ciphertext | 1088 bytes |
| Shared secret | 32 bytes |

### Security Assumptions

Based on the hardness of Module Learning With Errors (MLWE). IND-CCA2 secure in the
random oracle model.

### Usage in QNTM P2P

Replaces the X25519 Diffie-Hellman in CometBFT's SecretConnection (p2p/conn/secret_connection.go).

Protocol:
1. Initiator generates ephemeral ML-KEM-768 keypair, sends public key (1184 bytes)
2. Responder encapsulates shared secret → sends ciphertext (1088 bytes)
3. Initiator decapsulates → both have 32-byte shared secret
4. Session keys derived: HKDF-SHA3-256(sharedSecret, nonce, "qntm-p2p-v1")

### Implicit Rejection

ML-KEM uses implicit rejection: decapsulating an invalid ciphertext returns a
pseudorandom value rather than an error. This prevents timing-based ciphertext
validity oracles.

---

## SLH-DSA-SHA2-256s (FIPS 205)

**Algorithm:** SPHINCS+ stateless hash-based signature (SHA2-256s parameter set)
**Standard:** NIST FIPS 205 (finalized August 2024)
**Security:** NIST Category 5 — estimated ~256-bit quantum security

### Key Sizes

| Parameter | Size |
|-----------|------|
| Public key | 64 bytes |
| Private key | 128 bytes |
| Signature | 29,792 bytes (~29 KB) |

### Security Assumptions

Based solely on the second-preimage resistance of SHA-256. No lattice assumptions.
If SHA-256 is not broken, SLH-DSA is not broken.

### Usage in QNTM

- Long-term archival signing only (not in the transaction hot path)
- Protocol governance record signing
- Emergency fallback if lattice-based algorithms are compromised

### Signing Properties

- **Stateless** (unlike XMSS/LMS which are stateful)
- Large signatures (~29 KB) — not suitable for high-frequency use
- Slow signing (~100ms on modern hardware for SHA2-256s)
- Fast verification (~1ms)

---

## Address Derivation

QNTM account addresses are derived from ML-DSA-65 public keys:

```
address = bech32("qntm", SHA-256(ml_dsa_65_pubkey)[:20])
```

The 20-byte address space provides 160-bit collision resistance — sufficient for account
address uniqueness. Note: the address does not embed the full public key; the public key
must be separately registered on-chain before the account can transact.

See ADR-004 for full rationale.

---

## Implementation Notes

All PQC implementations use [liboqs](https://github.com/open-quantum-safe/liboqs) v0.10+
via the [liboqs-go](https://github.com/open-quantum-safe/liboqs-go) CGO wrapper.

liboqs is the Open Quantum Safe project's reference implementation library, maintained by
the University of Waterloo. All implementations match the NIST KAT test vectors.

Timing side-channel resistance: all algorithm implementations in liboqs use constant-time
arithmetic. QNTM's verification wrappers additionally use `crypto/subtle.ConstantTimeCompare`
for all result comparisons. See `crypto/internal/subtle/compare.go`.
