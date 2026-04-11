# ADR-003: EVM Compatibility Approach

**Status:** Accepted
**Date:** 2026-04-10

---

## Context

QNTM needs EVM compatibility to attract Solidity developers and existing DeFi protocols.
The question is how to integrate EVM execution into a Cosmos SDK chain.

## Decision

**Use Ethermint (evmos/ethermint) for EVM execution. Do not fork it.**

Ethermint provides a Cosmos SDK module (`x/evm`) that embeds go-ethereum's EVM.
It handles EIP-1559 fee mechanics, Ethereum JSON-RPC compatibility, and EVM state management.

QNTM's PQC enforcement sits at the Cosmos SDK AnteHandler layer — above Ethermint.
The EVM execution layer receives transactions with a standard `msg.sender` address,
completely unaware of the PQC signature at the outer layer.

**Why not a custom EVM?**

| Approach | Assessment |
|----------|-----------|
| Custom EVM from scratch | 12+ months, high risk, no ecosystem |
| Fork Ethermint | Same codebase cost, more maintenance burden |
| Besu / Geth plugin | Not Cosmos SDK compatible |
| Polygon CDK | Requires Polygon infrastructure dependencies |
| **Ethermint (import as module)** | Battle-tested, evmos uses in production, < 1 month integration |

**Why not modify the EVM for PQC?**

The EVM uses ECDSA `ecrecover` for contract-level signature verification (e.g., EIP-712).
Modifying this would break all existing Solidity contracts that use `ecrecover`.

Decision: The EVM layer stays classical. PQC is enforced at the Cosmos SDK outer layer.
This is the correct layering — the quantum threat is to key compromise, not to smart contract
execution. A transaction signed with a quantum-safe key (FN-DSA-512 outer layer) that then
executes an ECDSA `ecrecover` inside the EVM is still quantum-safe at the account ownership level.

## Consequences

- All existing Ethereum/Solidity tooling works (Hardhat, Foundry, MetaMask, ethers.js)
- `msg.sender` in Solidity is a standard Ethereum address derived from the EVM signing key
- EVM chain ID: 7777 (not a registered mainnet chainId — to be changed for mainnet)
- JSON-RPC endpoint: compatible with MetaMask and all Ethereum wallets
- EVM transactions are wrapped in Cosmos SDK transactions signed with FN-DSA-512
