// Package ante implements the QNTM AnteHandler that enforces PQC-only transaction signatures.
//
// The PQCSigDecorator is the first decorator in the AnteHandler chain. It rejects
// any transaction that does not use FN-DSA-512 signatures before any other processing
// occurs — before gas metering, sequence checking, or fee deduction.
//
// This is a security-critical gate. Any transaction reaching the mempool with a
// non-PQC signature indicates either:
//   a) A misconfigured or malicious client sending classical crypto transactions
//   b) An attempt to bypass the PQC requirement
//
// Both cases are rejected with ErrUnauthorized. No fee is deducted for rejected transactions.
package ante

import (
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/cosmos-sdk/types/tx/signing"

	"github.com/qntmchain/qntm-protocol/node/tx"
)

// PQCSigDecorator enforces that all transaction signatures use FN-DSA-512.
// Must be the first decorator in the AnteHandler chain.
type PQCSigDecorator struct{}

// NewPQCSigDecorator creates a PQCSigDecorator.
func NewPQCSigDecorator() PQCSigDecorator {
	return PQCSigDecorator{}
}

// AnteHandle implements sdk.AnteDecorator.
// It rejects transactions signed with any algorithm other than FN-DSA-512.
func (d PQCSigDecorator) AnteHandle(ctx sdk.Context, txn sdk.Tx, simulate bool, next sdk.AnteHandler) (sdk.Context, error) {
	sigTx, ok := txn.(signing.SigVerifiableTx)
	if !ok {
		return ctx, sdkerrors.ErrTxDecode.Wrap("transaction does not implement SigVerifiableTx")
	}

	sigs, err := sigTx.GetSignaturesV2()
	if err != nil {
		return ctx, sdkerrors.ErrTxDecode.Wrapf("failed to get signatures: %v", err)
	}

	if len(sigs) == 0 {
		return ctx, sdkerrors.ErrNoSignatures.Wrap("transaction has no signatures")
	}

	for i, sig := range sigs {
		if err := requireFNDSA(sig, i); err != nil {
			return ctx, err
		}
	}

	return next(ctx, txn, simulate)
}

// requireFNDSA checks that a single signature uses FN-DSA-512.
func requireFNDSA(sig signing.SignatureV2, index int) error {
	switch data := sig.Data.(type) {
	case *signing.SingleSignatureData:
		if data.SignMode != signing.SignMode_SIGN_MODE_DIRECT {
			return sdkerrors.ErrUnauthorized.Wrapf(
				"signature[%d]: sign mode %v not supported — use SIGN_MODE_DIRECT", index, data.SignMode)
		}
		// Check the public key type.
		pubKey := sig.PubKey
		if pubKey == nil {
			return sdkerrors.ErrUnauthorized.Wrapf("signature[%d]: missing public key", index)
		}
		if pubKey.Type() != tx.SignatureAlgorithm {
			return sdkerrors.ErrUnauthorized.Wrapf(
				"signature[%d]: algorithm %q is not supported — QNTM requires %q (FN-DSA Falcon-512, FIPS 206)",
				index, pubKey.Type(), tx.SignatureAlgorithm)
		}
		if len(data.Signature) == 0 {
			return sdkerrors.ErrUnauthorized.Wrapf("signature[%d]: empty signature", index)
		}
		if len(data.Signature) > tx.MaxSignatureSize {
			return sdkerrors.ErrUnauthorized.Wrapf(
				"signature[%d]: signature too large (%d bytes, max %d)",
				index, len(data.Signature), tx.MaxSignatureSize)
		}
		return nil

	case *signing.MultiSignatureData:
		// Multi-sig: check each sub-signature recursively.
		for j, sub := range data.Signatures {
			subSig := signing.SignatureV2{
				PubKey: sig.PubKey,
				Data:   sub,
			}
			if err := requireFNDSA(subSig, j); err != nil {
				return fmt.Errorf("signature[%d].multisig[%d]: %w", index, j, err)
			}
		}
		return nil

	default:
		return sdkerrors.ErrUnauthorized.Wrapf(
			"signature[%d]: unknown signature data type %T", index, sig.Data)
	}
}

// NewQNTMAnteHandler builds the full QNTM AnteHandler chain.
// PQCSigDecorator is always first — no classical signatures ever proceed.
func NewQNTMAnteHandler(ak AccountKeeper, bk BankKeeper, sigGasConsumer SignatureVerificationGasConsumer) sdk.AnteHandler {
	return sdk.ChainAnteDecorators(
		NewPQCSigDecorator(),               // 1. Reject non-FN-DSA signatures immediately
		NewSetUpContextDecorator(),         // 2. Setup gas meter
		NewValidateBasicDecorator(),        // 3. Basic tx validation
		NewTxTimeoutHeightDecorator(),      // 4. Timeout height check
		NewValidateMemoDecorator(ak),       // 5. Memo validation
		NewConsumeGasForTxSizeDecorator(ak),// 6. Gas for tx size
		NewDeductFeeDecorator(ak, bk),      // 7. Fee deduction
		NewSetPubKeyDecorator(ak),          // 8. Set pubkey in account
		NewValidateSigCountDecorator(ak),   // 9. Signature count check
		NewSigGasConsumeDecorator(ak, sigGasConsumer), // 10. Sig gas
		NewSigVerificationDecorator(ak),    // 11. Verify FN-DSA signatures
		NewIncrementSequenceDecorator(ak),  // 12. Increment account sequence
	)
}
