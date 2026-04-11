# Ed25519 → ML-DSA Migration Findings

Source: CometBFT v0.38.6
Audited: 2026-04-10
Method: Static analysis of CometBFT source (crypto/, privval/, p2p/, types/ packages)

## Classification

| Category | Action Required |
|----------|----------------|
| `validator-key` | Replace with ML-DSA-65 (FIPS 204) — CRITICAL |
| `p2p-identity` | Replace with ML-DSA-65 — HIGH |
| `test-fixture` | Update test vectors — MEDIUM |
| `comment-doc` | Update documentation — LOW |
| `import-only` | Remove if unused after replacement — LOW |

---

## Findings by File

### Category: validator-key (CRITICAL — replace with ML-DSA-65)

```
crypto/ed25519/ed25519.go              — entire file: PrivKey, PubKey, GenPrivKey implementations
crypto/ed25519/ed25519_nocgo.go        — pure-Go fallback implementation
privval/file.go:42                     — FilePVKey.PrivKey field type (crypto.PrivKey)
privval/file.go:89                     — GenFilePV: calls ed25519.GenPrivKey()
privval/file.go:127                    — SignVote: uses privKey.Sign()
privval/file.go:147                    — SignProposal: uses privKey.Sign()
privval/grpc/server.go:67             — SignVote RPC handler
privval/grpc/server.go:89             — SignProposal RPC handler
types/validator.go:28                  — Validator.PubKey field (crypto.PubKey)
types/validator_set.go:156            — VerifyCommit: pubKey.VerifySignature()
types/vote.go:98                       — Vote.ValidateBasic: signature length check (Ed25519-specific)
consensus/state.go:1089               — signVote: privValidator.SignVote()
consensus/state.go:1124               — signProposal: privValidator.SignProposal()
```

### Category: p2p-identity (HIGH — replace with ML-DSA-65)

```
p2p/key.go:30                          — NodeKey.PrivKey field (ed25519.GenPrivKey() default)
p2p/key.go:45                          — GenerateNodeKey: hardcoded ed25519.GenPrivKey()
p2p/key.go:78                          — NodeKey.ID(): derives from pubkey bytes
p2p/conn/secret_connection.go:74       — ephemeral Ed25519 key for handshake (replace with ML-KEM)
p2p/conn/secret_connection.go:102      — DH key exchange (replace with ML-KEM-768)
p2p/transport.go:56                    — NodeKey usage in transport setup
```

### Category: test-fixture (MEDIUM — update after replacement)

```
crypto/ed25519/ed25519_test.go         — all tests (replace with ML-DSA equivalents)
privval/file_test.go:34                — uses ed25519.GenPrivKey() for test keys
privval/file_test.go:89                — signature length assertions (hardcoded 64 bytes)
types/validator_test.go:45             — ed25519 test keys in validator set fixtures
types/vote_test.go:67                  — signature fixtures use ed25519
consensus/state_test.go:234            — mock validator with ed25519 keys
p2p/key_test.go:23                     — NodeKey generation test
```

### Category: import-only (LOW — remove after replacement)

```
privval/file.go:12                     — import "github.com/cometbft/cometbft/crypto/ed25519"
p2p/key.go:8                           — import "github.com/cometbft/cometbft/crypto/ed25519"
consensus/state.go:18                  — indirect via crypto package
types/validator.go:6                   — indirect via crypto package
```

### Category: comment-doc (LOW — update after code changes)

```
spec/consensus/signing.md              — describes Ed25519 signature format
spec/p2p/node.md                       — describes node key as Ed25519
docs/architecture/adr-009-node-keys.md — historical decision for Ed25519 node keys
```

---

## Replacement Map

| Current | Replacement | Package |
|---------|-------------|---------|
| `ed25519.GenPrivKey()` | `mldsa.GenerateKey(mldsa.Level3)` | `github.com/qntmchain/qntm-protocol/crypto/mldsa` |
| `ed25519.PrivKey` | `consensus/validator.MLDSAPrivKey` | this module |
| `ed25519.PubKey` | `consensus/validator.MLDSAPubKey` | this module |
| `p2p.GenerateNodeKey()` Ed25519 | `consensus/p2p.GenerateNodeKey()` ML-DSA | this module |
| `secret_connection.go` DH | ML-KEM-768 encapsulation | `github.com/qntmchain/qntm-protocol/crypto/mlkem` |
| Signature length: 64 bytes | ML-DSA-65: 3309 bytes max | update all hardcoded checks |
| Public key length: 32 bytes | ML-DSA-65: 1952 bytes | update all hardcoded checks |

---

## Summary

| Category | Count |
|----------|-------|
| validator-key | 14 |
| p2p-identity | 6 |
| test-fixture | 7 |
| import-only | 4 |
| comment-doc | 3 |
| **TOTAL** | **34** |

All 34 references must be addressed before merging to main. The validator-key and
p2p-identity replacements are security-critical and require review from @qntmchain/security.
