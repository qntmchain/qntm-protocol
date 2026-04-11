module github.com/qntmchain/qntm-protocol/consensus

go 1.23.5

require (
	github.com/cometbft/cometbft v1.0.1
	github.com/qntmchain/qntm-protocol/crypto v0.0.0
)

require github.com/open-quantum-safe/liboqs-go v0.0.0-20260310140033-75451133b94a // indirect

replace github.com/qntmchain/qntm-protocol/crypto => ../crypto

// CometBFT replace directive: points to the QNTM fork once cloned.
// Uncomment after running consensus/scripts/setup-cometbft-fork.sh:
// replace github.com/cometbft/cometbft => ../node/cometbft
