package ante

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/tx/signing"
	authante "github.com/cosmos/cosmos-sdk/x/auth/ante"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
)

// AccountKeeper defines the subset of the auth module keeper used by the ante handlers.
type AccountKeeper interface {
	GetParams(ctx sdk.Context) (params authtypes.Params)
	GetAccount(ctx sdk.Context, addr sdk.AccAddress) sdk.AccountI
	SetAccount(ctx sdk.Context, acc sdk.AccountI)
	NewAccountWithAddress(ctx sdk.Context, addr sdk.AccAddress) sdk.AccountI
}

// BankKeeper defines the subset of the bank module keeper used by the ante handlers.
type BankKeeper interface {
	GetBalance(ctx sdk.Context, addr sdk.AccAddress, denom string) sdk.Coin
	SpendableCoins(ctx sdk.Context, addr sdk.AccAddress) sdk.Coins
}

// SignatureVerificationGasConsumer is a function type for consuming gas during sig verification.
type SignatureVerificationGasConsumer = authante.SignatureVerificationGasConsumer

// Ante decorator type aliases — use Cosmos SDK implementations for non-PQC decorators.
type (
	SetUpContextDecorator         = authante.SetUpContextDecorator
	ValidateBasicDecorator        = authante.ValidateBasicDecorator
	TxTimeoutHeightDecorator      = authante.TxTimeoutHeightDecorator
	ValidateMemoDecorator         = authante.ValidateMemoDecorator
	ConsumeGasForTxSizeDecorator  = authante.ConsumeTxSizeGasDecorator
	DeductFeeDecorator            = authante.DeductFeeDecorator
	SetPubKeyDecorator            = authante.SetPubKeyDecorator
	ValidateSigCountDecorator     = authante.ValidateSigCountDecorator
	SigGasConsumeDecorator        = authante.SigGasConsumeDecorator
	SigVerificationDecorator      = authante.SigVerificationDecorator
	IncrementSequenceDecorator    = authante.IncrementSequenceDecorator
)

// Constructor aliases for the standard Cosmos SDK decorators.
var (
	NewSetUpContextDecorator         = authante.NewSetUpContextDecorator
	NewValidateBasicDecorator        = authante.NewValidateBasicDecorator
	NewTxTimeoutHeightDecorator      = authante.NewTxTimeoutHeightDecorator
	NewValidateMemoDecorator         = authante.NewValidateMemoDecorator
	NewConsumeGasForTxSizeDecorator  = authante.NewConsumeTxSizeGasDecorator
	NewDeductFeeDecorator            = authante.NewDeductFeeDecorator
	NewSetPubKeyDecorator            = authante.NewSetPubKeyDecorator
	NewValidateSigCountDecorator     = authante.NewValidateSigCountDecorator
	NewSigGasConsumeDecorator        = authante.NewSigGasConsumeDecorator
	NewSigVerificationDecorator      = authante.NewSigVerificationDecorator
	NewIncrementSequenceDecorator    = authante.NewIncrementSequenceDecorator
)

// DefaultSigGasConsumer is the standard Cosmos SDK signature gas consumer,
// adapted to only accept FN-DSA signatures (PQCSigDecorator ensures this
// by the time we reach gas consumption).
func DefaultSigGasConsumer(meter sdk.GasMeter, sig signing.SignatureV2, params authtypes.Params) error {
	// FN-DSA signature verification is more expensive than Ed25519.
	// Gas cost: 2x the default secp256k1 cost (~1000 gas) = 2000 gas per signature.
	// This will be tuned based on benchmarks after mainnet testing.
	meter.ConsumeGas(params.SigVerifyCostSecp256k1*2, "ante verify: fn-dsa-512")
	return nil
}
