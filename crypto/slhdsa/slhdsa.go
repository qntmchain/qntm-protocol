// Package slhdsa implements SLH-DSA (FIPS 205), formerly SPHINCS+.
//
// SLH-DSA is a stateless hash-based digital signature scheme standardized by
// NIST as FIPS 205 (2024). Unlike ML-DSA and FN-DSA (lattice-based), SLH-DSA's
// security rests entirely on hash function properties — making it a conservative
// fallback if lattice assumptions are ever broken.
//
// QNTM uses SLH-DSA for:
//   - Long-term archival signing (protocol specification, governance records)
//   - Emergency fallback if ML-DSA is compromised (future migration path)
//   - Not used in the hot path — signing is ~10–100x slower than ML-DSA
//
// Algorithm selection:
//   - SHA2-128s (small, Category 1): smallest signatures, slowest signing
//   - SHA2-128f (fast, Category 1): larger signatures, faster signing
//   - SHA2-256s (small, Category 5): QNTM default for archival — max security
//
// CGO requirement: this package requires liboqs to be installed.
//
// References:
//   - FIPS 205: https://doi.org/10.6028/NIST.FIPS.205
//   - SPHINCS+: https://sphincs.org
package slhdsa

import (
	"errors"
	"fmt"

	"github.com/open-quantum-safe/liboqs-go/oqs"

	internalsub "github.com/qntmchain/qntm-protocol/crypto/internal/subtle"
)

// Variant identifies the SLH-DSA parameter set.
type Variant int

const (
	// SHA2128s is SPHINCS+-SHA2-128s-simple — Category 1, small signatures.
	SHA2128s Variant = iota
	// SHA2128f is SPHINCS+-SHA2-128f-simple — Category 1, fast signing.
	SHA2128f
	// SHA2256s is SPHINCS+-SHA2-256s-simple — Category 5. QNTM archival default.
	SHA2256s
)

func (v Variant) algName() (string, error) {
	switch v {
	case SHA2128s:
		return "SPHINCS+-SHA2-128s-simple", nil
	case SHA2128f:
		return "SPHINCS+-SHA2-128f-simple", nil
	case SHA2256s:
		return "SPHINCS+-SHA2-256s-simple", nil
	default:
		return "", fmt.Errorf("slhdsa: unknown variant %d", int(v))
	}
}

// PublicKey is an SLH-DSA public key. Opaque byte slice; do not mutate.
type PublicKey []byte

// PrivateKey is an SLH-DSA private key. Opaque byte slice.
// Zero and discard after use — do not persist in plaintext.
type PrivateKey []byte

// Signature is an SLH-DSA signature. Opaque byte slice.
// SLH-DSA signatures are large: ~8 KB (SHA2-128s) to ~50 KB (SHA2-128f).
// Use only where signature size is not a constraint.
type Signature []byte

// GenerateKey generates a fresh SLH-DSA keypair for the given variant.
func GenerateKey(variant Variant) (PublicKey, PrivateKey, error) {
	algName, err := variant.algName()
	if err != nil {
		return nil, nil, err
	}

	signer := oqs.Signature{}
	if err := signer.Init(algName, nil); err != nil {
		return nil, nil, fmt.Errorf("slhdsa: init failed: %w", err)
	}
	defer signer.Clean()

	pubKey, err := signer.GenerateKeypair()
	if err != nil {
		return nil, nil, fmt.Errorf("slhdsa: key generation failed: %w", err)
	}

	privKey := signer.ExportSecretKey()
	if len(privKey) == 0 {
		return nil, nil, errors.New("slhdsa: exported secret key is empty")
	}

	pub := make(PublicKey, len(pubKey))
	copy(pub, pubKey)
	priv := make(PrivateKey, len(privKey))
	copy(priv, privKey)

	return pub, priv, nil
}

// Sign produces an SLH-DSA signature over message using privKey.
// Warning: SLH-DSA signing is significantly slower than ML-DSA or FN-DSA.
// Use only where signing latency is not a constraint (archival, governance).
func Sign(privKey PrivateKey, message []byte, variant Variant) (Signature, error) {
	if len(privKey) == 0 {
		return nil, errors.New("slhdsa: private key is empty")
	}
	if message == nil {
		return nil, errors.New("slhdsa: message is nil")
	}

	algName, err := variant.algName()
	if err != nil {
		return nil, err
	}

	signer := oqs.Signature{}
	if err := signer.Init(algName, privKey); err != nil {
		return nil, fmt.Errorf("slhdsa: signer init failed: %w", err)
	}
	defer signer.Clean()

	sig, err := signer.Sign(message)
	if err != nil {
		return nil, fmt.Errorf("slhdsa: signing failed: %w", err)
	}

	out := make(Signature, len(sig))
	copy(out, sig)
	return out, nil
}

// Verify checks an SLH-DSA signature over message using pubKey.
// Returns true only if the signature is valid. The comparison is constant-time.
func Verify(pubKey PublicKey, message []byte, sig Signature, variant Variant) (bool, error) {
	if len(pubKey) == 0 {
		return false, errors.New("slhdsa: public key is empty")
	}
	if len(sig) == 0 {
		return false, errors.New("slhdsa: signature is empty")
	}
	if message == nil {
		return false, errors.New("slhdsa: message is nil")
	}

	algName, err := variant.algName()
	if err != nil {
		return false, err
	}

	verifier := oqs.Signature{}
	if err := verifier.Init(algName, nil); err != nil {
		return false, fmt.Errorf("slhdsa: verifier init failed: %w", err)
	}
	defer verifier.Clean()

	valid, err := verifier.Verify(message, sig, pubKey)
	if err != nil {
		return false, fmt.Errorf("slhdsa: verification failed: %w", err)
	}

	result := byte(0)
	if valid {
		result = 1
	}
	return internalsub.Equal([]byte{result}, []byte{1}), nil
}
