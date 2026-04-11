# QNTM Protocol Specification

**Version:** 0.1.0-testnet
**Chain ID:** qntm-testnet-1
**Last updated:** 2026-04-10

This document specifies the QNTM blockchain protocol — consensus mechanism, transaction
format, address format, and PQC integration points.

---

## Overview

QNTM is a layer-1 blockchain with:
- **BFT consensus** via CometBFT (ML-DSA-65 validator keys)
- **EVM execution** via Ethermint (full Solidity/Vyper contract support)
- **PQC-only signatures** (FN-DSA-512 for transactions, ML-DSA-65 for validators)
- **PQC key exchange** (ML-KEM-768 for P2P node connections)

No classical cryptography (ECDSA, Ed25519, X25519) is used in any security-critical path.

---

## 1. Consensus

### Algorithm

CometBFT BFT (Tendermint variant) with 2/3+ honest validators required for liveness and safety.

**Finality:** Deterministic — a committed block is irreversible. No forks.
**Block time:** Target 5 seconds (configurable in config.toml).
**Validator set:** Up to 100 active validators (configurable via governance).

### Validator Keys

Every validator holds two keys:

| Key | Algorithm | Purpose |
|-----|-----------|---------|
| Validator key | ML-DSA-65 (FIPS 204) | Sign prevotes, precommits, proposals |
| Node identity key | ML-DSA-65 (FIPS 204) | P2P identity (NodeID derivation) |

The validator key is **hot** (signs every block). Validators should use a remote signer (KMS).

### Signature Format

Validator signatures are ML-DSA-65 raw signatures (DER-free, FIPS 204 format).
Maximum size: 3309 bytes per signature.

At 100 validators, a commit contains up to ~330 KB of signatures per block.

### Voting Power

Validators' voting power is proportional to staked QNTM. Minimum self-delegation: 1 QNTM.

---

## 2. Transaction Format

QNTM uses Cosmos SDK transaction format (protobuf-encoded).

### TxBody

```
TxBody {
  messages: [Any]      // Cosmos SDK messages (MsgSend, EVM tx, etc.)
  memo: string         // optional memo (max 256 bytes)
  timeout_height: uint64
}
```

### AuthInfo

```
AuthInfo {
  signer_infos: [{
    public_key: {
      type: "/qntmchain.crypto.v1.PubKeyFNDSA512"
      key: <897-byte FN-DSA-512 public key, base64>
    }
    mode_info: SIGN_MODE_DIRECT
  }]
  fee: {
    amount: [{denom: "uqntm", amount: "1000"}]
    gas_limit: 200000
  }
}
```

### Signatures

FN-DSA-512 (Falcon-512, FIPS 206) signature over the SignDoc bytes.
Variable length: ≤666 bytes per signer.

### SignDoc (what is signed)

```
SignDoc {
  body_bytes: <serialised TxBody>
  auth_info_bytes: <serialised AuthInfo>
  chain_id: "qntm-testnet-1"
  account_number: uint64
  sequence: uint64
}
```

### Mempool Validation

The AnteHandler rejects transactions before mempool entry if:
- Any signer uses an algorithm other than FN-DSA-512
- Signature length > 666 bytes
- Missing public key
- Account sequence is incorrect

---

## 3. Account Address Format

```
address = bech32("qntm", SHA-256(ml_dsa_65_pubkey)[:20])
```

- Human-readable part (HRP): `qntm`
- Address data: first 20 bytes of SHA-256(public key)
- Encoding: bech32 (RFC 4648 variant)
- Example: `qntm1qxecm6qvkpgapvxaqxp3t5q58zn74m8xsjaxf9`

The address is derived from the account's ML-DSA-65 public key (identity key), not the
FN-DSA-512 signing key. This distinction matters when an account uses separate identity
and signing keys.

---

## 4. P2P Networking

### Node Identity

Each node has an ML-DSA-65 node key stored in `config/node_key.json`.

NodeID = `hex(tmhash.SumTruncated(ml_dsa_65_pubkey))`

### Session Key Establishment (SecretConnection)

Replaces CometBFT's X25519 DH with ML-KEM-768:

1. Initiator generates ephemeral ML-KEM-768 keypair → sends public key (1184 bytes)
2. Responder encapsulates → sends ciphertext (1088 bytes)  
3. Initiator decapsulates → both derive 32-byte shared secret
4. Session keys: `HKDF-SHA3-256(sharedSecret, nonce, "qntm-p2p-v1")`
5. All subsequent messages encrypted with ChaCha20-Poly1305

---

## 5. Token

| Parameter | Value |
|-----------|-------|
| Name | QNTM |
| Base denomination | uqntm (micro-QNTM) |
| Precision | 6 decimal places (Cosmos SDK layer) |
| EVM precision | 18 decimal places (wei-equivalent) |
| Conversion | 1 QNTM = 10^6 uqntm = 10^18 attoQNTM |
| Initial supply | TBD (governance vote before mainnet) |

---

## 6. EVM Compatibility

QNTM embeds Ethermint for EVM execution.

| Parameter | Value |
|-----------|-------|
| EVM chain ID | 7777 (testnet) |
| JSON-RPC | eth_*, net_*, web3_* standard methods |
| Solidity | v0.8.x and below |
| Vyper | Supported via go-ethereum EVM |
| Precompiles | Standard Ethereum precompiles (0x1–0x9) |

EVM transactions (`eth_sendRawTransaction`) are wrapped in Cosmos SDK transactions.
The outer Cosmos SDK transaction is signed with FN-DSA-512.
The inner EVM transaction carries the standard ECDSA signature for `ecrecover` compatibility.

---

## 7. Genesis

The testnet genesis (qntm-testnet-1) includes:
- 3 initial validators with ML-DSA-65 keys
- Faucet address pre-funded with 1,000,000 QNTM
- `PubKeyTypes: ["tendermint/PubKeyMLDSA65"]` — Ed25519 and secp256k1 validators rejected

---

## 8. Upgrade Path

No planned hard forks for testnet. When mainnet-ready:
1. Final algorithm parameter review
2. External audit (Trail of Bits or NCC Group)
3. Signed genesis with audited binaries
4. SBOM and OpenTimestamps provenance

Any changes to consensus parameters require governance proposals (≥2/3 validator vote).
