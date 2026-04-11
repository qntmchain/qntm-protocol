# BUNDLE OS-C — PQC Crypto Library Wrappers
**Tasks:** OS-C-1 through OS-C-10 | **Started:** 2026-04-10 | **Started-At:** 2026-04-10T18:10:00
**Status:** in_progress | **Est:** 960min | **Model:** sonnet

## Plan
- [ ] OS-C-1 — Initialize Go module in crypto/ (Size: XS)
- [ ] OS-C-2 — Integrate oqs-go, pin to audited release SHA (Size: S)
- [ ] OS-C-3 — ML-DSA (FIPS 204 / Dilithium3): KeyGen, Sign, Verify + NIST KAT (Size: M)
- [ ] OS-C-4 — FN-DSA (FIPS 206 / Falcon-512): KeyGen, Sign, Verify + NIST KAT (Size: M)
- [ ] OS-C-5 — ML-KEM (FIPS 203 / Kyber-768): KeyGen, Encapsulate, Decapsulate + NIST KAT (Size: M)
- [ ] OS-C-6 — SLH-DSA (FIPS 205 / SPHINCS+): KeyGen, Sign, Verify (Size: M)
- [ ] OS-C-7 — NIST KAT validation suite: load KAT files, assert outputs match (Size: M)
- [ ] OS-C-8 — Benchmark suite: keygen/sign/verify latency for all algorithms (Size: S)
- [ ] OS-C-9 — README for crypto/ (Size: S)
- [ ] OS-C-10 — Timing side-channel audit: constant-time comparison throughout (Size: M)

## Execution Log

## Files Changed

## Blockers — (none)

## Decisions
- oqs-go wraps liboqs (C library via CGO). CI (GitHub Actions, Linux) installs liboqs-dev
  via apt. Local dev on Windows requires manual liboqs build — documented in README.
- NIST KAT vectors: vendored as minimal test fixtures in crypto/testdata/kat/. Full NIST
  KAT files are large; we vendor only enough vectors per algorithm to validate correctness
  (first 5 KAT entries per parameter set).
- crypto/subtle.ConstantTimeCompare used for all signature verification comparisons.
  oqs-go Verify() returns bool — we do not branch on intermediate key material.
- Algorithm naming follows FIPS designations (ML-DSA, FN-DSA, ML-KEM, SLH-DSA), not
  CRYSTALS/Falcon/Kyber marketing names — consistent with project conventions.
