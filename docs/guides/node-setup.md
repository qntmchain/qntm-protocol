# QNTM Node Setup Guide

This guide walks you through setting up a QNTM full node on the testnet.

## System Requirements

| Component | Minimum | Recommended |
|-----------|---------|-------------|
| CPU | 4 cores (ARM64 or x86_64) | 8 cores |
| RAM | 8 GB | 16 GB |
| Disk | 100 GB SSD | 500 GB NVMe |
| Network | 100 Mbps | 1 Gbps |
| OS | Ubuntu 22.04 LTS | Ubuntu 22.04 LTS |

**Note on signature sizes:** ML-DSA and FN-DSA signatures are larger than Ed25519 (2–4 KB vs 64 bytes). This increases block size and bandwidth requirements. Plan for ~3x the bandwidth of a comparable Cosmos SDK chain.

---

## 1. Install liboqs

QNTM requires liboqs for PQC operations. This must be installed before building qntmd.

```bash
sudo apt-get update
sudo apt-get install -y cmake ninja-build libssl-dev

git clone --depth 1 https://github.com/open-quantum-safe/liboqs /tmp/liboqs
cmake -S /tmp/liboqs -B /tmp/liboqs/build \
  -GNinja \
  -DCMAKE_INSTALL_PREFIX=/usr/local \
  -DBUILD_SHARED_LIBS=ON \
  -DOQS_BUILD_ONLY_LIB=ON
sudo cmake --build /tmp/liboqs/build --target install
sudo ldconfig
```

## 2. Install Go

```bash
wget https://go.dev/dl/go1.22.4.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.22.4.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
go version  # should print go1.22.4
```

## 3. Build qntmd

```bash
git clone https://github.com/qntmchain/qntm-protocol.git
cd qntm-protocol/node
go build ./cmd/qntmd
sudo mv qntmd /usr/local/bin/
qntmd version
```

## 4. Initialize the Node

```bash
qntmd init <your-moniker> --chain-id qntm-testnet-1
# Creates ~/.qntmd/ with config/, data/ directories
```

## 5. Download Genesis

```bash
curl -o ~/.qntmd/config/genesis.json \
  https://testnet.qntmchain.ai/genesis.json

# Verify the genesis hash
sha256sum ~/.qntmd/config/genesis.json
# Expected: (published at testnet.qntmchain.ai/genesis-hash.txt)
```

## 6. Configure Peers

```bash
# Edit ~/.qntmd/config/config.toml
# Set persistent_peers to the seed nodes:
sed -i 's/persistent_peers = ""/persistent_peers = "SEED_NODE_IDS@testnet.qntmchain.ai:26656"/' \
  ~/.qntmd/config/config.toml
```

## 7. Configure systemd

```bash
sudo tee /etc/systemd/system/qntmd.service << EOF
[Unit]
Description=QNTM Node
After=network-online.target

[Service]
User=$USER
ExecStart=/usr/local/bin/qntmd start
Restart=on-failure
RestartSec=5s
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
EOF

sudo systemctl daemon-reload
sudo systemctl enable qntmd
sudo systemctl start qntmd
```

## 8. Verify Node is Running

```bash
# Check sync status
qntmd status | jq .sync_info

# Check node ID
qntmd tendermint show-node-id

# Follow logs
journalctl -fu qntmd -n 100
```

---

## Firewall Configuration

```bash
# P2P port (required for peer connections)
sudo ufw allow 26656/tcp

# RPC port (optional — open only if you want public RPC)
# sudo ufw allow 26657/tcp

# gRPC port (optional)
# sudo ufw allow 9090/tcp

sudo ufw enable
```

---

## Node Key

Your node's ML-DSA-65 identity key is at `~/.qntmd/config/node_key.json`.
**Back this up.** Losing it means your node's NodeID changes and peers lose track of you.

The node key is **not** the same as your validator key. The validator key (`priv_validator_key.json`) is the key that signs blocks and votes.

---

## Troubleshooting

**`qntmd: error while loading shared libraries: liboqs.so`**
liboqs is not on the library path. Run `sudo ldconfig` after installing liboqs.

**`panic: failed to load latest version`**
The database is corrupt. Stop the node, run `qntmd unsafe-reset-all`, then restart.

**Peer connection errors**
Ensure port 26656 is open. Check that `persistent_peers` is set correctly in `config.toml`.

**High memory usage**
ML-DSA and FN-DSA operations use more memory than classical crypto. 8 GB minimum, 16 GB recommended for a validator.
