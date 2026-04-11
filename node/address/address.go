// Package address implements the QNTM bech32 address format.
//
// QNTM addresses are derived from ML-DSA-65 public keys using the same derivation
// as CometBFT (SHA-256 truncated to 20 bytes), then bech32-encoded with the "qntm"
// human-readable part.
//
// Format: qntm1<bech32-data>
// Example: qntm1qxecm6qvkpgapvxaqxp3t5q58zn74m8xsjaxf9
//
// Address derivation:
//  1. pubKeyBytes = ML-DSA-65 public key (1952 bytes)
//  2. addrBytes = SHA-256(pubKeyBytes)[:20]  (tmhash.SumTruncated)
//  3. address = bech32.Encode("qntm", addrBytes)
//
// This is identical to Cosmos SDK address derivation except:
//  - The input is an ML-DSA-65 public key (1952 bytes) not Ed25519 (32 bytes)
//  - The HRP is "qntm" not "cosmos"
//  - Ed25519 addresses will never appear on the QNTM chain
package address

import (
	"errors"
	"fmt"

	"github.com/cosmos/cosmos-sdk/types/bech32"
	"github.com/cometbft/cometbft/crypto/tmhash"

	"github.com/qntmchain/qntm-protocol/crypto/mldsa"
)

const (
	// HRP is the bech32 human-readable part for QNTM addresses.
	HRP = "qntm"

	// AddrLen is the address length in bytes (20 bytes = 160 bits).
	AddrLen = 20
)

// Address is a QNTM account address (20 bytes, bech32 "qntm1..." encoded).
type Address [AddrLen]byte

// FromMLDSAPubKey derives a QNTM address from an ML-DSA-65 public key.
// This is the canonical address derivation for all QNTM accounts.
func FromMLDSAPubKey(pub mldsa.PublicKey) (Address, error) {
	if len(pub) == 0 {
		return Address{}, errors.New("address: public key is empty")
	}
	addrBytes := tmhash.SumTruncated(pub)
	if len(addrBytes) != AddrLen {
		return Address{}, fmt.Errorf("address: derived address is %d bytes, want %d", len(addrBytes), AddrLen)
	}
	var addr Address
	copy(addr[:], addrBytes)
	return addr, nil
}

// String returns the bech32-encoded QNTM address (qntm1...).
func (a Address) String() string {
	s, err := bech32.ConvertAndEncode(HRP, a[:])
	if err != nil {
		// bech32 encoding of a 20-byte slice never fails in practice.
		panic(fmt.Sprintf("address: bech32 encoding failed: %v", err))
	}
	return s
}

// Bytes returns the raw 20-byte address.
func (a Address) Bytes() []byte {
	b := make([]byte, AddrLen)
	copy(b, a[:])
	return b
}

// FromBech32 decodes a bech32 QNTM address string.
func FromBech32(s string) (Address, error) {
	hrp, data, err := bech32.DecodeAndConvert(s)
	if err != nil {
		return Address{}, fmt.Errorf("address: bech32 decode: %w", err)
	}
	if hrp != HRP {
		return Address{}, fmt.Errorf("address: wrong HRP %q, want %q", hrp, HRP)
	}
	if len(data) != AddrLen {
		return Address{}, fmt.Errorf("address: wrong length %d, want %d", len(data), AddrLen)
	}
	var addr Address
	copy(addr[:], data)
	return addr, nil
}

// Validate checks that a bech32 string is a valid QNTM address.
func Validate(s string) error {
	_, err := FromBech32(s)
	return err
}
