module github.com/qntmchain/qntm-protocol/node

go 1.22

require (
	// Cosmos SDK — the application framework
	cosmossdk.io/core v0.11.0
	cosmossdk.io/math v1.3.0
	github.com/cosmos/cosmos-sdk v0.50.6

	// CometBFT — consensus engine (QNTM fork with ML-DSA)
	github.com/cometbft/cometbft v0.38.6

	// Ethermint — EVM runtime
	github.com/evmos/ethermint v0.21.0

	// liboqs-go — PQC primitives (CGO)
	github.com/open-quantum-safe/liboqs-go v0.0.0-20240612133027-e78f0e9e40e8

	// Internal modules
	github.com/qntmchain/qntm-protocol/consensus v0.0.0
	github.com/qntmchain/qntm-protocol/crypto v0.0.0
)

replace (
	github.com/qntmchain/qntm-protocol/crypto => ../crypto
	github.com/qntmchain/qntm-protocol/consensus => ../consensus

	// Point to the QNTM CometBFT fork (cloned by consensus/scripts/setup-cometbft-fork.sh)
	// Uncomment once the fork is cloned and the ML-DSA patches are applied:
	// github.com/cometbft/cometbft => ./cometbft
)
