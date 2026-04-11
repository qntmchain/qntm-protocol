# QNTM Testnet Guide

**Chain ID:** `qntm-testnet-1`

---

## Public Endpoints

| Service | URL |
|---------|-----|
| RPC | `https://rpc.testnet.qntmchain.ai` |
| REST API | `https://api.testnet.qntmchain.ai` |
| gRPC | `grpc.testnet.qntmchain.ai:9090` |
| Faucet | `https://faucet.testnet.qntmchain.ai` |
| Block Explorer | `https://explorer.testnet.qntmchain.ai` |

---

## Get Testnet Tokens (Faucet)

100 QNTM per GitHub account per day.

```bash
# Via browser:
open https://faucet.testnet.qntmchain.ai

# Via API (after browser auth):
curl "https://faucet.testnet.qntmchain.ai/request?address=qntm1..."
```

---

## Run Locally with Docker

The fastest way to run a local QNTM testnet is with Docker Compose.

### Prerequisites
- Docker 24+ and Docker Compose v2
- 8 GB RAM, 20 GB disk

### Start a local 3-node testnet

```bash
git clone https://github.com/qntmchain/qntm-protocol.git
cd qntm-protocol

# First-time setup (generates genesis, keys, peer config)
bash infra/docker/init-testnet.sh

# Copy and fill in required env vars
cp infra/docker/.env.example infra/docker/.env
# Edit .env: set GITHUB_CLIENT_ID, GITHUB_CLIENT_SECRET, FAUCET_MNEMONIC

# Start everything
docker compose -f infra/docker/docker-compose.yml up -d

# Check status
docker compose -f infra/docker/docker-compose.yml logs -f validator-0
```

After startup (~60 seconds):
- RPC: `http://localhost:26657`
- Faucet: `http://localhost:8080`
- Explorer: `http://localhost:3000`

### Services

| Container | Port | Purpose |
|-----------|------|---------|
| `qntm-validator-0` | 26657 | Primary RPC |
| `qntm-validator-1` | 26667 | Secondary RPC |
| `qntm-validator-2` | 26677 | Tertiary RPC |
| `qntm-faucet` | 8080 | Token faucet |
| `qntm-postgres` | — | Faucet rate limit DB |
| `qntm-explorer` | 3000 | Block explorer |

### Stop

```bash
docker compose -f infra/docker/docker-compose.yml down

# Remove all data (full reset):
docker compose -f infra/docker/docker-compose.yml down -v
```

---

## Connect qntmd to Testnet

```bash
# Configure your node to connect to testnet
qntmd config chain-id qntm-testnet-1
qntmd config node https://rpc.testnet.qntmchain.ai

# Check connection
qntmd status
```

---

## Create a Testnet Account

```bash
# Generate a new FN-DSA-512 keypair
qntmd keys add mykey --algo fn-dsa-512

# Shows:
# - name: mykey
# - address: qntm1...
# - pubkey: {"@type":"/qntmchain.crypto.v1.PubKeyFNDSA512","key":"..."}
# - mnemonic: "word word word ..."  ← SAVE THIS

# Get testnet tokens
# Visit: https://faucet.testnet.qntmchain.ai?address=<your-qntm1...>
```

---

## Send a Transaction

```bash
# Send 10 QNTM to another address
qntmd tx bank send \
  mykey \
  qntm1<recipient> \
  10000000uqntm \
  --chain-id qntm-testnet-1 \
  --fees 1000uqntm

# Query balance
qntmd query bank balances qntm1<your-address>
```

---

## Deploy a Smart Contract (EVM)

QNTM is EVM-compatible. Use standard Ethereum tooling:

```bash
# Using Hardhat — point to QNTM testnet
npx hardhat compile
npx hardhat run scripts/deploy.js --network qntm_testnet

# hardhat.config.js:
# networks: {
#   qntm_testnet: {
#     url: "https://rpc.testnet.qntmchain.ai",
#     chainId: 7777,  // QNTM EVM chain ID
#   }
# }
```

See [contracts/](../../contracts/) for example ERC-20 and ERC-721 deployments.

---

## Become a Testnet Validator

See the [Validator Guide](validator-guide.md) for full instructions.

Quick version:
1. Run a synced full node (Docker or bare metal)
2. Generate validator key: `qntmd tendermint gen-validator`
3. Get 1+ QNTM from faucet
4. Submit `create-validator` transaction

---

## Known Testnet Limitations

- **Not production.** Testnet tokens have no value.
- **May reset.** Testnet may be reset at any time as the protocol is developed.
- **Large signatures.** FN-DSA and ML-DSA signatures are 10–50x larger than secp256k1.
  Transactions may feel slower than Ethereum; this is expected.
- **Faucet limits.** 100 QNTM/day per GitHub account.
