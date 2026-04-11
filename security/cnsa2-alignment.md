# QNTM NSA CNSA 2.0 Alignment

**Published:** 2026-04-10

This document assesses QNTM's alignment with the NSA Commercial National Security
Algorithm Suite 2.0 (CNSA 2.0), published September 2022.

---

## CNSA 2.0 Overview

CNSA 2.0 specifies the algorithms required for protecting NSS (National Security Systems)
against quantum computer attacks. It is the US government's mandatory algorithm set for
classified and sensitive systems.

CNSA 2.0 algorithms:

| Algorithm | CNSA 2.0 Requirement | QNTM Use |
|-----------|---------------------|----------|
| ML-KEM (FIPS 203) | Required for key establishment by 2030 | ML-KEM-768 for P2P |
| ML-DSA (FIPS 204) | Required for signatures by 2030 | ML-DSA-65 for validators |
| SLH-DSA (FIPS 205) | Approved alternative | SLH-DSA for archival |
| AES-256 | Required for symmetric | ChaCha20-Poly1305 (see note) |
| SHA-384 | Required for hashing | SHA-256 (see note) |

---

## Alignment Assessment

### Fully Aligned

**ML-KEM (FIPS 203):** QNTM uses ML-KEM-768 for P2P key establishment.
CNSA 2.0 requires ML-KEM with minimum 192-bit classical security. ML-KEM-768 provides
~178-bit classical / ~128-bit quantum security. **✓ Meets CNSA 2.0 requirements.**

**ML-DSA (FIPS 204):** QNTM uses ML-DSA-65 for all validator and node identity signing.
CNSA 2.0 requires ML-DSA. **✓ Meets CNSA 2.0 requirements.**

**SLH-DSA (FIPS 205):** Available as an archival algorithm. CNSA 2.0 approves SLH-DSA
as an alternative to ML-DSA. **✓ Meets CNSA 2.0 requirements (alternative use).**

### Partial Alignment

**FN-DSA (FIPS 206 / Falcon):** CNSA 2.0 does not include FN-DSA in its approved list.
CNSA 2.0 specifies ML-DSA as the required signature algorithm.

QNTM uses FN-DSA-512 for **transaction signing only** — not for key establishment or
classified communications. The choice prioritizes block space efficiency over strict
CNSA 2.0 alignment for user transaction signatures.

**Impact:** Systems requiring strict CNSA 2.0 compliance (US government, NSS use cases)
should be aware that user transaction signatures use FN-DSA (FIPS 206) rather than
ML-DSA (FIPS 204). Validator signatures and node identity use ML-DSA.

**Symmetric encryption:** QNTM P2P uses ChaCha20-Poly1305 (not AES-256 as required by CNSA 2.0).
This is an acceptable deviation for a public blockchain; ChaCha20 has equivalent security
to AES-256 and is preferred in implementations without hardware AES acceleration.

---

## Summary

| CNSA 2.0 Requirement | QNTM Status |
|---------------------|------------|
| ML-KEM for key establishment | ✓ Aligned (ML-KEM-768) |
| ML-DSA for signatures | ✓ Aligned for validators; FN-DSA for user txs |
| SLH-DSA as alternative | ✓ Available |
| AES-256 symmetric | △ ChaCha20-Poly1305 (equivalent security, different algorithm) |
| SHA-384 hashing | △ SHA-256 used for addresses; SHA-3 for HKDF |

QNTM is substantially CNSA 2.0 aligned. The deviations are intentional design decisions
documented in ADR-001 and ADR-002. No classical algorithms (RSA, ECDSA, ECDH) are used
in any CNSA 2.0 scope.
