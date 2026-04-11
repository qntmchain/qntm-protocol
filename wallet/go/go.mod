module github.com/qntmchain/qntm-protocol/wallet/go

go 1.22

require (
	github.com/cosmos/cosmos-sdk v0.50.6
	github.com/open-quantum-safe/liboqs-go v0.0.0-20260310140033-75451133b94a
	github.com/qntmchain/qntm-protocol/crypto v0.0.0
	github.com/tyler-smith/go-bip39 v1.1.0
	golang.org/x/crypto v0.22.0
)

replace github.com/qntmchain/qntm-protocol/crypto => ../../crypto
