# QNTM Security Methodology

**Published:** 2026-04-10
**Operator:** qntmchain.ai
**Disclosure policy:** 90 days from notification to public disclosure

---

## Approach: Audit-Ready From Day 0

QNTM is designed so that an external auditor arriving with no context can reconstruct every
security-relevant decision from the git log and documentation alone. Every finding, fix, and
architectural decision is recorded. Nothing is hidden — the full methodology is published here.

This document is public. The underlying red team tooling and detailed attack scripts are not.

---

## Self-Certification Posture

Until an external audit is funded (post-seed), QNTM is self-certified by the operator.

The operator (continuous.engineering) has a security background and has applied:
- Static analysis on all production code paths
- Manual review of all cryptographic implementations
- NIST KAT vector validation for all PQC algorithms
- Supply chain review of all dependencies

**Self-certification is not a substitute for external audit.** It means:
- Security findings are taken as seriously as if an external auditor found them
- The security report (published) documents what was found and what wasn't tested
- External audit is mandatory before mainnet launch (funded from seed raise)

---

## Finding Classification

| Severity | Definition | Response SLA |
|----------|-----------|--------------|
| **Critical** | Key recovery, fund theft, consensus failure possible | Fix immediately, page operator |
| **High** | Significant security degradation, DoS with economic impact | Fix within 24 hours |
| **Medium** | Security degradation without immediate exploitability | Fix in next release |
| **Low** | Defense in depth, best practice deviation | Backlog |
| **Informational** | No direct security impact | Document |

---

## Attack Surface

### In scope (red team targets)

| Component | Threat model |
|-----------|-------------|
| crypto/ | Side-channel attacks, incorrect PQC implementation, KAT failures |
| consensus/ | ML-DSA forgery, equivocation, long-range attacks, validator key theft |
| node/ | Transaction malleability, mempool DoS, AnteHandler bypass |
| P2P layer | Session key recovery, man-in-the-middle, eclipse attacks |
| Smart contracts | Reentrancy, integer overflow, access control, EVM precompile abuse |
| Faucet | Rate limit bypass, OAuth token theft |
| Docker deployment | Container escape, secrets leakage via env vars |

### Out of scope

- DoS via resource exhaustion (known class, not unique to QNTM)
- Social engineering attacks against the operator
- Vulnerabilities in Cosmos SDK, Ethermint, or CometBFT upstream not present in QNTM

---

## Red Team Cadence

**Testnet (pre-mainnet):**
- Continuous: automated fuzzing on crypto/ package (go-fuzz)
- Weekly: manual attack review of new commits
- Before each milestone: focused red team of milestone components

**Mainnet (post-launch):**
- Continuous: automated monitoring (real funds at stake)
- Monthly: structured attack simulation against all in-scope components
- Quarterly: full architecture review

---

## Disclosure Policy

1. **Discovery:** Finding is privately reported to security@qntmchain.ai
2. **Triage:** 72-hour acknowledgment, severity classification
3. **Fix:** Fix developed in private branch, tested against testnet
4. **Verification:** Reporter verifies fix (if they request it)
5. **Release:** Fix released as part of a binary upgrade
6. **Disclosure:** Public disclosure 90 days after notification (or earlier by mutual agreement)

**Never published:**
- Exploit code (regardless of fix status)
- Attack scripts or tooling
- Victim addresses or private key material

**Always published:**
- Finding summary (component, severity, description)
- Fix commit reference
- Timeline (when reported, when fixed, when disclosed)

---

## Supply Chain

All dependencies are pinned with checksums (`go.sum`, `package-lock.json`).

Security-critical dependencies:
- `liboqs` — Open Quantum Safe reference implementation, reviewed before each version bump
- `oqs-go` — pinned to commit SHA (no tagged releases)
- `cosmos-sdk` — version-pinned, tracked for security advisories
- `cometbft` — QNTM fork; upstream changes reviewed before rebasing

Any new cryptographic dependency requires explicit approval and documentation of the
security review in `docs/adrs/`.
