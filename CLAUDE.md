# qntm-protocol — Open Source Protocol

**Repository:** `github.com/qntmchain/qntm-protocol`

---

## What This Repo Contains

The QNTM blockchain protocol. Everything needed to verify, audit, and build on QNTM.
The open-source boundary is the trust boundary. Auditors need everything in this repo.

```
/node               Core blockchain node (Go, CometBFT fork with PQC)
/consensus          Consensus implementation (ML-DSA validator keys, Falcon tx)
/crypto             PQC library wrappers (oqs-go integration, NIST test vectors)
/wallet
  /go               Go wallet SDK
  /typescript       TypeScript wallet SDK
  /rust             Rust wallet SDK (future)
/contracts          Smart contract framework and examples
/tools
  /btc-checker      Bitcoin quantum safety checker tool
/specs              Protocol specification documents
/security           Security findings log and methodology (no exploit code)
/docs
  /adrs             Technical ADRs (001 through 005)
  /guides           Node setup, validator guide, developer guide
CLAUDE.md           This file
```

---

## Stack

| Component | Language | Framework |
|---|---|---|
| node | Go | Cosmos SDK + CometBFT |
| consensus | Go | CometBFT + oqs-go |
| wallet/go | Go | standard library + oqs-go |
| wallet/typescript | TypeScript | Node.js + oqs-js (WASM) |
| btc-checker | Go (API) + TypeScript (frontend) | Astro + Mempool.space API |
| contracts | Solidity | Hardhat |

---

## Build Commands

### node
- Check: `go vet ./... && staticcheck ./...`
- Build: `go build ./cmd/qntmd`
- Test: `go test -race ./...`
- Deploy: documented in docs/guides/node-setup.md

### wallet/go
- Check: `go vet ./...`
- Build: `go build ./...`
- Test: `go test -race ./...`

### wallet/typescript
- Check: `npx tsc --noEmit`
- Build: `npm run build`
- Test: `npm test`

### btc-checker
- Check: `go vet ./... && npx tsc --noEmit`
- Build: `go build ./api && npm run build`
- Test: `go test ./... && npm test`

---

## Security Policy

Security findings: reported to security@qntmchain.ai (not via GitHub issues).
Bug bounty: Immunefi (active from mainnet launch).
Responsible disclosure: 90-day disclosure policy. We fix first, publish after.
Exploit code: never published regardless of fix status.

All cryptographic implementations are NIST-final only:
- FIPS 203: ML-KEM (CRYSTALS-Kyber)
- FIPS 204: ML-DSA (CRYSTALS-Dilithium)
- FIPS 205: SLH-DSA (SPHINCS+)
- FIPS 206: FN-DSA (FALCON)

No pre-standard algorithms. No exceptions.

---

## Git Commit Standards

This is a public repository under heavy scrutiny from security researchers, institutional
investors, and competing protocol teams. Every commit is permanent public record.
Write commits accordingly.

### Format (Conventional Commits — mandatory)

```
type(scope): concise description in present tense, under 72 characters

- bullet explaining what changed and why (not how — the diff shows how)
- second bullet if needed

Refs: #issue-number (when applicable)
```

**Types:**
- `feat` — new capability added to the protocol
- `fix` — bug or correctness fix
- `security` — security hardening, vulnerability fix, audit finding remediation
- `perf` — measurable performance improvement
- `refactor` — restructure without behavior change
- `test` — add or update tests only
- `docs` — documentation only
- `chore` — dependency updates, build config, tooling

**Scopes:** `node`, `consensus`, `crypto`, `wallet`, `contracts`, `btc-checker`, `specs`, `security`, `ci`

### Rules

- Present tense: "add Falcon-512 signing" not "added Falcon-512 signing"
- No trailing period on the subject line
- Subject line: under 72 characters
- Body lines: under 100 characters
- Never: "wip", "fix stuff", "updates", "minor", "cleanup", "misc", "temp"
- Every commit must build and pass tests — no broken intermediary commits
- Never commit commented-out code, debug output, or TODO markers
- Security-related commits use type `security` regardless of scope

### Signing (mandatory)

**Every commit MUST be GPG-signed. No exceptions. This applies to human and AI commits.**

The green "Verified" badge on GitHub is the first signal a security researcher checks.
Unsigned commits to this repo are a security signal failure — treat them as a process failure.

Repo-level git config (already applied — do not override):
```
git config user.email "developer@qntmchain.ai"
git config user.signingkey "0CF7286F356F6663"
git config commit.gpgsign true
```

GPG key: `rsa4096/0CF7286F356F6663` — `qntmchain.ai <developer@qntmchain.ai>`

**For Claude Code (AI commits):** Always use `-S` flag explicitly if `commit.gpgsign` is not
confirmed set. If gpg-agent has the passphrase cached, signing is transparent. If signing
fails, STOP and alert the operator — do not commit unsigned.

Tag every release as a signed annotated tag:
```
git tag -s v0.1.0 -m "feat: initial testnet release"
```

### Examples

Good:
```
feat(consensus): replace Ed25519 validator keys with ML-DSA (FIPS 204)

- Removes all Ed25519 key generation paths from CometBFT integration
- ML-DSA Dilithium3 now used for all validator signing operations
- NIST test vectors pass for all key sizes (Dilithium2, Dilithium3, Dilithium5)

Refs: #12
```

```
security(crypto): pin oqs-go dependency to audited commit hash

- Floating version reference introduced supply chain risk
- Pinned to 0.14.0 release SHA after manual review of changes
```

Bad (never do this):
```
fix stuff
updated consensus
wip: working on pqc
minor changes
```

### What Never Goes in a Commit

- Private keys, API tokens, wallet seeds, or any credential
- Speculative or placeholder code marked as production-ready

---

## Provenance Standards

All commits signed. All releases tagged and signed.
SBOM generated on every release (see releases/ on GitHub).
Reproducible builds: same source produces same binary (verify with diffoscope).
All dependencies pinned with checksums (go.sum committed, package-lock.json committed).
OpenTimestamps (.ots files) generated for every release and every security finding.
OTS proof files stored in provenance/ directory alongside the artifacts they certify.

---

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for the full process.

Key requirements for every PR:
- GPG-signed commits with DCO sign-off (`git commit -s -S`)
- Build and tests pass (`make test` in the relevant component)
- Security scan clean (no new Critical or High findings)
- Follows the commit message format in this file
- No `any` in TypeScript, no unchecked errors in Go crypto paths
- Only NIST-final PQC algorithms — no pre-standard schemes

Security vulnerabilities go to security@qntmchain.ai, not GitHub issues.
See [SECURITY.md](SECURITY.md) for the full disclosure policy and bug bounty details.

Response times: 72 hours for security, 7 days for bugs and docs, 14 days for protocol changes.

---

## License

**Why Apache 2.0 for the protocol (not MIT, not GPL):**

Apache 2.0 includes an explicit patent grant. This matters for PQC — lattice-based
cryptography (Dilithium, Kyber, Falcon) has a non-trivial patent landscape. The Apache 2.0
patent clause means contributors grant users a royalty-free license to any patents covering
their contributions. MIT does not provide this protection. GPL contaminates downstream
applications and would prevent validators and app developers from keeping their
implementations proprietary — killing adoption.

| Component | License | Reason |
|---|---|---|
| Protocol node (`/node`) | Apache 2.0 | Patent grant, Cosmos SDK convention |
| Consensus (`/consensus`) | Apache 2.0 | Patent grant |
| PQC wrappers (`/crypto`) | Apache 2.0 | Patent grant — critical for lattice crypto |
| Wallet SDKs (`/wallet`) | Apache 2.0 | Consistent with protocol, patent protection |
| Smart contracts (`/contracts`) | MIT | Maximum DeFi composability |
| Developer tools (`/tools`) | MIT | Maximum adoption |

See [LICENSE](LICENSE) (Apache 2.0) and [LICENSE-MIT](LICENSE-MIT).
