# Security Policy

## Supported Versions

| Version | Supported |
|---|---|
| Testnet (current) | Yes — active development |
| Mainnet (post-launch) | Yes — critical fixes backported |

---

## Reporting a Vulnerability

**Do not open a public GitHub issue for security vulnerabilities.**

Email: security@qntmchain.ai

Include:
- Description of the vulnerability
- Steps to reproduce
- Affected components (node, consensus, crypto, wallet, contracts)
- Potential impact assessment
- Your GPG public key if you would like an encrypted response

---

## Response Timeline

| Severity | Initial Response | Fix Target |
|---|---|---|
| Critical | 24 hours | 72 hours |
| High | 48 hours | 7 days |
| Medium | 7 days | Next release |
| Low | 14 days | Backlog |

---

## Disclosure Policy

We follow a 90-day responsible disclosure policy.

1. You report the vulnerability privately.
2. We acknowledge within the response time above.
3. We develop and test a fix.
4. We coordinate a disclosure date with you.
5. We publish the fix and a security advisory simultaneously.
6. We credit you in the advisory unless you prefer anonymity.

We ask that you do not publish details of the vulnerability until the fix is live.
We commit to never requesting extensions beyond 90 days.

---

## Bug Bounty

A formal bug bounty program via Immunefi is active from mainnet launch.

Pre-mainnet: findings are acknowledged, credited in the security findings log,
and rewarded with a priority allocation in the mainnet airdrop based on severity.

---

## Scope

In scope:
- Protocol node (`/node`)
- Consensus implementation (`/consensus`)
- PQC library wrappers (`/crypto`)
- Wallet SDKs (`/wallet`)
- Smart contract framework (`/contracts`)
- Bitcoin quantum checker tool (`/tools/btc-checker`)

Out of scope:
- Social engineering attacks
- Attacks requiring physical access to infrastructure
- Denial of service without protocol-level impact
- Third-party services (Mempool.space, GitHub)
- Theoretical attacks without a working proof of concept

---

## PQC-Specific Security Notes

All cryptographic implementations use NIST-final algorithms only:
- FIPS 203: ML-KEM (CRYSTALS-Kyber)
- FIPS 204: ML-DSA (CRYSTALS-Dilithium)
- FIPS 205: SLH-DSA (SPHINCS+)
- FIPS 206: FN-DSA (FALCON)

Known attack categories we test for continuously:
- Timing side-channels on Dilithium and Falcon signing operations
- Entropy failures in key generation
- Signature malleability attacks
- Key reuse vulnerabilities specific to stateless lattice schemes

If you find a timing attack or side-channel not covered by our red team findings log,
it is in scope and high priority regardless of practical exploitability.

---

## Security Findings Log

All resolved findings are documented publicly at:
`/security/findings-log.md`

Each entry includes: date, severity, component, status, and the commits
that introduced and resolved the issue. No reproduction steps or exploit code published.
