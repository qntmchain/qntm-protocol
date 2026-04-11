# ADR-004: Account Address Format

**Status:** Accepted
**Date:** 2026-04-10

---

## Context

QNTM accounts need a canonical address format that is: (a) compatible with Cosmos SDK tooling,
(b) distinguishable from Ethereum and Cosmos Hub addresses, and (c) derived from PQC public keys.

## Decision

**bech32 encoding with HRP "qntm", derived from ML-DSA-65 public key via SHA-256.**

```
address = bech32("qntm", SHA-256(ml_dsa_65_pubkey)[:20])
```

This produces addresses like: `qntm1qxecm6qvkpgapvxaqxp3t5q58zn74m8xsjaxf9`

**Derivation steps:**
1. Generate ML-DSA-65 keypair (1952-byte public key)
2. Compute SHA-256 of the public key
3. Take the first 20 bytes (160-bit address)
4. bech32-encode with "qntm" as the human-readable part

**Why SHA-256 and not a different hash?**

Cosmos SDK uses `tmhash.SumTruncated` (SHA-256[:20]) for all address derivation. Using the
same hash function maintains compatibility with existing Cosmos SDK address utilities.

**Why 20 bytes?**

20-byte addresses (160-bit) are the Cosmos SDK and Ethereum convention. Collision resistance
of 160 bits is sufficient against classical and quantum adversaries for address derivation.
(Note: birthday attack on 160-bit addresses requires ~2^80 operations — well beyond practical
quantum advantage for this specific operation.)

**Why "qntm" HRP?**

- "cosmos" is used by Cosmos Hub — avoid confusion
- "qntm" is unique, brand-consistent, and short (4 chars, minimises address length overhead)
- Registered with the Cosmos HRP registry to prevent collision with other chains

## Consequences

- QNTM addresses are 43-48 characters: `qntm1` + 38-43 bech32 chars
- Longer than Ethereum addresses (42 chars) but same as Cosmos addresses
- Not compatible with Ethereum address format — separate address space
- Tooling must support "qntm" HRP (not "cosmos")
- ML-DSA-65 pubkey (1952 bytes) is NOT embedded in the address — only a hash
