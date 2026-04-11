// Package genesis provides helpers for building QNTM genesis.json with ML-DSA validators.
//
// CometBFT's genesis.json validator entries use a pubkey field with a type/value pair.
// For QNTM, the type is "ml-dsa-65" and the value is the base64-encoded ML-DSA-65
// public key (1952 bytes).
//
// Example genesis validator entry:
//
//	{
//	  "address": "ABCDEF0123456789ABCDEF0123456789ABCDEF01",
//	  "pub_key": {
//	    "type": "tendermint/PubKeyMLDSA65",
//	    "value": "<base64-encoded 1952-byte public key>"
//	  },
//	  "power": "10",
//	  "name": "validator-0"
//	}
package genesis

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/qntmchain/qntm-protocol/consensus/validator"
)

const (
	// ChainID is the QNTM testnet chain identifier.
	ChainIDTestnet = "qntm-testnet-1"

	// PubKeyAminoType is the Amino type string for ML-DSA-65 public keys.
	// Used in genesis.json and CometBFT's key registry.
	PubKeyAminoType = "tendermint/PubKeyMLDSA65"
)

// GenesisValidator is a validator entry in genesis.json.
type GenesisValidator struct {
	Address string        `json:"address"`
	PubKey  GenesisPubKey `json:"pub_key"`
	Power   string        `json:"power"`
	Name    string        `json:"name"`
}

// GenesisPubKey is the pubkey field in a genesis validator entry.
type GenesisPubKey struct {
	Type  string `json:"type"`
	Value string `json:"value"` // base64-encoded public key bytes
}

// GenesisDoc is the minimal genesis.json structure for QNTM.
// Full CometBFT GenesisDoc has more fields; this covers the validator-relevant subset.
type GenesisDoc struct {
	GenesisTime     time.Time          `json:"genesis_time"`
	ChainID         string             `json:"chain_id"`
	InitialHeight   int64              `json:"initial_height"`
	ConsensusParams ConsensusParams    `json:"consensus_params"`
	Validators      []GenesisValidator `json:"validators"`
	AppHash         string             `json:"app_hash"`
}

// ConsensusParams holds the consensus-relevant genesis parameters.
type ConsensusParams struct {
	Block     BlockParams     `json:"block"`
	Validator ValidatorParams `json:"validator"`
}

// BlockParams sets the block size and time parameters.
type BlockParams struct {
	MaxBytes int64 `json:"max_bytes"`
	MaxGas   int64 `json:"max_gas"`
}

// ValidatorParams specifies the allowed public key types.
type ValidatorParams struct {
	PubKeyTypes []string `json:"pub_key_types"`
}

// NewGenesisValidator creates a GenesisValidator entry from an ML-DSA public key.
func NewGenesisValidator(pubKey validator.MLDSAPubKey, votingPower int64, name string) (GenesisValidator, error) {
	if err := pubKey.ValidateBasic(); err != nil {
		return GenesisValidator{}, fmt.Errorf("genesis: invalid public key: %w", err)
	}
	if votingPower <= 0 {
		return GenesisValidator{}, errors.New("genesis: voting power must be positive")
	}

	addr := pubKey.Address()
	return GenesisValidator{
		Address: hex.EncodeToString(addr),
		PubKey: GenesisPubKey{
			Type:  PubKeyAminoType,
			Value: base64.StdEncoding.EncodeToString(pubKey.Bytes()),
		},
		Power: fmt.Sprintf("%d", votingPower),
		Name:  name,
	}, nil
}

// DefaultGenesisDoc creates a minimal QNTM testnet genesis with the given validators.
func DefaultGenesisDoc(chainID string, validators []GenesisValidator) GenesisDoc {
	if chainID == "" {
		chainID = ChainIDTestnet
	}
	return GenesisDoc{
		GenesisTime:   time.Now().UTC().Truncate(time.Second),
		ChainID:       chainID,
		InitialHeight: 1,
		ConsensusParams: ConsensusParams{
			Block: BlockParams{
				MaxBytes: 22020096, // 21 MB — standard CometBFT default
				MaxGas:   -1,       // unlimited
			},
			Validator: ValidatorParams{
				PubKeyTypes: []string{PubKeyAminoType},
			},
		},
		Validators: validators,
		AppHash:    "",
	}
}

// WriteGenesisFile serialises a GenesisDoc to a JSON file at path.
func WriteGenesisFile(path string, doc GenesisDoc) error {
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return fmt.Errorf("genesis: marshal: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("genesis: write %s: %w", path, err)
	}
	return nil
}

// ReadGenesisFile reads and parses a genesis.json file.
func ReadGenesisFile(path string) (GenesisDoc, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return GenesisDoc{}, fmt.Errorf("genesis: read %s: %w", path, err)
	}
	var doc GenesisDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return GenesisDoc{}, fmt.Errorf("genesis: parse %s: %w", path, err)
	}
	return doc, nil
}
