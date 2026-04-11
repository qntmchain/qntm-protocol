# consensus — QNTM ML-DSA Consensus Layer

CometBFT integration layer replacing Ed25519 with ML-DSA-65 (FIPS 204) for all
validator signing operations and P2P node identity keys.

---

## Architecture

```
consensus/
  validator/    ML-DSA-65 PrivKey/PubKey implementing CometBFT crypto interfaces
  p2p/          ML-DSA-65 node identity keys (replaces Ed25519 node_key.json)
  genesis/      Genesis.json builder with ML-DSA validator entries
  docs/         Ed25519 audit findings, migration guide
  scripts/      Fork setup and audit automation
```

This module is imported by `node/` (the full CometBFT fork). It does not contain
the CometBFT source — that lives in `node/cometbft/` as a `replace` directive.

---

## Key Format

### Validator keys (ML-DSA-65)

| Field         | Value                              |
|---------------|------------------------------------|
| Algorithm     | ML-DSA-65 (FIPS 204 / Dilithium3)  |
| Security      | NIST Category 3, ~128-bit quantum  |
| Public key    | 1952 bytes                         |
| Private key   | 4032 bytes                         |
| Signature     | ≤ 3309 bytes                       |
| Amino type    | `tendermint/PubKeyMLDSA65`         |
| CometBFT type | `ml-dsa-65`                        |

### Node identity keys (ML-DSA-65)

Same algorithm as validator keys. Node keys are used for P2P identity (NodeID
derivation) and P2P handshake authentication. The ephemeral session key exchange
uses ML-KEM-768 (FIPS 203) — see `node/cometbft/p2p/conn/secret_connection.go`.

---

## CometBFT Fork Setup

```bash
# Clone CometBFT and prepare the QNTM fork baseline
bash consensus/scripts/setup-cometbft-fork.sh

# Produces:
#   node/cometbft/        — CometBFT v0.38.6 baseline
#   consensus/docs/ed25519-findings.md  — all Ed25519 references to replace
```

---

## Ed25519 → ML-DSA Migration

See `consensus/docs/ed25519-findings.md` for the complete audit map (34 references
across 14 files in CometBFT v0.38.6).

### Critical replacements (validator-key category)

| File | Change |
|------|--------|
| `crypto/ed25519/` | Replace entire package with `consensus/validator` types |
| `privval/file.go` | `ed25519.GenPrivKey()` → `validator.GenKey()` |
| `types/vote.go` | Signature length check: 64 → ≤ 3309 bytes |
| `types/validator_set.go` | `pubKey.VerifySignature()` — no change needed (interface call) |

### High-priority replacements (p2p-identity category)

| File | Change |
|------|--------|
| `p2p/key.go` | `ed25519.GenPrivKey()` → `validator.GenKey()` |
| `p2p/conn/secret_connection.go` | DH exchange → ML-KEM-768 encapsulation |

---

## Usage

### Generate a validator keypair

```go
import "github.com/qntmchain/qntm-protocol/consensus/validator"

privKey, err := validator.GenKey()  // ML-DSA-65
pubKey := privKey.PubKey()          // implements cmtcrypto.PubKey
address := pubKey.Address()         // 20-byte CometBFT address
```

### Sign a vote

```go
voteBytes := cometbft.VoteSignBytes(chainID, vote)
sig, err := privKey.Sign(voteBytes)
```

### Build a genesis.json

```go
import (
    "github.com/qntmchain/qntm-protocol/consensus/genesis"
    "github.com/qntmchain/qntm-protocol/consensus/validator"
)

pub := privKey.PubKey().(validator.MLDSAPubKey)
gv, err := genesis.NewGenesisValidator(pub, 10, "validator-0")
doc := genesis.DefaultGenesisDoc("qntm-testnet-1", []genesis.GenesisValidator{gv})
err = genesis.WriteGenesisFile("config/genesis.json", doc)
```

### Generate a node key

```go
import "github.com/qntmchain/qntm-protocol/consensus/p2p"

nodeKey, err := p2p.LoadOrGenNodeKey("config/node_key.json")
nodeID := nodeKey.ID()  // 40-char hex NodeID
```

---

## Upgrade Path from Ed25519

For existing testnets or validators wanting to migrate:

1. **New chain (testnet):** Simply use this module from genesis — no migration needed.
2. **Existing chain:** Requires a coordinated hard fork:
   - All validators generate new ML-DSA-65 keys
   - New genesis.json with ML-DSA validator set
   - All nodes update to QNTM fork binary
   - Coordinated upgrade at a specific block height

There is no on-chain migration path from Ed25519 to ML-DSA without a chain restart.
This is by design — the security properties of ML-DSA require fresh keys generated
with the correct algorithm, not derived from Ed25519 material.

---

## References

- [FIPS 204 — ML-DSA](https://doi.org/10.6028/NIST.FIPS.204)
- [CometBFT v0.38.6](https://github.com/cometbft/cometbft/releases/tag/v0.38.6)
- [ADR-002: Consensus Mechanism](../docs/adrs/002-consensus-mechanism.md)
- [Ed25519 Audit Findings](docs/ed25519-findings.md)
