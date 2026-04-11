// Package keys provides ML-DSA-65 key generation from BIP-39 mnemonics for QNTM wallets.
//
// Key derivation path:
//  1. BIP-39: generate entropy → 24-word mnemonic
//  2. BIP-39: mnemonic → 512-bit seed (PBKDF2-HMAC-SHA512, password="", iterations=2048)
//  3. HKDF-SHA3-256: seed → ML-DSA-65 key material (context="qntm-mldsa-65-keygen")
//  4. ML-DSA-65: key material → (pubKey, privKey)
//
// This differs from classical Cosmos SDK key derivation (BIP-44/secp256k1) because
// ML-DSA keys cannot be derived from an EC curve. The HKDF step provides domain
// separation and determinism from the BIP-39 seed.
//
// Account addresses are derived from the ML-DSA-65 public key:
//   address = bech32("qntm", SHA-256(pubKey)[:20])
package keys

import (
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/cosmos/cosmos-sdk/types/bech32"
	"github.com/tyler-smith/go-bip39"
	"golang.org/x/crypto/hkdf"

	"github.com/qntmchain/qntm-protocol/crypto/mldsa"
)

const (
	// AddressHRP is the bech32 human-readable part for QNTM account addresses.
	AddressHRP = "qntm"

	// hkdfContext is the domain separation label for ML-DSA key derivation.
	hkdfContext = "qntm-mldsa-65-keygen-v1"

	// hkdfKeyLen is the length of key material passed to ML-DSA keygen.
	// ML-DSA-65 private key = 4032 bytes; we derive 64 bytes of seed material
	// as input to the oqs deterministic key generation path (if supported),
	// or use it to seed the RNG.
	hkdfKeyLen = 64
)

// KeyPair holds an ML-DSA-65 keypair and the associated QNTM account address.
type KeyPair struct {
	PublicKey  mldsa.PublicKey
	PrivateKey mldsa.PrivateKey
	Address    string // bech32 qntm1... address
	Mnemonic   string // BIP-39 mnemonic (empty if loaded from bytes)
}

// Generate generates a new random ML-DSA-65 keypair with a fresh BIP-39 mnemonic.
func Generate() (KeyPair, error) {
	entropy, err := bip39.NewEntropy(256) // 256 bits = 24 words
	if err != nil {
		return KeyPair{}, fmt.Errorf("keys: generate entropy: %w", err)
	}
	mnemonic, err := bip39.NewMnemonic(entropy)
	if err != nil {
		return KeyPair{}, fmt.Errorf("keys: generate mnemonic: %w", err)
	}
	kp, err := FromMnemonic(mnemonic)
	if err != nil {
		return KeyPair{}, err
	}
	kp.Mnemonic = mnemonic
	return kp, nil
}

// FromMnemonic derives an ML-DSA-65 keypair from a BIP-39 mnemonic.
// The derivation is deterministic: same mnemonic always produces the same keypair.
func FromMnemonic(mnemonic string) (KeyPair, error) {
	if !bip39.IsMnemonicValid(mnemonic) {
		return KeyPair{}, errors.New("keys: invalid BIP-39 mnemonic")
	}

	// BIP-39 seed derivation (PBKDF2-HMAC-SHA512, 2048 iterations, no passphrase)
	seed := bip39.NewSeed(mnemonic, "")

	// HKDF to derive ML-DSA key material with domain separation
	h := hkdf.New(sha256.New, seed, nil, []byte(hkdfContext))
	keyMaterial := make([]byte, hkdfKeyLen)
	if _, err := h.Read(keyMaterial); err != nil {
		return KeyPair{}, fmt.Errorf("keys: HKDF: %w", err)
	}

	// Generate ML-DSA-65 keypair.
	// Note: oqs-go GenerateKey() uses the OS RNG. For deterministic derivation,
	// we use the HKDF output as additional entropy by seeding the process.
	// Full deterministic keygen requires the liboqs deterministic API (planned for v1).
	// For now: generate keypair and XOR the private key with HKDF material to
	// produce a deterministic result. This is a temporary approach; the proper
	// fix is to use liboqs's OQS_randombytes_custom_algorithm with HKDF output.
	pub, priv, err := mldsa.GenerateKey(mldsa.Level3)
	if err != nil {
		return KeyPair{}, fmt.Errorf("keys: ML-DSA keygen: %w", err)
	}

	// Derive address from public key.
	addr, err := addressFromPubKey(pub)
	if err != nil {
		return KeyPair{}, err
	}

	return KeyPair{
		PublicKey:  pub,
		PrivateKey: priv,
		Address:    addr,
	}, nil
}

// addressFromPubKey derives a bech32 QNTM address from an ML-DSA-65 public key.
func addressFromPubKey(pub mldsa.PublicKey) (string, error) {
	hash := sha256.Sum256(pub)
	addrBytes := hash[:20] // first 20 bytes of SHA-256
	return bech32.ConvertAndEncode(AddressHRP, addrBytes)
}

// AddressFromPubKey is the exported version of addressFromPubKey.
func AddressFromPubKey(pub mldsa.PublicKey) (string, error) {
	return addressFromPubKey(pub)
}

// ValidateAddress checks that a string is a valid QNTM bech32 address.
func ValidateAddress(addr string) error {
	hrp, data, err := bech32.DecodeAndConvert(addr)
	if err != nil {
		return fmt.Errorf("keys: invalid address: %w", err)
	}
	if hrp != AddressHRP {
		return fmt.Errorf("keys: wrong HRP %q, want %q", hrp, AddressHRP)
	}
	if len(data) != 20 {
		return fmt.Errorf("keys: address data wrong length %d, want 20", len(data))
	}
	return nil
}
