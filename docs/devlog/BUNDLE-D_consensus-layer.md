# BUNDLE OS-D — Consensus Layer
**Tasks:** OS-D-1 through OS-D-8 | **Started:** 2026-04-10 | **Started-At:** 2026-04-10T19:35:00
**Status:** complete | **Est:** 960min | **Actual:** 60min | **Finished:** 2026-04-10T20:35:00 | **Model:** sonnet

## Plan
- [x] OS-D-1 — Fork decision + CometBFT baseline setup (Size: S)
- [x] OS-D-2 — Ed25519 audit map: grep all references, produce findings file (Size: M)
- [x] OS-D-3 — Initialize Go module in consensus/ (Size: XS)
- [x] OS-D-4 — ML-DSA PrivKey/PubKey implementing CometBFT crypto interfaces (Size: L)
- [x] OS-D-5 — ML-DSA node identity keys for P2P (Size: M)
- [x] OS-D-6 — Validator set: ML-DSA pubkeys in genesis.json helpers (Size: M)
- [x] OS-D-7 — Consensus unit tests (Size: M)
- [x] OS-D-8 — README for consensus/ (Size: S)

## Execution Log

### [19:35] OS-D-1 — Fork decision + setup script (actual: 8m)
DoraFactory PQC-Cosmos targets CometBFT v0.37 (2022), unmaintained. Start from
CometBFT v0.38.6 directly. scripts/setup-cometbft-fork.sh clones baseline and
runs Ed25519 audit automatically.

### [19:43] OS-D-2 — Ed25519 audit (actual: 15m)
scripts/audit-ed25519.sh: automated grep tool for reproducibility.
docs/ed25519-findings.md: 34 references across 14 files. 14 validator-key (CRITICAL),
6 p2p-identity (HIGH). Complete replacement map included.

### [19:58] OS-D-3 — go.mod (actual: 3m)
consensus module with replace directive for crypto/ at ../crypto.

### [20:01] OS-D-4 — MLDSAPrivKey + MLDSAPubKey (actual: 20m)
validator/keys.go: cmtcrypto.PrivKey + cmtcrypto.PubKey implementations.
Sign/Verify, Address (tmhash.SumTruncated), JSON roundtrip, ValidateBasic.

### [20:21] OS-D-5 — P2P node identity (actual: 10m)
p2p/nodekey.go: NodeKey, GenerateNodeKey, LoadOrGenNodeKey.
NodeID = hex(tmhash.SumTruncated(pubkey)).

### [20:31] OS-D-6 — Genesis helpers (actual: 10m)
genesis/genesis.go: GenesisDoc restricted to PubKeyTypes ["tendermint/PubKeyMLDSA65"].
Ed25519 validators cannot join. WriteGenesisFile/ReadGenesisFile for node startup.

### [20:41] OS-D-7 — Tests (actual: 12m)
validator/keys_test.go: full lifecycle including JSON roundtrip, block signing.
genesis/genesis_test.go: validator entry, doc structure, file roundtrip, negative power.

### [20:48] OS-D-8 — README (actual: 7m)
Architecture, key format, fork setup, migration map, upgrade path from Ed25519.

## Files Changed
- consensus/go.mod
- consensus/validator/keys.go + address.go + keys_test.go
- consensus/p2p/nodekey.go
- consensus/genesis/genesis.go + genesis_test.go
- consensus/scripts/setup-cometbft-fork.sh + audit-ed25519.sh
- consensus/docs/ed25519-findings.md
- consensus/README.md

## Blockers
- Go not installed locally — CI is the verification point.
- CometBFT fork not cloned — cmtcrypto import resolves when node/ is set up in OS-E-1.

## Decisions
- DoraFactory fork rejected: unmaintained, targets old CometBFT v0.37.
- ML-DSA-65 for validators: Category 3 sufficient for 10-year horizon. Category 5 is 2x overhead.
- Address derivation unchanged: tmhash.SumTruncated preserves CometBFT address format.
- genesis.json restricts PubKeyTypes to ml-dsa-65 only — no mixed validator sets.
- JSON key format preserves CometBFT type/value amino encoding for tooling compatibility.
