// Package config provides QNTM chain configuration constants and genesis defaults.
package config

// Chain parameters for qntm-testnet-1.
const (
	// ChainID is the QNTM testnet chain identifier.
	ChainID = "qntm-testnet-1"

	// TokenDenom is the base denomination of QNTM tokens (micro-QNTM).
	// 1 QNTM = 1,000,000 uqntm (18 decimal places via EVM, 6 via Cosmos SDK).
	// The EVM layer uses 18 decimals (wei-equivalent); the Cosmos SDK layer uses 6.
	TokenDenom = "uqntm"

	// TokenDisplayDenom is the human-readable denomination.
	TokenDisplayDenom = "QNTM"

	// TokenDecimals is the EVM decimal precision (matches Ethereum wei convention).
	TokenDecimals = 18

	// TokenConversionFactor converts between EVM 18-decimal and Cosmos 6-decimal.
	// 1 QNTM (EVM) = 1e18 wei = 1e12 uqntm
	TokenConversionFactor = 1_000_000_000_000

	// InitialValidatorPower is the default voting power for genesis validators.
	InitialValidatorPower = 10

	// MaxValidators is the maximum number of validators in the active set.
	MaxValidators = 100

	// UnbondingTime is the duration tokens remain bonded after unbonding begins.
	// 21 days — matches Cosmos Hub and most IBC-connected chains.
	UnbondingTime = "504h0m0s" // 21 days

	// BlockTime is the target block production time.
	BlockTime = "5s"

	// MaxBlockGas is the maximum gas per block (-1 = unlimited initially).
	MaxBlockGas = -1

	// MaxTxSize is the maximum transaction size in bytes.
	// Note: ML-DSA + FN-DSA signatures are large (~3-4 KB each).
	// Default 1 MB allows ~250-1000 transactions per block.
	MaxTxBytes = 1_048_576 // 1 MB
)

// GenesisTokenAllocation defines the initial token distribution.
// Amounts are in uqntm (micro-QNTM).
var GenesisTokenAllocation = []struct {
	Address string
	Amount  int64
	Note    string
}{
	// Faucet: drips 100 QNTM/day per GitHub OAuth account.
	// Pre-funded at genesis for testnet launch.
	{
		Address: "qntm1faucet000000000000000000000000000000",
		Amount:  1_000_000_000_000, // 1,000,000 QNTM
		Note:    "testnet faucet",
	},
}
