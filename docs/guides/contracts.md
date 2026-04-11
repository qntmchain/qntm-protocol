# Deploying Smart Contracts to QNTM

QNTM is EVM-compatible via Ethermint. Any Solidity or Vyper contract that runs on
Ethereum runs on QNTM without modification.

---

## Prerequisites

- Node.js 18+
- A QNTM testnet account with funds (see [testnet guide](testnet.md))

---

## Setup

```bash
git clone https://github.com/qntmchain/qntm-protocol.git
cd qntm-protocol/contracts
npm install
```

---

## Chain configuration

QNTM EVM parameters:

| Parameter | Value |
|-----------|-------|
| Chain ID | 7777 |
| RPC URL | https://rpc.testnet.qntmchain.ai |
| Currency | QNTM (18 decimals) |
| Block time | ~5 seconds |
| Block gas limit | 30,000,000 |

MetaMask setup:
1. Add Network → Custom RPC
2. Network name: QNTM Testnet
3. RPC URL: https://rpc.testnet.qntmchain.ai
4. Chain ID: 7777
5. Symbol: QNTM

---

## Compile contracts

```bash
npm run compile
# Artifacts in: contracts/artifacts/
# TypeChain types in: contracts/typechain-types/
```

---

## Run tests

```bash
npm test
# Tests run against Hardhat's local EVM (no node required)
```

---

## Deploy to testnet

```bash
export DEPLOYER_PRIVATE_KEY=0x...  # your EVM private key
npm run deploy:testnet
```

Or against local Docker testnet:
```bash
npm run deploy:docker
```

---

## Security scan (Slither)

```bash
pip install slither-analyzer
npm run slither
# Output: slither-report.md
# Fix all High and Critical findings before deploying to mainnet
```

---

## Verify on explorer

```bash
export EXPLORER_API_KEY=your_key
npx hardhat verify --network qntm_testnet <CONTRACT_ADDRESS> <CONSTRUCTOR_ARGS>
```

---

## Writing contracts for QNTM

QNTM's EVM is standard. No special APIs or precompiles are needed.

One difference from Ethereum: QNTM transactions are signed with **FN-DSA-512**
at the Cosmos SDK layer. The EVM layer sees a standard `msg.sender` address.
Your contracts don't need to know anything about PQC.

Use standard OpenZeppelin contracts — they work without modification:
```solidity
import "@openzeppelin/contracts/token/ERC20/ERC20.sol";
import "@openzeppelin/contracts/token/ERC721/ERC721.sol";
import "@openzeppelin/contracts/access/Ownable.sol";
```
