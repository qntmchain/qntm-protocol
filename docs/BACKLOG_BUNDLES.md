# qntm-protocol — Bundle Execution Plan

Last updated: 2026-04-10
Repo: github.com/qntmchain/qntm-protocol
Maintainer: qntmchain.ai

---

## Critical Path

The open-source protocol has a strict dependency chain in its core. Everything else fans out from it.

```
OS-A (Bootstrap) ──────────────────────────────────────────────────────── always first
OS-B (BTC Checker) ─────────────────────────────── parallel-safe with everything
OS-C (PQC Crypto Wrappers) ─────────────────────── must complete before D, E
OS-D (Consensus) ───────────────────────────────── depends on C
OS-E (Node) ────────────────────────────────────── depends on C + D
OS-F (Testnet) ─────────────────────────────────── depends on E
OS-G (Wallet SDKs) ─────────────────────────────── depends on E + F
OS-H (Smart Contracts) ──────────────────────────── depends on E + F (EVM live)
OS-I (Protocol Spec + ADRs) ─────────────────────── depends on E (architecture settled)
OS-J (Security + Compliance) ────────────────────── depends on C + F
```

---

## Execution Priority

```
Phase 0   Repository ready                Bundle OS-A (partially done)
Phase 1   Crypto foundation               Bundle OS-C (everything depends on this)
Phase 2   Consensus + Node                Bundles OS-D, OS-E (sequential)
Phase 3   Testnet live                    Bundle OS-F
Phase 4   Developer ecosystem             Bundles OS-G, OS-H, OS-I, OS-J (parallel)
Phase 5   Full open-source release        All bundles complete, audit invited
```

Parallel-safe pairs within Phase 4: G + H + I + J can all run simultaneously once F is done.

---

## Bundle OS-A: Repository Bootstrap
**Status:** COMPLETE
**Parallel safe with:** everything
**Remaining:** OS-A-10 through OS-A-16 (CI, .gitignore, Makefile, branch protection)
**Estimate remaining:** 1 day

Dependencies: none

Remaining definition of done:
- .gitignore and .editorconfig present
- Makefile with build/test/lint targets working
- GitHub Actions CI running: Go + TypeScript build and test on every PR
- gitleaks blocking secrets
- CODEOWNERS protecting crypto/ and security/
- Branch protection enforced: signed commits, no force push

---

## Bundle OS-B: BTC Quantum Safety Checker
**Status:** COMPLETE
**Parallel safe with:** everything
**Remaining:** Tests, API docs, README
**Estimate remaining:** 2 to 3 days

Dependencies: none (standalone Cloudflare Worker — no node required)

Remaining definition of done:
- Unit tests covering all address types and risk levels
- API documentation published
- README with deploy instructions
- Worker deployed and responding at configured endpoint

---

## Bundle OS-C: PQC Crypto Library Wrappers
**Status:** COMPLETE
**Parallel safe with:** OS-A, OS-B only
**Estimate:** 2 to 3 weeks
**This is the most critical bundle — nothing else can start without it**

Dependencies: none (foundation layer)

Definition of done:
- Go module initialized in crypto/
- oqs-go pinned to audited release SHA
- ML-DSA (Dilithium3): KeyGen, Sign, Verify working, NIST KAT vectors passing
- FN-DSA (Falcon-512): KeyGen, Sign, Verify working, NIST KAT vectors passing
- ML-KEM (Kyber-768): KeyGen, Encapsulate, Decapsulate working, NIST KAT vectors passing
- SLH-DSA (SPHINCS+): KeyGen, Sign, Verify working
- Benchmark suite written
- No timing side-channels (constant-time comparison throughout, documented)
- README written
- All tests green with `go test -race ./...`

---

## Bundle OS-D: Consensus Layer
**Status:** PARTIAL — library code done, CometBFT PQC fork NOT applied (validators use Ed25519)
**Parallel safe with:** OS-A, OS-B
**Estimate:** 2 to 4 weeks
**Gate:** OS-C must be complete

Dependencies: OS-C (crypto wrappers)

Definition of done:
- DoraFactory PQC-Cosmos fork acquired or Cosmos SDK baseline established
- Full Ed25519 audit map produced (every reference documented)
- ML-DSA replaces Ed25519 for all validator key operations
- ML-DSA replaces Ed25519 for P2P node identity keys
- Validator set management updated (ML-DSA pubkeys in genesis and updates)
- Consensus unit tests green
- README written

---

## Bundle OS-E: Node (Core Blockchain)
**Status:** PARTIAL — CometBFT node runs in Docker, produces blocks. Missing: Cosmos SDK module wiring, FN-DSA enforcement, ML-KEM P2P, Ethermint EVM, integration tests
**Parallel safe with:** OS-A, OS-B
**Estimate:** 4 to 8 weeks (heaviest bundle)
**Gate:** OS-C and OS-D must be complete

Dependencies: OS-C (crypto wrappers), OS-D (consensus)

Sub-phases within OS-E:
- E1: FN-DSA transaction signing + ML-KEM P2P TLS (2 to 3 weeks)
- E2: Ethermint EVM integration (1 to 2 weeks)
- E3: Genesis config + address format + mempool validation (1 week)
- E4: Tests + documentation (1 week)

Definition of done:
- `go build ./cmd/qntmd` produces a runnable binary
- FN-DSA transaction signatures enforced end-to-end
- ML-KEM replaces ECDH in P2P layer
- EVM runtime accepting Solidity contract deployments
- genesis.json configured: chain ID qntm-testnet-1, QNTM token, 18 decimals
- PQC address format: bech32 qntm1... from ML-DSA public key hash
- Mempool rejects non-PQC transactions
- Integration tests: full transaction lifecycle green
- Node setup guide written
- Validator guide written
- `go test -race ./...` passes

---

## Bundle OS-F: Testnet Deployment
**Status:** PARTIAL — Docker testnet running (3 validators + faucet). Faucet has stub broadcast (no real tx).
**Parallel safe with:** OS-A, OS-B
**Estimate:** 2 to 3 weeks (including stability soak)
**Gate:** OS-E must produce a working binary

Dependencies: OS-E (runnable node)

Definition of done:
- Deploy scripts written and idempotent (Ansible or shell)
- Faucet Go backend: GitHub OAuth → 100 QNTM/day per account, committed and tested
- Public endpoints documented (docs/guides/testnet.md)
- llms.txt and llms-full.txt written (canonical source in docs/llms.txt)
- Testnet infrastructure tasks (provision VPS, deploy nodes, block explorer, stability soak) tracked in qntm-ops/docs/bundles/testnet-ops.md

---

## Bundle OS-G: Wallet SDKs
**Status:** COMPLETE (library code; integration tests pending live Cosmos SDK node)
**Parallel safe with:** OS-H, OS-I, OS-J
**Estimate:** 4 to 6 weeks
**Gate:** OS-E (node), OS-F (testnet running to test against)

Dependencies: OS-E (node), OS-F (testnet), OS-C (PQC wrappers)

Definition of done:
- Go SDK: keygen, sign, broadcast, query all working against testnet
- Go SDK: go test -race ./... green
- TypeScript SDK: same capabilities as Go SDK
- TypeScript SDK: WASM build working in browser (Vite demo page)
- TypeScript SDK: full test suite green
- SDK documentation with working examples
- Interactive tutorial: first PQC-signed transaction confirmed in under 10 minutes on testnet

---

## Bundle OS-H: Smart Contracts
**Status:** COMPLETE (Hardhat project; deploy blocked on Ethermint EVM integration)
**Parallel safe with:** OS-G, OS-I, OS-J
**Estimate:** 2 to 3 weeks
**Gate:** OS-E (Ethermint EVM must be live), OS-F (testnet)

Dependencies: OS-E (EVM runtime), OS-F (testnet)

Definition of done:
- Hardhat project configured for QNTM testnet
- ERC-20 example contract deployed to testnet
- ERC-721 example contract deployed to testnet
- Hardhat plugin with QNTM-specific helpers
- Slither analysis: no High or Critical findings
- Developer guide written (docs/guides/contracts.md)

---

## Bundle OS-I: Protocol Specification & ADRs
**Status:** COMPLETE
**Parallel safe with:** OS-G, OS-H, OS-J
**Estimate:** 2 to 3 weeks
**Gate:** OS-E (architecture must be settled — spec documents what was built, not what is planned)

Dependencies: OS-E (architecture finalized)

Definition of done:
- ADR-001 through ADR-005 written and committed in docs/adrs/
- specs/protocol.md: full protocol specification
- specs/cryptography.md: algorithm parameters, FIPS references, security levels
- All specs reviewed for accuracy against actual implementation

---

## Bundle OS-J: Security & Compliance
**Status:** COMPLETE
**Parallel safe with:** OS-G, OS-H, OS-I
**Estimate:** 2 to 3 weeks initial, then ongoing
**Gate:** OS-C (crypto wrappers for compliance docs), OS-F (testnet for red team target)

Dependencies: OS-C (crypto wrappers), OS-F (testnet)

Definition of done (initial):
- security/methodology.md published
- security/findings-log.md initialized
- NIST FIPS 203/204/205/206 compliance docs published
- NSA CNSA 2.0 alignment document published
- syft SBOM generation in CI on every release tag
- First security report published (summary, no exploit code)
- OpenTimestamps integration in release process
- Immunefi listing and external audit RFP tracked in qntm-ops/docs/bundles/testnet-ops.md

Ongoing after initial:
- Every red team finding → findings-log entry → fix → close
- Security Trust Center on website auto-updates from this repo's security/ directory

---

## Recommended Solo Execution Sequence

```
Week 1      OS-A remaining tasks (CI, Makefile, branch protection) + OS-B tests/docs
Week 2-4    OS-C: PQC crypto wrappers — the entire stack gates on this
Week 5-8    OS-D: Consensus layer (ML-DSA validator keys)
Week 9-16   OS-E: Node (FN-DSA tx, ML-KEM TLS, Ethermint, genesis)
Week 17-19  OS-F: Testnet deployment + 30-day stability soak
Week 20-25  OS-G + OS-H + OS-I + OS-J (parallel — all unblock at testnet stable)
Week 26+    Full open-source release, external audit invited, seed outreach
```

Budget checkpoints:
- Week 17: Hetzner VPS provisioned (~€11.37/mo ongoing)
- Post-seed: external audit (~$100K-$200K Trail of Bits / NCC Group)
- Mainnet launch: Immunefi bug bounty pool ($100K minimum)
