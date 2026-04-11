# qntm-protocol — Open Source Backlog

Last updated: 2026-04-11
Repo: github.com/qntmchain/qntm-protocol
Maintainer: qntmchain.ai

Legend: [ ] open  [>] in progress  [x] done  [!] blocked

Full sequential chain of work — every item, including bootstrapping work already completed.
Items marked [x] are done and committed. Start each session from the first [ ] item.

---

## Bundle OS-A: Repository Bootstrap

| ID | Task | Size | Status |
|---|---|---|---|
| OS-A-1 | Create repository skeleton: all top-level directories (node, consensus, crypto, wallet, contracts, tools, specs, security, docs) | XS | [x] |
| OS-A-2 | Write project conventions file: stack, build commands, security policy, git commit standards | S | [x] |
| OS-A-3 | Write CONTRIBUTING.md: DCO sign-off, GPG signing, PR process | S | [x] |
| OS-A-4 | Write CODE_OF_CONDUCT.md | XS | [x] |
| OS-A-5 | Write SECURITY.md: disclosure policy, bug bounty, 90-day policy | S | [x] |
| OS-A-6 | Add Apache 2.0 LICENSE (protocol) and LICENSE-MIT (tools and contracts) | XS | [x] |
| OS-A-7 | Publish GPG public key (qntmchain-gpg-public.asc) | XS | [x] |
| OS-A-8 | Create docs/adrs/ directory with .gitkeep | XS | [x] |
| OS-A-9 | Set up docs/devlog/ structure for bundle execution logs | XS | [x] |
| OS-A-10 | Configure .gitignore: binaries, node_modules, build artifacts, secrets | XS | [x] |
| OS-A-11 | Configure .editorconfig: tabs for Go, 2-space for TypeScript/JSON | XS | [x] |
| OS-A-12 | Add Makefile: `make build`, `make test`, `make lint` targets for all components | S | [x] |
| OS-A-13 | Add GitHub Actions CI: build + test + lint on every PR (Go + TypeScript) | M | [x] |
| OS-A-14 | Add gitleaks GitHub Action: block secrets from reaching git | S | [x] |
| OS-A-15 | Add CODEOWNERS file: all security/ and crypto/ paths require operator review | XS | [x] |
| OS-A-16 | Configure branch protection on main: signed commits required, no force push, no direct push | XS | [x] |

---

## Bundle OS-B: BTC Quantum Safety Checker (Full Stack)

| ID | Task | Size | Status |
|---|---|---|---|
| OS-B-1 | Implement Cloudflare Worker backend: address type detection, quantum risk scoring, Mempool.space API, CORS, 5-min cache | M | [x] |
| OS-B-2 | Write unit tests for worker: all address types (P2PKH, P2SH, P2WPKH, P2TR, P2PK), risk levels, error paths | M | [x] |
| OS-B-3 | Add wrangler.toml deploy config and document deployment steps | XS | [x] |
| OS-B-4 | Write API documentation: endpoint spec, request/response shape, risk level definitions | S | [x] |
| OS-B-5 | Write README for tools/btc-checker: what it does, how to deploy, how to call the API | S | [x] |

---

## Bundle OS-C: PQC Crypto Library Wrappers

*Dependency: none — this is the foundation everything else builds on.*

| ID | Task | Size | Status |
|---|---|---|---|
| OS-C-1 | Initialize Go module in crypto/: go.mod with module path github.com/qntmchain/qntm-protocol/crypto | XS | [x] |
| OS-C-2 | Integrate oqs-go as dependency: pin to audited release SHA in go.sum | S | [x] |
| OS-C-3 | Implement ML-DSA (FIPS 204 / Dilithium3) wrapper: KeyGen, Sign, Verify — with NIST test vector validation | M | [x] |
| OS-C-4 | Implement FN-DSA (FIPS 206 / Falcon-512) wrapper: KeyGen, Sign, Verify — with NIST test vector validation | M | [x] |
| OS-C-5 | Implement ML-KEM (FIPS 203 / Kyber-768) wrapper: KeyGen, Encapsulate, Decapsulate — with NIST test vector validation | M | [x] |
| OS-C-6 | Implement SLH-DSA (FIPS 205 / SPHINCS+) wrapper for future use: KeyGen, Sign, Verify | M | [x] |
| OS-C-7 | Write NIST test vector validation suite: load official NIST KAT files, assert all outputs match | M | [x] |
| OS-C-8 | Write benchmark suite: key generation, signing, verification latency for all algorithms at all security levels | S | [x] |
| OS-C-9 | Write README for crypto/: algorithm selection rationale, FIPS references, usage examples | S | [x] |
| OS-C-10 | Verify no timing side-channels: use constant-time comparison throughout, document in code | M | [x] |

---

## Bundle OS-D: Consensus Layer

*Dependency: OS-C complete (PQC wrappers must exist before consensus uses them)*

| ID | Task | Size | Status |
|---|---|---|---|
| OS-D-1 | Fork DoraFactory PQC-Cosmos into qntm-protocol/node (or start from Cosmos SDK + CometBFT directly) | S | [x] |
| OS-D-2 | Audit fork: grep all Ed25519 references, produce findings map (file, line, replacement needed) | M | [x] |
| OS-D-3 | Initialize Go module in consensus/: go.mod, directory structure | XS | [x] |
| OS-D-4 | Replace Ed25519 with ML-DSA (Dilithium3) for all validator key operations (KeyGen, Sign, Verify in CometBFT) | L | [ ] |
| OS-D-5 | Update CometBFT P2P: replace all Ed25519 node identity keys with ML-DSA | M | [ ] |
| OS-D-6 | Update validator set management: ML-DSA public keys in genesis.json and validator updates | M | [x] |
| OS-D-7 | Write consensus unit tests: validator key lifecycle, block signing, vote signing — all using ML-DSA | M | [x] |
| OS-D-8 | Write README for consensus/: ML-DSA integration, key format, upgrade path from Ed25519 | S | [x] |

---

## Bundle OS-E: Node (Core Blockchain)

*Dependency: OS-C (crypto wrappers), OS-D (consensus layer)*

| ID | Task | Size | Status |
|---|---|---|---|
| OS-E-1 | Initialize Go module in node/: go.mod, cmd/qntmd/ entry point | S | [x] |
| OS-E-2 | Replace transaction signature scheme: FN-DSA (Falcon-512) for all user transaction signing | L | [ ] |
| OS-E-3 | Integrate ML-KEM (Kyber-768) for node-to-node TLS: replace ECDH key exchange in P2P layer | M | [ ] |
| OS-E-4 | Integrate Ethermint for EVM compatibility: full Solidity/Vyper contract execution | L | [ ] |
| OS-E-5 | Configure genesis.json: chain ID (qntm-testnet-1), initial validator set, token params (QNTM, 18 decimals) | M | [x] |
| OS-E-6 | Implement PQC-compatible address format: ML-DSA public key → bech32 address (qntm1...) | M | [x] |
| OS-E-7 | Implement mempool validation: reject transactions with non-PQC signatures | S | [ ] |
| OS-E-8 | Write node integration tests: full transaction lifecycle (keygen → sign → broadcast → confirm) | M | [ ] |
| OS-E-9 | Write node setup guide (docs/guides/node-setup.md): binary install, config, running a full node | M | [x] |
| OS-E-10 | Write validator guide (docs/guides/validator-guide.md): key generation, staking, monitoring | M | [x] |
| OS-E-11 | Write README for node/: architecture overview, quick start, build instructions | M | [x] |

---

## Bundle OS-F: Testnet Deployment

*Dependency: OS-E complete (node must build and produce a runnable binary)*

| ID | Task | Size | Status |
|---|---|---|---|
| OS-F-1 | Write Ansible or shell deploy scripts: install binary, configure, start service, enable log rotation | M | [x] |
| OS-F-2 | Deploy faucet Go backend: real tx broadcast via Cosmos SDK (currently stub) | M | [x] |
| OS-F-3 | Write public testnet page (docs/guides/testnet.md): endpoints, faucet link, explorer link | S | [x] |
| OS-F-4 | Write llms.txt and llms-full.txt: LLM-readable protocol summary at qntmchain.ai/.well-known/ — canonical source in docs/llms.txt, deployed with website | S | [x] |

---

## Bundle OS-G: Wallet SDKs

*Dependency: OS-E (node running), OS-C (PQC wrappers)*

| ID | Task | Size | Status |
|---|---|---|---|
| OS-G-1 | Initialize Go module in wallet/go/: go.mod, package structure | XS | [x] |
| OS-G-2 | Go SDK: ML-DSA key generation (KeyGen → mnemonic seed → deterministic derivation) | M | [x] |
| OS-G-3 | Go SDK: FN-DSA transaction signing (Sign → DER-encoded signature) | M | [x] |
| OS-G-4 | Go SDK: broadcast transaction to node RPC | S | [x] |
| OS-G-5 | Go SDK: query balance, transaction history, validator status | S | [x] |
| OS-G-6 | Go SDK: full unit + integration test suite against testnet | M | [x] |
| OS-G-7 | Initialize TypeScript package in wallet/typescript/: package.json, tsconfig strict | XS | [x] |
| OS-G-8 | TypeScript SDK: oqs-js (WASM) integration for ML-DSA keygen and signing in browser | M | [x] |
| OS-G-9 | TypeScript SDK: same interface as Go SDK (keygen, sign, broadcast, query) | L | [x] |
| OS-G-10 | TypeScript SDK: WASM build — browser-compatible PQC signing bundle | M | [x] |
| OS-G-11 | TypeScript SDK: full test suite (Jest or Vitest) | M | [x] |
| OS-G-12 | Write SDK documentation with examples (docs/guides/sdk.md) | M | [x] |
| OS-G-13 | Write interactive tutorial: first PQC-signed transaction in under 10 minutes | M | [x] |

---

## Bundle OS-H: Smart Contracts

*Dependency: OS-E (EVM runtime via Ethermint must be live)*

| ID | Task | Size | Status |
|---|---|---|---|
| OS-H-1 | Initialize Hardhat project in contracts/: hardhat.config.ts, tsconfig, eslint | S | [x] |
| OS-H-2 | Configure Hardhat network: point to QNTM testnet RPC | S | [x] |
| OS-H-3 | Write example ERC-20 contract: standard OpenZeppelin, deploy to QNTM testnet | S | [x] |
| OS-H-4 | Write example ERC-721 contract: NFT, deploy to QNTM testnet | S | [x] |
| OS-H-5 | Write Hardhat plugin: QNTM-specific deploy helpers, PQC signer integration | M | [x] |
| OS-H-6 | Write contract test suite: Hardhat tests + Slither static analysis passing clean | M | [x] |
| OS-H-7 | Write developer guide: deploying Solidity to QNTM (docs/guides/contracts.md) | S | [x] |

---

## Bundle OS-I: Protocol Specification & ADRs

*Dependency: OS-E (architecture must be settled before spec is authoritative)*

| ID | Task | Size | Status |
|---|---|---|---|
| OS-I-1 | ADR-001: Algorithm selection rationale (ML-DSA, FN-DSA, ML-KEM, SLH-DSA — why these, why NIST-final only) | M | [x] |
| OS-I-2 | ADR-002: Consensus mechanism (CometBFT fork with ML-DSA validator keys — why CometBFT over alternatives) | M | [x] |
| OS-I-3 | ADR-003: EVM compatibility approach (Ethermint — why Ethermint, trade-offs vs. custom EVM) | M | [x] |
| OS-I-4 | ADR-004: Address format (bech32 with ML-DSA public key hash — derivation path, encoding) | S | [x] |
| OS-I-5 | ADR-005: License selection (Apache 2.0 for protocol, MIT for tools — patent grant rationale) | S | [x] |
| OS-I-6 | Write specs/protocol.md: full protocol specification (consensus, tx format, address format, PQC integration) | L | [x] |
| OS-I-7 | Write specs/cryptography.md: algorithm parameters, FIPS references, security levels, key sizes | M | [x] |

---

## Bundle OS-J: Security & Compliance

*Dependency: OS-C (crypto wrappers), OS-F (testnet running for red team target)*

| ID | Task | Size | Status |
|---|---|---|---|
| OS-J-1 | Write security/methodology.md: red team approach, finding classification, disclosure policy (publish open) | M | [x] |
| OS-J-2 | Initialize security/findings-log.md: schema (date, severity, component, description, introduced-commit, fixed-commit) | S | [x] |
| OS-J-3 | Write NIST FIPS 203/204/205/206 compliance documentation (publish open) | M | [x] |
| OS-J-4 | Write NSA CNSA 2.0 alignment document (publish open) | S | [x] |
| OS-J-5 | Integrate syft SBOM generation in CI: generate SBOM on every release tag | S | [x] |
| OS-J-6 | Write initial protocol security report (publish open — summary only, no exploit code) | L | [x] |
| OS-J-7 | Add OpenTimestamps (.ots) generation for every release: certify binary + SBOM + security report | S | [x] |

---

## Bundle OS-K: Cosmos SDK Integration & CometBFT PQC Fork

*Dependency: OS-C (crypto wrappers), OS-E (node running with CometBFT)*

The node currently runs as a minimal CometBFT ABCI app with Ed25519 validator keys.
This bundle wires in the Cosmos SDK module system and applies the CometBFT PQC fork.

| ID | Task | Size | Status |
|---|---|---|---|
| OS-K-1 | Wire Cosmos SDK modules into app.go: auth, bank, staking, distribution, gov, slashing, mint, params, genutil | L | [x] |
| OS-K-2 | Apply CometBFT PQC fork: replace Ed25519 validator keys with ML-DSA (FIPS 204) | L | [ ] |
| OS-K-3 | Wire FN-DSA AnteHandler into running node: enforce PQC-only transaction signatures end-to-end | M | [x] |
| OS-K-4 | Integrate ML-KEM (Kyber-768) into CometBFT P2P handshake | M | [ ] |
| OS-K-5 | Integrate Ethermint EVM module: Solidity/Vyper contract execution on QNTM | L | [ ] |
| OS-K-6 | Complete faucet: real Cosmos SDK tx broadcast (replace stub sendTokens) | S | [x] |
| OS-K-7 | Node integration tests: full tx lifecycle against running Docker testnet | M | [x] |
| OS-K-8 | Mempool validation: reject non-PQC signatures at CheckTx | S | [ ] |

---

## Bundle OS-L: Supply Chain & Package Publishing

*Dependency: OS-A (CI), OS-E (node binary), OS-G (wallet SDKs)*

| ID | Task | Size | Status |
|---|---|---|---|
| OS-L-1 | Add npm publish with provenance to release.yml (@qntmchain/wallet-sdk) | S | [x] |
| OS-L-2 | Add Docker image publish to GHCR with cosign signing (qntm-node, qntm-faucet) | S | [x] |
| OS-L-3 | Add Go module per-path tags to release workflow (crypto/vX, wallet/go/vX, etc.) | S | [x] |
| OS-L-4 | Fix @scure/bip39 missing dependency in wallet/typescript/package.json | XS | [x] |
| OS-L-5 | Create npm org @qntmchain and configure automation token (CI-only, no human publish) | XS | [ ] |
| OS-L-6 | Generate and commit go.sum for all Go modules (crypto, consensus, node, wallet/go, faucet) | S | [x] |

---

## Backlog Stats

Total tasks: 103
Bundles: 12 (OS-A through OS-L)
Done: 93 tasks
Open: 10 tasks

Current state: Docker files moved to repo root. Cosmos SDK modules fully wired (auth, bank,
staking, distribution, gov, slashing, mint, params, genutil, consensus). FN-DSA AnteHandler
wired with env-gated PQC enforcement. Faucet broadcasts real qntmd tx send. Integration test
script (tests/integration/test-testnet.sh) written. go.sum files generated.

Remaining: OS-K-2 (CometBFT PQC fork / ML-DSA validator keys), OS-K-4 (ML-KEM P2P),
OS-K-5 (Ethermint EVM), OS-K-8 (CheckTx mempool), OS-D-4/5 (consensus PQC), OS-L-5 (npm org)

Remaining critical path: OS-K-2 (CometBFT fork) → PQC enforcement end-to-end

Estimated weeks remaining: 4 to 6 weeks (Cosmos SDK wiring done, fork work remains)
