package genesis_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/qntmchain/qntm-protocol/consensus/genesis"
	"github.com/qntmchain/qntm-protocol/consensus/validator"
)

func makeValidator(t *testing.T) validator.MLDSAPubKey {
	t.Helper()
	priv, err := validator.GenKey()
	if err != nil {
		t.Fatalf("GenKey: %v", err)
	}
	pub, ok := priv.PubKey().(validator.MLDSAPubKey)
	if !ok {
		t.Fatal("PubKey is not MLDSAPubKey")
	}
	return pub
}

func TestNewGenesisValidator(t *testing.T) {
	pub := makeValidator(t)

	gv, err := genesis.NewGenesisValidator(pub, 10, "validator-0")
	if err != nil {
		t.Fatalf("NewGenesisValidator: %v", err)
	}

	if gv.Name != "validator-0" {
		t.Errorf("Name: got %q, want %q", gv.Name, "validator-0")
	}
	if gv.Power != "10" {
		t.Errorf("Power: got %q, want %q", gv.Power, "10")
	}
	if gv.PubKey.Type != genesis.PubKeyAminoType {
		t.Errorf("PubKey.Type: got %q, want %q", gv.PubKey.Type, genesis.PubKeyAminoType)
	}
	if len(gv.Address) != 40 {
		t.Errorf("Address length: got %d, want 40 (hex)", len(gv.Address))
	}
	if len(gv.PubKey.Value) == 0 {
		t.Error("PubKey.Value is empty")
	}
}

func TestDefaultGenesisDoc(t *testing.T) {
	pub := makeValidator(t)
	gv, _ := genesis.NewGenesisValidator(pub, 10, "validator-0")

	doc := genesis.DefaultGenesisDoc(genesis.ChainIDTestnet, []GenesisValidator{gv})

	if doc.ChainID != genesis.ChainIDTestnet {
		t.Errorf("ChainID: got %q, want %q", doc.ChainID, genesis.ChainIDTestnet)
	}
	if doc.InitialHeight != 1 {
		t.Errorf("InitialHeight: got %d, want 1", doc.InitialHeight)
	}
	if len(doc.Validators) != 1 {
		t.Errorf("Validators: got %d, want 1", len(doc.Validators))
	}
	if len(doc.ConsensusParams.Validator.PubKeyTypes) != 1 {
		t.Error("PubKeyTypes should have exactly one entry (ml-dsa-65)")
	}
	if doc.ConsensusParams.Validator.PubKeyTypes[0] != genesis.PubKeyAminoType {
		t.Errorf("PubKeyTypes[0]: got %q, want %q",
			doc.ConsensusParams.Validator.PubKeyTypes[0], genesis.PubKeyAminoType)
	}
}

func TestWriteReadGenesisFile(t *testing.T) {
	pub := makeValidator(t)
	gv, _ := genesis.NewGenesisValidator(pub, 10, "validator-0")
	doc := genesis.DefaultGenesisDoc(genesis.ChainIDTestnet, []GenesisValidator{gv})

	dir := t.TempDir()
	path := filepath.Join(dir, "genesis.json")

	if err := genesis.WriteGenesisFile(path, doc); err != nil {
		t.Fatalf("WriteGenesisFile: %v", err)
	}

	if _, err := os.Stat(path); err != nil {
		t.Fatalf("genesis.json not created: %v", err)
	}

	loaded, err := genesis.ReadGenesisFile(path)
	if err != nil {
		t.Fatalf("ReadGenesisFile: %v", err)
	}

	if loaded.ChainID != doc.ChainID {
		t.Errorf("ChainID mismatch after round-trip")
	}
	if len(loaded.Validators) != len(doc.Validators) {
		t.Errorf("Validators count mismatch after round-trip")
	}
}

func TestGenesisIsValidJSON(t *testing.T) {
	pub := makeValidator(t)
	gv, _ := genesis.NewGenesisValidator(pub, 10, "validator-0")
	doc := genesis.DefaultGenesisDoc(genesis.ChainIDTestnet, []GenesisValidator{gv})

	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}

	var check map[string]interface{}
	if err := json.Unmarshal(data, &check); err != nil {
		t.Fatalf("genesis JSON is invalid: %v", err)
	}
}

func TestNegativePowerRejected(t *testing.T) {
	pub := makeValidator(t)
	if _, err := genesis.NewGenesisValidator(pub, 0, "v"); err == nil {
		t.Error("zero voting power should be rejected")
	}
	if _, err := genesis.NewGenesisValidator(pub, -1, "v"); err == nil {
		t.Error("negative voting power should be rejected")
	}
}

// GenesisValidator is an alias for use in test to avoid package-qualified names.
type GenesisValidator = genesis.GenesisValidator
