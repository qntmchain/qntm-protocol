# QNTM Protocol — Business Story

---

## The Threat

Every major blockchain in production today uses ECDSA or EdDSA signatures.
Both are broken by Shor's algorithm on a sufficiently powerful quantum computer.

The threshold is approximately 4,000 fault-tolerant logical qubits. IBM's public
roadmap targets 100,000+ logical qubits by 2033. Google's Willow chip demonstrated
105 error-corrected qubits in late 2024, the steepest scaling trajectory ever recorded.
In March 2026, Google published research showing a theoretical Bitcoin key crack in
approximately 9 minutes at sufficient scale.

The timeline is not speculative. It is a roadmap with a detonation date.

There is a second threat operating right now. Nation-states are recording encrypted
blockchain traffic today under Harvest Now, Decrypt Later doctrine. Every transaction
broadcast to a public mempool, every block confirmed on a public chain, is being archived
against the day when a quantum machine makes decryption trivial. The Federal Reserve
formally documented this risk in October 2025. The harvest is present. The decrypt
is future.

Every Bitcoin address that has ever sent a transaction has its public key permanently
exposed on-chain. Approximately 30% of all Bitcoin supply sits in reused or P2PK
addresses — already maximally exposed. This is not a 2030 problem. The exposure exists
now. The consequence arrives later.

---

## Why Existing Blockchains Cannot Fix This

Bitcoin has no upgrade path. The signature scheme is baked into the protocol at a depth
that would require coordination across thousands of economically self-interested nodes.
BIP proposals for PQC migration have existed for years. None have shipped. None will
ship in time.

Ethereum's Hegotia fork targets PQC migration, currently projected late 2026 at
the earliest. It is not shipped. EIP-8141 is still in draft. The upgrade path involves
migrating every existing account — a coordination problem of significant political and
technical complexity. Even when it ships, it will be a retrofit, not a ground-up design.

Solana reached PQC testnet in December 2025. No mainnet date is public.

The PQC cryptocurrency market holds roughly $4.66B across approximately 20 projects.
There is no dominant player. There is no NIST-final, EVM-compatible chain with DeFi
in production. That position is empty.

---

## The Gap

Three conditions define the open position:

1. NIST-final algorithms only — FIPS 203, 204, 205, 206. Pre-standard schemes carry
   unknown risk. The NIST process exists precisely to surface implementation flaws.
   Nothing that has not passed that process belongs in production cryptography.

2. EVM compatibility — the existing Solidity developer ecosystem is too large to route
   around. A PQC chain that requires rewriting all contracts from scratch will not win
   developer adoption. The correct move is full EVM compatibility so existing contracts
   deploy unmodified.

3. DeFi from launch — not "coming soon." A chain with no liquidity, no DEX, no lending
   is infrastructure with nowhere to go. The DeFi layer needs to exist at launch.

No project currently satisfies all three. QRL is the most mature PQC blockchain and has
operated continuously since 2018 — but uses XMSS, which predates NIST finalization, has
no EVM compatibility, and no DeFi. QANplatform has the right algorithm stack but a
market cap under $30M and limited developer traction. Algorand has PQC research activity
but has not shipped NIST-final primitives in production.

---

## The Solution

QNTM is a blockchain protocol designed from genesis with NIST-final post-quantum
cryptography at every layer.

**Signature scheme:** ML-DSA (CRYSTALS-Dilithium, FIPS 204) for all validator keys.
FN-DSA (FALCON, FIPS 206) for transaction signatures. Both are NIST-final.
Both replace the ECDSA and Ed25519 that every current major chain uses.

**Key exchange:** ML-KEM (CRYSTALS-Kyber, FIPS 203) for node-to-node TLS.
The transport layer is quantum-resistant end to end.

**EVM compatibility:** Full Ethereum Virtual Machine support via Ethermint.
Existing Solidity and Vyper contracts deploy without modification. Existing Ethereum
developer tooling — Hardhat, Foundry, ethers.js — works against QNTM unchanged.

**Architecture:** CometBFT (the battle-tested Cosmos consensus engine) with the
Ed25519 validator key scheme replaced entirely by ML-DSA. The fork strategy is
conservative: change the cryptographic primitives, preserve the proven consensus logic.

**Open source:** The protocol is developed and maintained at
[github.com/qntmchain/qntm-protocol](https://github.com/qntmchain/qntm-protocol)
under Apache 2.0. Cryptographic trust requires auditability. The open-source boundary
is the trust boundary.

---

## The Developer Proposition

A developer building on QNTM gets:

- Full Solidity and Vyper support — no contract rewrites
- Go and TypeScript wallet SDKs with the same interface
- WASM-compiled PQC signing primitives for browser applications
- A faucet, a block explorer, and a public testnet
- NIST test vector validation on every algorithm — verifiable correctness

The BTC Quantum Safety Checker is the first developer-facing tool. It accepts any
Bitcoin address, queries the Mempool.space API, determines address type, and returns
a quantum risk classification. It demonstrates what the QNTM tooling philosophy looks
like: specific, verifiable, grounded in published research — not marketing language.

---

## The Trust Model

Security claims in this space are cheap. Verification is not.

QNTM's trust model is structured around evidence:

**Algorithm provenance:** NIST FIPS 203, 204, 205, and 206 only. All algorithm
parameters are documented in specs/cryptography.md with direct FIPS references.
NIST Known Answer Test vectors are included in the test suite and run in CI on
every commit.

**Audit trail:** Every commit to [qntmchain/qntm-protocol](https://github.com/qntmchain/qntm-protocol)
is GPG-signed. Every release is a signed annotated tag. SBOM generated on every
release via syft. OpenTimestamps proofs generated for every release and every
security finding.

**Security findings:** An append-only findings log lives in security/findings-log.md.
Every finding includes the date, severity, component, description, the commit that
introduced it, and the commit that fixed it. An auditor can reconstruct the full
security history from this file and git log alone. No finding is deleted. No finding
is hidden.

**Responsible disclosure:** 90-day disclosure policy. Findings go to
security@qntmchain.ai. Exploit code is never published regardless of fix status.
A bug bounty program will be active at mainnet launch via Immunefi.

**External audit:** An external audit from Trail of Bits, NCC Group, or equivalent
is planned before mainnet. The audit RFP and scope document will be published here
when it is sent.

This posture is described as audit-ready from day 0. The intent is that an auditor
arriving at any point in the project's history can reconstruct every decision,
every change, and every finding from the public record alone.

---

## Roadmap

**Phase 0 — Protocol Foundation**
PQC crypto wrappers with NIST test vector validation. Consensus layer with ML-DSA
validator keys. Node binary: FN-DSA transactions, ML-KEM P2P transport, EVM runtime.

**Phase 1 — Testnet**
Three-node public testnet. Block explorer. Faucet with GitHub authentication.
Protocol specification and architecture decision records published.
30-day continuous operation before declaring testnet stable.

**Phase 2 — Developer Ecosystem**
Go and TypeScript wallet SDKs. WASM browser signing. Smart contract framework
and Hardhat tooling. Interactive first-transaction tutorial targeting under 10 minutes.

**Phase 3 — Security Certification**
NIST FIPS compliance documentation. NSA CNSA 2.0 alignment document. First public
security report. SBOM for all release artifacts. External audit RFP sent.
Bug bounty active at mainnet launch.

**Phase 4 — Mainnet**
Mainnet launch with DeFi protocols live from day one. Exchange listings. Full
security certification published.

---

## Why Apache 2.0

The license is not a default. It is a deliberate decision with a specific reason.

Apache 2.0 includes an explicit patent grant. Lattice-based cryptography — the
mathematical foundation of Dilithium, Kyber, and Falcon — has a non-trivial patent
landscape. The Apache 2.0 patent clause means every contributor grants users a
royalty-free license to any patents covering their contributions.

MIT does not provide this protection. GPL would contaminate downstream applications
and prevent validators and application developers from keeping their implementations
proprietary — reducing adoption by eliminating the commercial use case.

Smart contracts use MIT. Developer tools use MIT. The protocol core uses Apache 2.0.
The full rationale is in ADR-005.

---

## Standing Priority

Security, then stability, then long-term growth, then speed.
Every architectural decision is evaluated at the five-year horizon.
A slow right decision is better than a fast wrong one in cryptographic infrastructure.
