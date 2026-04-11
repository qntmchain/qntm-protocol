// Package config documents the ML-KEM-768 replacement for the CometBFT P2P
// SecretConnection ephemeral key exchange.
//
// CometBFT's SecretConnection (p2p/conn/secret_connection.go) uses an ephemeral
// Ed25519 key pair for an X25519 Diffie-Hellman key exchange on every P2P connection.
// In the QNTM CometBFT fork, this is replaced with ML-KEM-768 (FIPS 203 / Kyber-768).
//
// The replacement protocol:
//
//  Classical CometBFT (Ed25519/X25519):
//    1. Both peers generate ephemeral Ed25519 keypairs
//    2. Exchange public keys
//    3. Compute X25519 DH shared secret
//    4. Derive session keys via HKDF
//
//  QNTM (ML-KEM-768):
//    1. Initiator generates ephemeral ML-KEM-768 keypair, sends public key
//    2. Responder encapsulates a shared secret → sends ciphertext
//    3. Initiator decapsulates → both have shared secret
//    4. Derive session keys via HKDF-SHA3-256
//
// This is a KEM-based handshake (not DH). The initiator must speak first
// (not symmetric), which matches CometBFT's connection model.
//
// Implementation location: node/cometbft/p2p/conn/secret_connection.go
// (in the QNTM CometBFT fork — after setup-cometbft-fork.sh)
//
// Key sizes impact on handshake:
//   Classical: 32 bytes pubkey + 32 bytes pubkey = 64 bytes exchanged
//   ML-KEM-768: 1184 bytes pubkey + 1088 bytes ciphertext = 2272 bytes exchanged
//   Impact: ~35ms additional latency at 1 Gbps — acceptable for P2P connections
package config

import "github.com/qntmchain/qntm-protocol/crypto/mlkem"

// MLKEMP2PLevel is the ML-KEM security level used for P2P session key exchange.
// ML-KEM-768 provides NIST Category 3 (~128-bit quantum security).
const MLKEMP2PLevel = mlkem.Level3

// P2PHandshakeConfig documents the ML-KEM parameters for the P2P handshake.
// These constants are used in node/cometbft/p2p/conn/secret_connection.go.
var P2PHandshakeConfig = struct {
	KEMAlgorithm    string
	PublicKeySize   int
	CiphertextSize  int
	SharedSecretSize int
	SessionKeyDerivation string
}{
	KEMAlgorithm:    "ML-KEM-768 (FIPS 203)",
	PublicKeySize:   1184,
	CiphertextSize:  1088,
	SharedSecretSize: 32,
	SessionKeyDerivation: "HKDF-SHA3-256(sharedSecret, nonce, \"qntm-p2p-v1\")",
}
