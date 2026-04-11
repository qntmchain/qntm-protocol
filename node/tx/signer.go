// Package tx implements FN-DSA (FIPS 206 / Falcon-512) transaction signing for QNTM.
//
// Every QNTM transaction must be signed with FN-DSA (Falcon-512). Transactions
// signed with any other algorithm (Ed25519, secp256k1, etc.) are rejected by the
// AnteHandler before entering the mempool.
//
// This package provides the Cosmos SDK signing.SignatureVerifier and
// signing.SignatureMaker implementations for FN-DSA, which plug into the
// Cosmos SDK transaction codec and AnteHandler pipeline.
//
// Algorithm: FN-DSA-512 (FIPS 206 / Falcon-512)
//   - Public key: 897 bytes
//   - Private key: 1281 bytes
//   - Signature: ≤ 666 bytes (compressed, variable length)
//   - Security: NIST Category 1, ~128-bit quantum security
//
// Why FN-DSA for transactions (not ML-DSA)?
//   FN-DSA signatures are ~666 bytes vs ML-DSA-65's ~2420 bytes.
//   Signature size directly impacts block space. At 1000 tx/block, FN-DSA
//   saves ~1.75 MB/block in signature overhead — critical for throughput.
package tx

import (
	"errors"
	"fmt"

	"github.com/qntmchain/qntm-protocol/crypto/fndsa"
	"github.com/qntmchain/qntm-protocol/node/address"
)

const (
	// SignatureAlgorithm is the string identifier for FN-DSA in the tx codec.
	SignatureAlgorithm = "fn-dsa-512"

	// PubKeySize is the FN-DSA-512 public key size in bytes.
	PubKeySize = 897

	// PrivKeySize is the FN-DSA-512 private key size in bytes.
	PrivKeySize = 1281

	// MaxSignatureSize is the maximum FN-DSA-512 signature size in bytes.
	MaxSignatureSize = 666
)

// PubKey is an FN-DSA-512 public key for transaction verification.
type PubKey struct {
	key fndsa.PublicKey
}

// PrivKey is an FN-DSA-512 private key for transaction signing.
type PrivKey struct {
	key    fndsa.PrivateKey
	pubKey PubKey
}

// GenerateKey generates a fresh FN-DSA-512 keypair for transaction signing.
func GenerateKey() (PrivKey, error) {
	pub, priv, err := fndsa.GenerateKey(fndsa.Level1)
	if err != nil {
		return PrivKey{}, fmt.Errorf("tx: key generation failed: %w", err)
	}
	return PrivKey{
		key:    priv,
		pubKey: PubKey{key: pub},
	}, nil
}

// NewPrivKeyFromBytes reconstructs a PrivKey from raw bytes.
func NewPrivKeyFromBytes(b []byte) (PrivKey, error) {
	if len(b) != PrivKeySize {
		return PrivKey{}, fmt.Errorf("tx: invalid private key length %d, want %d", len(b), PrivKeySize)
	}
	priv := make(fndsa.PrivateKey, PrivKeySize)
	copy(priv, b)

	// Derive public key: last PubKeySize bytes of the FN-DSA-512 private key.
	pub := make(fndsa.PublicKey, PubKeySize)
	copy(pub, b[PrivKeySize-PubKeySize:])

	return PrivKey{
		key:    priv,
		pubKey: PubKey{key: pub},
	}, nil
}

// Sign produces an FN-DSA-512 signature over txBytes.
// txBytes is the canonical serialisation of the transaction (SignDoc bytes).
func (pk PrivKey) Sign(txBytes []byte) ([]byte, error) {
	if len(txBytes) == 0 {
		return nil, errors.New("tx: cannot sign empty transaction bytes")
	}
	sig, err := fndsa.Sign(pk.key, txBytes, fndsa.Level1)
	if err != nil {
		return nil, fmt.Errorf("tx: signing failed: %w", err)
	}
	return sig, nil
}

// PubKey returns the corresponding FN-DSA-512 public key.
func (pk PrivKey) PubKey() PubKey { return pk.pubKey }

// Bytes returns the raw private key bytes.
func (pk PrivKey) Bytes() []byte {
	b := make([]byte, len(pk.key))
	copy(b, pk.key)
	return b
}

// Address returns the QNTM bech32 address for this signing key.
// Note: QNTM account addresses are derived from ML-DSA-65 keys (the identity key),
// not the FN-DSA transaction signing key. This returns the address for accounts
// that use the FN-DSA key as their primary key — for accounts with separate
// identity and signing keys, use address.FromMLDSAPubKey instead.
func (pk PrivKey) Address() (address.Address, error) {
	return address.FromMLDSAPubKey(pk.pubKey.key)
}

// VerifySignature verifies an FN-DSA-512 signature over txBytes.
func (pk PubKey) VerifySignature(txBytes, sig []byte) bool {
	if len(sig) == 0 || len(sig) > MaxSignatureSize {
		return false
	}
	valid, err := fndsa.Verify(pk.key, txBytes, sig, fndsa.Level1)
	if err != nil {
		return false
	}
	return valid
}

// Bytes returns the raw public key bytes.
func (pk PubKey) Bytes() []byte {
	b := make([]byte, len(pk.key))
	copy(b, pk.key)
	return b
}

// Algorithm returns the signature algorithm identifier.
func (pk PubKey) Algorithm() string { return SignatureAlgorithm }

// NewPubKeyFromBytes reconstructs a PubKey from raw bytes.
func NewPubKeyFromBytes(b []byte) (PubKey, error) {
	if len(b) != PubKeySize {
		return PubKey{}, fmt.Errorf("tx: invalid public key length %d, want %d", len(b), PubKeySize)
	}
	pub := make(fndsa.PublicKey, PubKeySize)
	copy(pub, b)
	return PubKey{key: pub}, nil
}
