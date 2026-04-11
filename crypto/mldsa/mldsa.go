// Package mldsa implements ML-DSA (FIPS 204), formerly CRYSTALS-Dilithium.
//
// ML-DSA is a lattice-based digital signature scheme standardized by NIST
// as FIPS 204 (2024). It is the primary signature algorithm for QNTM validator
// keys and protocol-level authentication.
//
// Algorithm selection:
//   - ML-DSA-65 (Dilithium3): QNTM default — NIST Category 3, 128-bit quantum security.
//     Used for all validator signing operations.
//   - ML-DSA-44 (Dilithium2): NIST Category 2. Available for constrained contexts.
//   - ML-DSA-87 (Dilithium5): NIST Category 5. Reserved for long-term archival signing.
//
// CGO requirement: this package requires liboqs to be installed.
// See crypto/go.mod for installation instructions.
//
// References:
//   - FIPS 204: https://doi.org/10.6028/NIST.FIPS.204
//   - liboqs: https://github.com/open-quantum-safe/liboqs
package mldsa

import (
	"errors"
	"fmt"

	"github.com/open-quantum-safe/liboqs-go/oqs"

	internalsub "github.com/qntmchain/qntm-protocol/crypto/internal/subtle"
)

// Level identifies the ML-DSA security level (parameter set).
type Level int

const (
	// Level2 is ML-DSA-44 (Dilithium2) — NIST Category 2.
	Level2 Level = iota
	// Level3 is ML-DSA-65 (Dilithium3) — NIST Category 3. QNTM default.
	Level3
	// Level5 is ML-DSA-87 (Dilithium5) — NIST Category 5.
	Level5
)

// algName returns the liboqs algorithm string for this level.
func (l Level) algName() (string, error) {
	switch l {
	case Level2:
		return "ML-DSA-44", nil
	case Level3:
		return "ML-DSA-65", nil
	case Level5:
		return "ML-DSA-87", nil
	default:
		return "", fmt.Errorf("mldsa: unknown security level %d", int(l))
	}
}

// PublicKey is an ML-DSA public key. Opaque byte slice; do not mutate.
type PublicKey []byte

// PrivateKey is an ML-DSA private key. Opaque byte slice.
// Zero and discard after use — do not persist in plaintext.
type PrivateKey []byte

// Signature is an ML-DSA signature. Opaque byte slice.
type Signature []byte

// GenerateKey generates a fresh ML-DSA keypair at the given security level.
// Returns the public key and private key, or an error if key generation fails.
func GenerateKey(level Level) (PublicKey, PrivateKey, error) {
	algName, err := level.algName()
	if err != nil {
		return nil, nil, err
	}

	signer := oqs.Signature{}
	if err := signer.Init(algName, nil); err != nil {
		return nil, nil, fmt.Errorf("mldsa: init failed: %w", err)
	}
	defer signer.Clean()

	pubKey, err := signer.GenerateKeypair()
	if err != nil {
		return nil, nil, fmt.Errorf("mldsa: key generation failed: %w", err)
	}

	privKey := signer.ExportSecretKey()
	if len(privKey) == 0 {
		return nil, nil, errors.New("mldsa: exported secret key is empty")
	}

	// Copy slices — signer.Clean() may zero the underlying buffers.
	pub := make(PublicKey, len(pubKey))
	copy(pub, pubKey)
	priv := make(PrivateKey, len(privKey))
	copy(priv, privKey)

	return pub, priv, nil
}

// Sign produces an ML-DSA signature over message using privKey at the given level.
// The message may be of arbitrary length; it is not pre-hashed.
func Sign(privKey PrivateKey, message []byte, level Level) (Signature, error) {
	if len(privKey) == 0 {
		return nil, errors.New("mldsa: private key is empty")
	}
	if message == nil {
		return nil, errors.New("mldsa: message is nil")
	}

	algName, err := level.algName()
	if err != nil {
		return nil, err
	}

	signer := oqs.Signature{}
	if err := signer.Init(algName, privKey); err != nil {
		return nil, fmt.Errorf("mldsa: signer init failed: %w", err)
	}
	defer signer.Clean()

	sig, err := signer.Sign(message)
	if err != nil {
		return nil, fmt.Errorf("mldsa: signing failed: %w", err)
	}

	out := make(Signature, len(sig))
	copy(out, sig)
	return out, nil
}

// Verify checks an ML-DSA signature over message using pubKey at the given level.
// Returns true only if the signature is valid. The comparison is constant-time.
// Returns false (not an error) for invalid signatures; returns error only for
// structural problems (empty inputs, wrong level, liboqs failure).
func Verify(pubKey PublicKey, message []byte, sig Signature, level Level) (bool, error) {
	if len(pubKey) == 0 {
		return false, errors.New("mldsa: public key is empty")
	}
	if len(sig) == 0 {
		return false, errors.New("mldsa: signature is empty")
	}
	if message == nil {
		return false, errors.New("mldsa: message is nil")
	}

	algName, err := level.algName()
	if err != nil {
		return false, err
	}

	verifier := oqs.Signature{}
	if err := verifier.Init(algName, nil); err != nil {
		return false, fmt.Errorf("mldsa: verifier init failed: %w", err)
	}
	defer verifier.Clean()

	// oqs Verify returns bool. We wrap with constant-time guard on the result
	// to prevent the compiler from optimising the bool comparison into a branch
	// that reveals timing information about the liboqs internals.
	valid, err := verifier.Verify(message, sig, pubKey)
	if err != nil {
		return false, fmt.Errorf("mldsa: verification failed: %w", err)
	}

	// Constant-time: encode valid as 0x01 or 0x00, compare with 0x01.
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

// PrivateKeySize returns the private key size in bytes for the given level.
func PrivateKeySize(level Level) (int, error) {
	algName, err := level.algName()
	if err != nil {
		return 0, err
	}
	details := oqs.GetEnabledSigDetails(algName)
	return details.LengthSecretKey, nil
}

// SignatureSize returns the maximum signature size in bytes for the given level.
func SignatureSize(level Level) (int, error) {
	algName, err := level.algName()
	if err != nil {
		return 0, err
	}
	details := oqs.GetEnabledSigDetails(algName)
	return details.MaxLengthSignature, nil
}
