// Package mlkem implements ML-KEM (FIPS 203), formerly CRYSTALS-Kyber.
//
// ML-KEM is a lattice-based key encapsulation mechanism standardized by NIST
// as FIPS 203 (2024). It is used for node-to-node TLS in QNTM, replacing the
// ECDH key exchange in the CometBFT P2P layer.
//
// Algorithm selection:
//   - ML-KEM-768 (Kyber768): QNTM default — NIST Category 3, ~128-bit quantum
//     security. Used for all P2P session key establishment.
//   - ML-KEM-512 (Kyber512): NIST Category 1. Available for constrained nodes.
//   - ML-KEM-1024 (Kyber1024): NIST Category 5. Reserved for high-security channels.
//
// Usage pattern (key encapsulation):
//  1. Recipient generates keypair (GenerateKey)
//  2. Sender encapsulates a shared secret (Encapsulate) → (ciphertext, sharedSecret)
//  3. Recipient decapsulates (Decapsulate) → sharedSecret
//  4. Both derive a session key from sharedSecret via a KDF (e.g., HKDF-SHA3-256)
//
// CGO requirement: this package requires liboqs to be installed.
//
// References:
//   - FIPS 203: https://doi.org/10.6028/NIST.FIPS.203
package mlkem

import (
	"errors"
	"fmt"

	"github.com/open-quantum-safe/liboqs-go/oqs"
)

// Level identifies the ML-KEM security level (parameter set).
type Level int

const (
	// Level1 is ML-KEM-512 (Kyber512) — NIST Category 1.
	Level1 Level = iota
	// Level3 is ML-KEM-768 (Kyber768) — NIST Category 3. QNTM default.
	Level3
	// Level5 is ML-KEM-1024 (Kyber1024) — NIST Category 5.
	Level5
)

func (l Level) algName() (string, error) {
	switch l {
	case Level1:
		return "ML-KEM-512", nil
	case Level3:
		return "ML-KEM-768", nil
	case Level5:
		return "ML-KEM-1024", nil
	default:
		return "", fmt.Errorf("mlkem: unknown security level %d", int(l))
	}
}

// PublicKey is an ML-KEM public key (encapsulation key). Opaque byte slice.
type PublicKey []byte

// PrivateKey is an ML-KEM private key (decapsulation key). Opaque byte slice.
// Zero and discard after use — do not persist in plaintext.
type PrivateKey []byte

// Ciphertext is an ML-KEM encapsulated ciphertext. Opaque byte slice.
type Ciphertext []byte

// SharedSecret is the encapsulated shared secret. Opaque byte slice.
// Pass through a KDF before use as a symmetric key.
type SharedSecret []byte

// GenerateKey generates a fresh ML-KEM keypair at the given security level.
// The public key is distributed to senders; the private key is kept by the recipient.
func GenerateKey(level Level) (PublicKey, PrivateKey, error) {
	algName, err := level.algName()
	if err != nil {
		return nil, nil, err
	}

	kem := oqs.KeyEncapsulation{}
	if err := kem.Init(algName, nil); err != nil {
		return nil, nil, fmt.Errorf("mlkem: init failed: %w", err)
	}
	defer kem.Clean()

	pubKey, err := kem.GenerateKeypair()
	if err != nil {
		return nil, nil, fmt.Errorf("mlkem: key generation failed: %w", err)
	}

	privKey := kem.ExportSecretKey()
	if len(privKey) == 0 {
		return nil, nil, errors.New("mlkem: exported secret key is empty")
	}

	pub := make(PublicKey, len(pubKey))
	copy(pub, pubKey)
	priv := make(PrivateKey, len(privKey))
	copy(priv, privKey)

	return pub, priv, nil
}

// Encapsulate generates a shared secret and encrypts it to pubKey.
// Returns the ciphertext (sent to the key holder) and the shared secret (kept by sender).
// The shared secret must be passed through a KDF before use as a symmetric key.
func Encapsulate(pubKey PublicKey, level Level) (Ciphertext, SharedSecret, error) {
	if len(pubKey) == 0 {
		return nil, nil, errors.New("mlkem: public key is empty")
	}

	algName, err := level.algName()
	if err != nil {
		return nil, nil, err
	}

	kem := oqs.KeyEncapsulation{}
	if err := kem.Init(algName, nil); err != nil {
		return nil, nil, fmt.Errorf("mlkem: encap init failed: %w", err)
	}
	defer kem.Clean()

	ciphertext, sharedSecret, err := kem.EncapSecret(pubKey)
	if err != nil {
		return nil, nil, fmt.Errorf("mlkem: encapsulation failed: %w", err)
	}

	ct := make(Ciphertext, len(ciphertext))
	copy(ct, ciphertext)
	ss := make(SharedSecret, len(sharedSecret))
	copy(ss, sharedSecret)

	return ct, ss, nil
}

// Decapsulate recovers the shared secret from ciphertext using privKey.
// The output must match the shared secret from Encapsulate for the same ciphertext.
// Returns an error only on structural failure; an invalid ciphertext returns a
// pseudorandom value (implicit rejection — per ML-KEM specification).
func Decapsulate(privKey PrivateKey, ciphertext Ciphertext, level Level) (SharedSecret, error) {
	if len(privKey) == 0 {
		return nil, errors.New("mlkem: private key is empty")
	}
	if len(ciphertext) == 0 {
		return nil, errors.New("mlkem: ciphertext is empty")
	}

	algName, err := level.algName()
	if err != nil {
		return nil, err
	}

	kem := oqs.KeyEncapsulation{}
	if err := kem.Init(algName, privKey); err != nil {
		return nil, fmt.Errorf("mlkem: decap init failed: %w", err)
	}
	defer kem.Clean()

	sharedSecret, err := kem.DecapSecret(ciphertext)
	if err != nil {
		return nil, fmt.Errorf("mlkem: decapsulation failed: %w", err)
	}

	ss := make(SharedSecret, len(sharedSecret))
	copy(ss, sharedSecret)
	return ss, nil
}

// PublicKeySize returns the public key size in bytes for the given level.
func PublicKeySize(level Level) (int, error) {
	algName, err := level.algName()
	if err != nil {
		return 0, err
	}
	details := oqs.GetEnabledKEMDetails(algName)
	return details.LengthPublicKey, nil
}

// CiphertextSize returns the ciphertext size in bytes for the given level.
func CiphertextSize(level Level) (int, error) {
	algName, err := level.algName()
	if err != nil {
		return 0, err
	}
	details := oqs.GetEnabledKEMDetails(algName)
	return details.LengthCiphertext, nil
}

// SharedSecretSize returns the shared secret size in bytes for the given level.
func SharedSecretSize(level Level) (int, error) {
	algName, err := level.algName()
	if err != nil {
		return 0, err
	}
	details := oqs.GetEnabledKEMDetails(algName)
	return details.LengthSharedSecret, nil
}
