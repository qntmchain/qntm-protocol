# ADR-005: License Selection

**Status:** Accepted
**Date:** 2026-04-10

---

## Context

QNTM is open-source. The license choice affects: adoption, patent risk, and the ability of
builders to create proprietary applications on top of the protocol.

## Decision

**Apache 2.0 for the protocol. MIT for tools and smart contracts.**

| Component | License | Rationale |
|-----------|---------|-----------|
| node/ | Apache 2.0 | Patent grant, Cosmos SDK convention |
| consensus/ | Apache 2.0 | Patent grant for ML-DSA/Falcon implementations |
| crypto/ | Apache 2.0 | Critical: patent grant for lattice cryptography |
| wallet/go, wallet/typescript | Apache 2.0 | Consistent, patent protection for SDK users |
| contracts/ | MIT | Maximum DeFi composability, no patent risk for EVM |
| tools/ (btc-checker, faucet) | MIT | Maximum adoption for developer tools |

**Why Apache 2.0 instead of MIT for the protocol?**

Apache 2.0 includes an explicit patent grant clause:

> "Subject to the terms and conditions of this License, each Contributor hereby grants to You
> a perpetual, worldwide, non-exclusive, no-charge, royalty-free, irrevocable (except as stated
> in this section) patent license..."

This matters for PQC. Lattice-based cryptography (Dilithium, Kyber, Falcon) has a **non-trivial
patent landscape**:

- Ducas et al. (Dilithium/ML-DSA): multiple patent filings by CWI/IBM
- Fouque et al. (Falcon/FN-DSA): patent filings in multiple jurisdictions
- Bos et al. (Kyber/ML-KEM): patent filings by NXP/ARM/CWI

MIT does not provide a patent grant. A developer using the QNTM crypto/ library under MIT
has no explicit patent license — they could theoretically be sued for implementing Dilithium.
Under Apache 2.0, every contributor grants users a royalty-free patent license.

**Why MIT for contracts?**

Smart contracts in the EVM ecosystem are almost universally MIT-licensed (OpenZeppelin,
Uniswap v1/v2, Compound). GPL would contaminate downstream DeFi protocols.
Contracts have no lattice patent exposure — they're Solidity, not PQC implementations.

**Why not GPL?**

GPL requires derivative works to also be GPL. This would prevent:
- Validators from keeping their monitoring and operations tooling proprietary
- Wallet providers from building closed-source wallets on the SDK
- DeFi protocols from deploying under different licenses

GPL adoption for a blockchain protocol would kill adoption. Apache 2.0 maintains openness
while allowing proprietary downstream use — the correct tradeoff for a protocol that must
be widely adopted to succeed.

## Consequences

- All contributors implicitly grant patent licenses under Apache 2.0
- Downstream developers can build proprietary applications without GPL contamination
- The patent grant specifically protects lattice cryptography implementations
- Cosmos SDK convention is respected (Cosmos SDK itself is Apache 2.0)
