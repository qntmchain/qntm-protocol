# node — QNTM Core Blockchain

The QNTM blockchain node binary (`qntmd`) — a Cosmos SDK application with:
- CometBFT (ML-DSA fork) for BFT consensus
- Ethermint for full EVM compatibility (Solidity/Vyper)
- FN-DSA-512 transaction signing (replaces secp256k1/Ed25519)
- ML-KEM-768 P2P session encryption (replaces X25519)

---

## Architecture

```
qntmd
├── cmd/qntmd/         Entry point — Cobra CLI
├── app/               Application wiring (Cosmos SDK BaseApp + Ethermint)
├── ante/              AnteHandler — PQC signature enforcement
├── tx/                FN-DSA-512 transaction signing primitives
├── address/           QNTM bech32 address derivation (qntm1...)
├── config/            Chain parameters, genesis config, P2P config
└── cometbft/          CometBFT fork with ML-DSA patches (see setup script)
```

**Dependency chain:** `node/` → `consensus/` → `crypto/`

---

## PQC Cryptography

| Operation | Algorithm | FIPS | Details |
|-----------|-----------|------|---------|
| Transaction signing | FN-DSA-512 (Falcon) | 206 | Compact signatures (≤666B) |
| Validator signing | ML-DSA-65 (Dilithium) | 204 | Deterministic, 1952B pubkey |
| P2P key exchange | ML-KEM-768 (Kyber) | 203 | Replaces X25519 DH |
| Node identity | ML-DSA-65 | 204 | NodeID from pubkey hash |

Classical algorithms (Ed25519, secp256k1, X25519) are **disabled** at the AnteHandler
and P2P layer. Transactions using classical signatures are rejected before entering
the mempool.

---

## Build

```bash
# Install liboqs (CGO dependency — see docs/guides/node-setup.md)
sudo apt-get install liboqs-dev  # Ubuntu

# Build
cd node
go build ./cmd/qntmd

# Verify
./qntmd version
```

---

## Quick Start (Testnet)

```bash
# Initialize
qntmd init my-node --chain-id qntm-testnet-1

# Get genesis
curl -o ~/.qntmd/config/genesis.json https://testnet.qntmchain.ai/genesis.json

# Start
qntmd start
```

Full setup guide: [docs/guides/node-setup.md](../docs/guides/node-setup.md)
Validator guide: [docs/guides/validator-guide.md](../docs/guides/validator-guide.md)

---

## Key Files

```
~/.qntmd/
  config/
    genesis.json              chain genesis (includes ML-DSA validator keys)
    config.toml               node configuration
    app.toml                  application configuration
    priv_validator_key.json   ML-DSA-65 validator key — KEEP SECRET
    node_key.json             ML-DSA-65 node identity key — back up
    addrbook.json             discovered peers
  data/
    blockstore.db             block data
    state.db                  consensus state
    application.db            application state
```

---

## Token

| Parameter | Value |
|-----------|-------|
| Ticker | QNTM |
| Base denom | uqntm (micro-QNTM) |
| EVM decimals | 18 (wei-equivalent) |
| Cosmos decimals | 6 |
| Initial supply | TBD at mainnet |
| Chain ID (testnet) | qntm-testnet-1 |
| Address prefix | qntm1... |

---

## References

- [Node Setup Guide](../docs/guides/node-setup.md)
- [Validator Guide](../docs/guides/validator-guide.md)
- [consensus/ — ML-DSA CometBFT integration](../consensus/README.md)
- [crypto/ — PQC algorithm wrappers](../crypto/README.md)
- [ADR-002: Consensus Mechanism](../docs/adrs/002-consensus-mechanism.md)
- [ADR-003: EVM Compatibility](../docs/adrs/003-evm-compatibility.md)
