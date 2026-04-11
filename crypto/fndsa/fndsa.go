// Package fndsa implements FN-DSA (FIPS 206), formerly FALCON.
//
// FN-DSA is a lattice-based (NTRU) digital signature scheme standardized by
// NIST as FIPS 206 (2024). It is the transaction signature algorithm for QNTM —
// all user-initiated transactions are signed with FN-DSA (Falcon-512).
//
// FN-DSA produces compact signatures (~666 bytes for Falcon-512 vs ~2420 bytes
// for ML-DSA-65), making it well-suited for high-throughput transaction signing
// where signature size directly affects block space.
//
// Algorithm selection:
//   - Falcon-512 (FN-DSA-512): QNTM default — NIST Category 1, ~128-bit quantum
//     security. Used for all transaction signing.
//   - Falcon-1024 (FN-DSA-1024): NIST Category 5. Available for long-term archival.
//
// CGO requirement: this package requires liboqs to be installed.
// See crypto/go.mod for installation instructions.
//
// References:
//   - FIPS 206: https://doi.org/10.6028/NIST.FIPS.206
//   - Falcon specification: https://falcon-sign.info
package fndsa

import (
	"errors"
	"fmt"

	"github.com/open-quantum-safe/liboqs-go/oqs"

	internalsub "github.com/qntmchain/qntm-protocol/crypto/internal/subtle"
)

// Level identifies the FN-DSA security level (parameter set).
type Level int

const (
	// Level1 is Falcon-512 (FN-DSA-512) — NIST Category 1. QNTM default for transactions.
	Level1 Level = iota
	// Level5 is Falcon-1024 (FN-DSA-1024) — NIST Category 5.
	Level5
)

func (l Level) algName() (string, error) {
	switch l {
	case Level1:
		return "Falcon-512", nil
	case Level5:
		return "Falcon-1024", nil
	default:
		return "", fmt.Errorf("fndsa: unknown security level %d", int(l))
	}
}

// PublicKey is an FN-DSA public key. Opaque byte slice; do not mutate.
type PublicKey []byte

// PrivateKey is an FN-DSA private key. Opaque byte slice.
// Zero and discard after use — do not persist in plaintext.
type PrivateKey []byte

// Signature is an FN-DSA signature. Opaque byte slice.
// Note: Falcon signatures are variable-length (compressed). The maximum length
// is returned by SignatureSize; actual signatures may be shorter.
type Signature []byte

// GenerateKey generates a fresh FN-DSA keypair at the given security level.
func GenerateKey(level Level) (PublicKey, PrivateKey, error) {
	algName, err := level.algName()
	if err != nil {
		return nil, nil, err
	}

	signer := oqs.Signature{}
	if err := signer.Init(algName, nil); err != nil {
		return nil, nil, fmt.Errorf("fndsa: init failed: %w", err)
	}
	defer signer.Clean()

	pubKey, err := signer.GenerateKeypair()
	if err != nil {
		return nil, nil, fmt.Errorf("fndsa: key generation failed: %w", err)
	}

	privKey := signer.ExportSecretKey()
	if len(privKey) == 0 {
		return nil, nil, errors.New("fndsa: exported secret key is empty")
	}

	pub := make(PublicKey, len(pubKey))
	copy(pub, pubKey)
	priv := make(PrivateKey, len(privKey))
	copy(priv, privKey)

	return pub, priv, nil
}

// Sign produces an FN-DSA signature over message using privKey.
// The message may be of arbitrary length; it is not pre-hashed.
// Falcon signatures are randomised — two calls with the same inputs differ.
func Sign(privKey PrivateKey, message []byte, level Level) (Signature, error) {
	if len(privKey) == 0 {
		return nil, errors.New("fndsa: private key is empty")
	}
	if message == nil {
		return nil, errors.New("fndsa: message is nil")
	}

	algName, err := level.algName()
	if err != nil {
		return nil, err
	}

	signer := oqs.Signature{}
	if err := signer.Init(algName, privKey); err != nil {
		return nil, fmt.Errorf("fndsa: signer init failed: %w", err)
	}
	defer signer.Clean()

	sig, err := signer.Sign(message)
	if err != nil {
		return nil, fmt.Errorf("fndsa: signing failed: %w", err)
	}

	out := make(Signature, len(sig))
	copy(out, sig)
	return out, nil
}

// Verify checks an FN-DSA signature over message using pubKey.
// Returns true only if the signature is valid. The comparison is constant-time.
func Verify(pubKey PublicKey, message []byte, sig Signature, level Level) (bool, error) {
	if len(pubKey) == 0 {
		return false, errors.New("fndsa: public key is empty")
	}
	if len(sig) == 0 {
		return false, errors.New("fndsa: signature is empty")
	}
	if message == nil {
		return false, errors.New("fndsa: message is nil")
	}

	algName, err := level.algName()
	if err != nil {
		return false, err
	}

	verifier := oqs.Signature{}
	if err := verifier.Init(algName, nil); err != nil {
		return false, fmt.Errorf("fndsa: verifier init failed: %w", err)
	}
	defer verifier.Clean()

	valid, err := verifier.Verify(message, sig, pubKey)
	if err != nil {
		return false, fmt.Errorf("fndsa: verification failed: %w", err)
	}

	result := byte(0)
	if valid {
		result = 1
	}
	return internalsub.Equal([]byte{result}, []byte{1}), nil
}

// PublicKeySize returns the public key size in bytes for the given level.
func PublicKeySize(level Level) (int, error) {
	algName, err := level.algName()
	if err != nil {
		return 0, err
	}
	details := oqs.GetEnabledSigDetails(algName)
	return details.LengthPublicKey, nil
}

// SignatureSize returns the maximum signature size in bytes for the given level.
// Actual Falcon signatures are compressed and will often be smaller.
func SignatureSize(level Level) (int, error) {
	algName, err := level.algName()
	if err != nil {
		return 0, err
	}
	details := oqs.GetEnabledSigDetails(algName)
	return details.MaxLengthSignature, nil
}
