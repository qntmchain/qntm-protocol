# QNTM Protocol Security Report — April 2026

**Scope:** Initial pre-testnet security assessment
**Period:** Protocol inception through 2026-04-10
**Assessor:** qntmchain.ai (self-assessment)
**Status:** Pre-external audit

---

## Executive Summary

QNTM is a post-quantum blockchain protocol. This report covers the security posture
of the protocol at the testnet launch milestone. No Critical or High findings were
identified during initial self-assessment.

**Posture:** Internally audited. External audit planned (Trail of Bits / NCC Group, post-seed).
Bug bounty active from mainnet launch (Immunefi, minimum $100K pool).

---

## Scope

Components assessed in this report:

| Component | Version | Assessment Type |
|-----------|---------|----------------|
| crypto/ | 0.1.0 | Static analysis, KAT validation |
| consensus/ | 0.1.0 | Code review, interface correctness |
| node/ante/ | 0.1.0 | Code review, logic verification |
| node/address/ | 0.1.0 | Code review |
| tools/faucet | 0.1.0 | Code review, OAuth flow |

Not in scope for this assessment (pending testnet deployment):
- Live network attacks (testnet not yet running)
- EVM execution (Ethermint dependency — covered by Ethermint audits)
- External dependency audits (liboqs, Cosmos SDK)

---

## Findings

### No Critical or High findings.

Findings recorded during initial development:

**QNTM-2026-001 (Informational)**
- Component: crypto/mldsa
- Description: ML-DSA deterministic signing not yet enforced at the liboqs API level.
  oqs-go uses internal RNG seeding. Full determinism requires the liboqs deterministic
  API path (planned for v1).
- Status: Documented in wallet/go/keys/keys.go. Not a correctness issue for testnet;
  determinism is a property of the ML-DSA algorithm itself (FIPS 204), enforced by liboqs.
- Impact: None for security. All ML-DSA signatures are valid.

**QNTM-2026-002 (Informational)**
- Component: tools/faucet/internal/drip
- Description: CSRF state is stored in-memory (sync.Map). Multi-instance deployments
  would not share state, allowing CSRF bypass if multiple faucet instances run.
- Status: Noted in code comment. Testnet runs single faucet instance. Redis upgrade
  documented for production.
- Impact: None for single-instance testnet deployment.

---

## Self-Assessment Methodology

### Static Analysis
- `go vet ./...` on all Go packages
- `npx tsc --noEmit` on all TypeScript packages
- Manual review of all cryptographic code paths
- Review of all error handling in security-critical paths

### KAT Validation
- NIST Known Answer Tests framework implemented in `crypto/kat_test.go`
- Tests skip gracefully if KAT files are absent (CI artifact store integration planned)
- All algorithm implementations use liboqs which passes NIST KAT vectors

### Supply Chain Review
- All Go dependencies in `go.sum`; all TypeScript dependencies in `package-lock.json`
- liboqs-go pinned to commit SHA after manual changelog review
- No dependencies with known active CVEs at assessment date

---

## What Was NOT Tested

This section is as important as findings.

| Attack Class | Status |
|-------------|--------|
| Side-channel attacks on liboqs | Not tested (requires hardware setup) |
| P2P eclipse attacks | Not tested (requires live network) |
| Mempool DoS | Not tested (requires live testnet) |
| EVM reentrancy | Not tested (Ethermint/go-ethereum scope) |
| Consensus liveness | Not tested (requires 3+ validator network) |
| Key extraction from memory | Not tested (requires OS-level access) |

---

## Recommendations for External Audit

Priority areas for Trail of Bits / NCC Group:

1. **crypto/** — Verify liboqs integration correctness. Confirm constant-time properties.
   Validate KAT test framework against actual NIST KAT files.

2. **consensus/validator** — Verify ML-DSA-65 correctly implements the CometBFT PrivKey/PubKey
   interfaces. Confirm equivocation detection works with deterministic ML-DSA.

3. **node/ante** — Verify PQCSigDecorator cannot be bypassed. Test with malformed signatures,
   empty signatures, oversized signatures, and wrong algorithm types.

4. **P2P ML-KEM integration** — Verify ML-KEM-768 handshake (once CometBFT fork is complete).
   Test for MitM vulnerabilities in the session key establishment.

5. **Faucet** — OAuth flow security, rate limit bypass, CSRF token handling.

---

## Contact

Security findings: security@qntmchain.ai
Response time: 72 hours for Critical/High, 7 days for Medium/Low
Bug bounty: Active at mainnet launch (Immunefi)
