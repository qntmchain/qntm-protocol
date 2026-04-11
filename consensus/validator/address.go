package validator

import "github.com/cometbft/cometbft/crypto/tmhash"

// MLDSAPubKey_AddressFromBytes derives a CometBFT address from raw ML-DSA-65
// public key bytes without constructing a full MLDSAPubKey value.
// Used by the P2P layer to derive NodeIDs efficiently.
func MLDSAPubKey_AddressFromBytes(pubKeyBytes []byte) []byte {
	return tmhash.SumTruncated(pubKeyBytes)
}
