# QNTM Validator Guide

This guide covers setting up and operating a QNTM validator node.

**Prerequisites:** Complete the [Node Setup Guide](node-setup.md) first.

---

## Key Architecture

QNTM validators use two separate key types:

| Key | Algorithm | Purpose | File |
|-----|-----------|---------|------|
| Validator key | ML-DSA-65 (FIPS 204) | Sign blocks, votes, proposals | `priv_validator_key.json` |
| Node identity key | ML-DSA-65 (FIPS 204) | P2P identity (NodeID) | `node_key.json` |
| Signing key (users) | FN-DSA-512 (FIPS 206) | Sign transactions | managed by wallet |

The validator key is **hot** (needed for every block). Protect it accordingly:
- Never expose it via RPC or API
- Use a remote signer (KMS) for production validators
- Back it up offline immediately after generation

---

## 1. Generate Validator Key

```bash
# Key is auto-generated on first start, or:
qntmd tendermint gen-validator

# View your validator public key
qntmd tendermint show-validator
# Output: {"@type":"/qntmchain.crypto.v1.PubKeyMLDSA65","key":"<base64>"}

# View your validator address (derived from the ML-DSA-65 public key)
qntmd tendermint show-address
# Output: qntmvaloper1...
```

**Key location:** `~/.qntmd/config/priv_validator_key.json`

**Backup immediately:**
```bash
cp ~/.qntmd/config/priv_validator_key.json /secure-offline-location/
```

---

## 2. Fund Your Account

You need QNTM tokens to stake. On testnet:

```bash
# Get your account address
qntmd keys add mykey --algo fn-dsa-512
# Output: qntm1...

# Request testnet tokens from the faucet
curl "https://faucet.qntmchain.ai/request?address=qntm1..."
# Drip: 100 QNTM per day per GitHub account
```

---

## 3. Create Validator

Once the node is synced and you have QNTM tokens:

```bash
qntmd tx staking create-validator \
  --amount=1000000uqntm \
  --pubkey=$(qntmd tendermint show-validator) \
  --moniker="<your-validator-name>" \
  --chain-id=qntm-testnet-1 \
  --commission-rate="0.10" \
  --commission-max-rate="0.20" \
  --commission-max-change-rate="0.01" \
  --min-self-delegation="1" \
  --from=mykey \
  --gas=auto \
  --fees=1000uqntm
```

---

## 4. Monitor Your Validator

```bash
# Check validator status
qntmd query staking validator $(qntmd tendermint show-address)

# Check if in active set
qntmd query staking validators --status BOND_STATUS_BONDED | grep <your-moniker>

# Check signing info (missed blocks, jailed status)
qntmd query slashing signing-info $(qntmd tendermint show-validator)

# Check recent votes (last 100 blocks)
qntmd query slashing signing-info $(qntmd tendermint show-validator) --height=-1
```

---

## 5. Remote Signer (KMS) — Production Only

For production validators, never run the validator key on the same machine as the node. Use a remote signer:

```bash
# tmkms supports custom key types — QNTM fork adds ML-DSA-65 support
# See: https://github.com/iqlusioninc/tmkms (QNTM fork in progress)

# Placeholder config in ~/.qntmd/config/config.toml:
# priv_validator_laddr = "tcp://0.0.0.0:26658"
```

---

## 6. Upgrade Key (if key is compromised)

If your validator key is compromised:

1. Immediately unjail your validator (if jailed):
   ```bash
   qntmd tx slashing unjail --from=mykey --chain-id=qntm-testnet-1
   ```

2. Generate a new ML-DSA-65 validator key:
   ```bash
   qntmd tendermint gen-validator --home=/tmp/new-validator
   ```

3. Submit an edit-validator transaction with the new pubkey:
   ```bash
   qntmd tx staking edit-validator \
     --new-pubkey=$(cat /tmp/new-validator/config/priv_validator_key.json | jq -r .pub_key) \
     --from=mykey --chain-id=qntm-testnet-1
   ```

4. Replace the key file and restart the node.

---

## Security Hardening

### Firewall
Expose only what is needed:
```bash
sudo ufw allow 26656/tcp   # P2P — required
sudo ufw deny 26657/tcp    # RPC — deny unless you need public RPC
sudo ufw deny 1317/tcp     # REST API — deny in production
```

### Key storage
```
~/.qntmd/config/
  priv_validator_key.json  ← NEVER expose, back up offline
  node_key.json            ← back up, can be regenerated
  config.toml              ← public config
  genesis.json             ← public
```

### Double-sign protection
CometBFT has built-in double-sign protection. Never run two validators
with the same key simultaneously — this results in permanent slashing.

---

## Slashing Conditions

| Condition | Penalty | Jail |
|-----------|---------|------|
| Downtime (miss >5% blocks in 10k block window) | 0.01% stake | Yes (unjailable) |
| Double sign | 5% stake | Yes (tombstoned — permanent) |

Tombstoned validators cannot be unjailed. Generate a new key and create a new validator.
