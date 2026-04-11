// Package p2p provides ML-DSA node identity keys for CometBFT P2P networking.
//
// Replaces the Ed25519 node key in p2p/key.go (CometBFT) with ML-DSA-65.
// Node identity keys serve two purposes:
//  1. Deriving the NodeID (address used by peers to identify this node)
//  2. Authenticating the node during P2P handshake
//
// Note on P2P handshake encryption: CometBFT's SecretConnection uses an
// ephemeral Ed25519 key for the DH key exchange. This is replaced by ML-KEM-768
// (FIPS 203) in the patched CometBFT fork — see p2p/conn/secret_connection.go
// in the node/ fork for that replacement.
//
// This file replaces p2p/key.go in the CometBFT fork (node identity only).
package p2p

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/qntmchain/qntm-protocol/consensus/validator"
	"github.com/qntmchain/qntm-protocol/crypto/mldsa"
)

// NodeID is the hexadecimal encoding of the first 20 bytes of the SHA-256 hash
// of the node's ML-DSA-65 public key. Matches CometBFT's NodeID format.
type NodeID string

// NodeKey holds the ML-DSA-65 private key that identifies a QNTM node.
// Serialised to node_key.json in the node's config directory.
type NodeKey struct {
	PrivKey validator.MLDSAPrivKey `json:"priv_key"`
}

// ID returns the NodeID derived from this node's public key.
func (nk NodeKey) ID() NodeID {
	pubBytes := nk.PrivKey.PubKey().Bytes()
	return PubKeyToNodeID(pubBytes)
}

// PubKeyToNodeID derives a NodeID from raw public key bytes.
// NodeID = hex(address) = hex(tmhash.SumTruncated(pubKeyBytes))
func PubKeyToNodeID(pubKey []byte) NodeID {
	addr := validator.MLDSAPubKey_AddressFromBytes(pubKey)
	return NodeID(hex.EncodeToString(addr))
}

// GenerateNodeKey generates a new ML-DSA-65 node key.
func GenerateNodeKey() (NodeKey, error) {
	privKey, err := validator.GenKey()
	if err != nil {
		return NodeKey{}, fmt.Errorf("p2p: node key generation failed: %w", err)
	}
	return NodeKey{PrivKey: privKey}, nil
}

// LoadOrGenNodeKey loads the node key from path, or generates and saves a new one.
// This is the main entry point called by the node on startup.
func LoadOrGenNodeKey(path string) (NodeKey, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return genAndSaveNodeKey(path)
	}
	return loadNodeKey(path)
}

func loadNodeKey(path string) (NodeKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return NodeKey{}, fmt.Errorf("p2p: read node key %s: %w", path, err)
	}

	var nk NodeKey
	if err := json.Unmarshal(data, &nk); err != nil {
		return NodeKey{}, fmt.Errorf("p2p: unmarshal node key: %w", err)
	}
	return nk, nil
}

func genAndSaveNodeKey(path string) (NodeKey, error) {
	nk, err := GenerateNodeKey()
	if err != nil {
		return NodeKey{}, err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return NodeKey{}, fmt.Errorf("p2p: mkdir for node key: %w", err)
	}

	data, err := json.MarshalIndent(nk, "", "  ")
	if err != nil {
		return NodeKey{}, fmt.Errorf("p2p: marshal node key: %w", err)
	}

	if err := os.WriteFile(path, data, 0o600); err != nil {
		return NodeKey{}, fmt.Errorf("p2p: write node key %s: %w", path, err)
	}

	return nk, nil
}

// ValidateNodeID checks that a NodeID is well-formed (40 hex chars = 20 bytes).
func ValidateNodeID(id NodeID) error {
	if len(id) != 40 {
		return fmt.Errorf("p2p: invalid NodeID length %d, want 40", len(id))
	}
	if _, err := hex.DecodeString(string(id)); err != nil {
		return errors.New("p2p: NodeID contains non-hex characters")
	}
	return nil
}

// NodeIDFromPubKey derives a NodeID from an ML-DSA public key.
func NodeIDFromPubKey(pub mldsa.PublicKey) NodeID {
	return PubKeyToNodeID(pub)
}
