// Package validator implements ML-DSA key types for CometBFT validator operations.
//
// This package provides MLDSAPrivKey and MLDSAPubKey, which implement the
// cometbft/crypto.PrivKey and crypto.PubKey interfaces respectively.
// They replace the Ed25519 key types throughout the CometBFT validator signing path.
//
// Algorithm: ML-DSA-65 (FIPS 204 / Dilithium3) — NIST Category 3
//   - Public key: 1952 bytes
//   - Private key: 4032 bytes
//   - Signature: ≤ 3309 bytes
//   - Security: ~128-bit quantum, ~165-bit classical
//
// Integration points in CometBFT (see consensus/docs/ed25519-findings.md):
//   - privval/file.go: FilePVKey.PrivKey → MLDSAPrivKey
//   - privval/file.go: GenFilePV → call MLDSAPrivKey.GenKey()
//   - types/validator.go: Validator.PubKey → MLDSAPubKey
//   - types/validator_set.go: VerifyCommit → MLDSAPubKey.VerifySignature()
//   - consensus/state.go: signVote, signProposal → unchanged (uses PrivKey interface)
package validator

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	cmtcrypto "github.com/cometbft/cometbft/crypto"
	"github.com/cometbft/cometbft/crypto/tmhash"

	"github.com/qntmchain/qntm-protocol/crypto/mldsa"
)

const (
	// KeyType is the string identifier used in CometBFT key registries.
	KeyType = "ml-dsa-65"

	// PubKeySize is the ML-DSA-65 public key size in bytes (FIPS 204).
	PubKeySize = 1952

	// PrivKeySize is the ML-DSA-65 private key size in bytes (FIPS 204).
	PrivKeySize = 4032

	// SignatureSize is the maximum ML-DSA-65 signature size in bytes (FIPS 204).
	// Actual signatures may be smaller; use len(sig) not this constant for validation.
	SignatureSize = 3309
)

// MLDSAPrivKey is an ML-DSA-65 private key implementing cmtcrypto.PrivKey.
type MLDSAPrivKey struct {
	key    mldsa.PrivateKey
	pubKey MLDSAPubKey
}

// GenKey generates a new ML-DSA-65 keypair.
func GenKey() (MLDSAPrivKey, error) {
	pub, priv, err := mldsa.GenerateKey(mldsa.Level3)
	if err != nil {
		return MLDSAPrivKey{}, fmt.Errorf("validator: key generation failed: %w", err)
	}
	return MLDSAPrivKey{
		key:    priv,
		pubKey: MLDSAPubKey{key: pub},
	}, nil
}

// NewPrivKeyFromBytes reconstructs an MLDSAPrivKey from raw bytes.
// Used when loading a key from disk (privval/file.go).
func NewPrivKeyFromBytes(b []byte) (MLDSAPrivKey, error) {
	if len(b) != PrivKeySize {
		return MLDSAPrivKey{}, fmt.Errorf("validator: invalid private key length %d, want %d", len(b), PrivKeySize)
	}
	privKey := make(mldsa.PrivateKey, PrivKeySize)
	copy(privKey, b)

	// Derive public key from private key bytes — the last PubKeySize bytes of
	// an ML-DSA-65 private key encode the public key (FIPS 204 §5.1).
	pub := make(mldsa.PublicKey, PubKeySize)
	copy(pub, b[PrivKeySize-PubKeySize:])

	return MLDSAPrivKey{
		key:    privKey,
		pubKey: MLDSAPubKey{key: pub},
	}, nil
}

// Bytes returns the raw private key bytes.
func (pk MLDSAPrivKey) Bytes() []byte {
	b := make([]byte, len(pk.key))
	copy(b, pk.key)
	return b
}

// Sign signs msg using ML-DSA-65. The signature is deterministic for a given
// (key, message) pair — no randomness is used in ML-DSA signing.
func (pk MLDSAPrivKey) Sign(msg []byte) ([]byte, error) {
	sig, err := mldsa.Sign(pk.key, msg, mldsa.Level3)
	if err != nil {
		return nil, fmt.Errorf("validator: signing failed: %w", err)
	}
	return sig, nil
}

// PubKey returns the corresponding ML-DSA-65 public key.
func (pk MLDSAPrivKey) PubKey() cmtcrypto.PubKey {
	return pk.pubKey
}

// Equals returns true if both keys have the same raw bytes.
func (pk MLDSAPrivKey) Equals(other cmtcrypto.PrivKey) bool {
	o, ok := other.(MLDSAPrivKey)
	if !ok {
		return false
	}
	return bytes.Equal(pk.key, o.key)
}

// Type returns the key type identifier.
func (pk MLDSAPrivKey) Type() string { return KeyType }

// MarshalJSON implements json.Marshaler for privval file serialisation.
func (pk MLDSAPrivKey) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type  string `json:"type"`
		Value []byte `json:"value"`
	}{Type: KeyType, Value: pk.Bytes()})
}

// UnmarshalJSON implements json.Unmarshaler.
func (pk *MLDSAPrivKey) UnmarshalJSON(b []byte) error {
	var raw struct {
		Type  string `json:"type"`
		Value []byte `json:"value"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	if raw.Type != KeyType {
		return fmt.Errorf("validator: wrong key type %q, want %q", raw.Type, KeyType)
	}
	loaded, err := NewPrivKeyFromBytes(raw.Value)
	if err != nil {
		return err
	}
	*pk = loaded
	return nil
}

// MLDSAPubKey is an ML-DSA-65 public key implementing cmtcrypto.PubKey.
type MLDSAPubKey struct {
	key mldsa.PublicKey
}

// NewPubKeyFromBytes reconstructs an MLDSAPubKey from raw bytes.
func NewPubKeyFromBytes(b []byte) (MLDSAPubKey, error) {
	if len(b) != PubKeySize {
		return MLDSAPubKey{}, fmt.Errorf("validator: invalid public key length %d, want %d", len(b), PubKeySize)
	}
	pub := make(mldsa.PublicKey, PubKeySize)
	copy(pub, b)
	return MLDSAPubKey{key: pub}, nil
}

// Address returns the CometBFT address derived from the public key.
// Address = tmhash.SumTruncated(pubKeyBytes) — first 20 bytes of SHA-256.
// This matches CometBFT's address derivation for all key types.
func (pk MLDSAPubKey) Address() cmtcrypto.Address {
	return cmtcrypto.Address(tmhash.SumTruncated(pk.key))
}

// Bytes returns the raw public key bytes.
func (pk MLDSAPubKey) Bytes() []byte {
	b := make([]byte, len(pk.key))
	copy(b, pk.key)
	return b
}

// VerifySignature verifies an ML-DSA-65 signature over msg.
// Returns true only if the signature is valid. Verification is constant-time.
func (pk MLDSAPubKey) VerifySignature(msg []byte, sig []byte) bool {
	if len(sig) == 0 || len(sig) > SignatureSize {
		return false
	}
	valid, err := mldsa.Verify(pk.key, msg, sig, mldsa.Level3)
	if err != nil {
		return false
	}
	return valid
}

// Equals returns true if both public keys have the same bytes.
func (pk MLDSAPubKey) Equals(other cmtcrypto.PubKey) bool {
	o, ok := other.(MLDSAPubKey)
	if !ok {
		return false
	}
	return bytes.Equal(pk.key, o.key)
}

// Type returns the key type identifier.
func (pk MLDSAPubKey) Type() string { return KeyType }

// MarshalJSON implements json.Marshaler.
func (pk MLDSAPubKey) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type  string `json:"type"`
		Value []byte `json:"value"`
	}{Type: KeyType, Value: pk.Bytes()})
}

// UnmarshalJSON implements json.Unmarshaler.
func (pk *MLDSAPubKey) UnmarshalJSON(b []byte) error {
	var raw struct {
		Type  string `json:"type"`
		Value []byte `json:"value"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	if raw.Type != KeyType {
		return fmt.Errorf("validator: wrong key type %q, want %q", raw.Type, KeyType)
	}
	loaded, err := NewPubKeyFromBytes(raw.Value)
	if err != nil {
		return err
	}
	*pk = loaded
	return nil
}

// Fingerprint returns a short hex identifier for logging (first 8 bytes of SHA-256 of pubkey).
// Never use for security comparisons — use Equals() instead.
func (pk MLDSAPubKey) Fingerprint() string {
	h := sha256.Sum256(pk.key)
	return fmt.Sprintf("%x", h[:8])
}

// ValidateBasic performs structural validation on the public key.
func (pk MLDSAPubKey) ValidateBasic() error {
	if len(pk.key) != PubKeySize {
		return errors.New("validator: invalid ML-DSA-65 public key length")
	}
	return nil
}
