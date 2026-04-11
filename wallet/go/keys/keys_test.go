package keys_test

import (
	"strings"
	"testing"

	"github.com/qntmchain/qntm-protocol/wallet/go/keys"
)

func TestGenerate(t *testing.T) {
	kp, err := keys.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	if kp.Mnemonic == "" {
		t.Fatal("mnemonic is empty")
	}
	wordCount := len(strings.Fields(kp.Mnemonic))
	if wordCount != 24 {
		t.Errorf("mnemonic: got %d words, want 24", wordCount)
	}
	if len(kp.PublicKey) == 0 {
		t.Fatal("public key is empty")
	}
	if len(kp.PrivateKey) == 0 {
		t.Fatal("private key is empty")
	}
	if !strings.HasPrefix(kp.Address, "qntm1") {
		t.Errorf("address %q does not start with qntm1", kp.Address)
	}
}

func TestGenerateProducesUniqueKeys(t *testing.T) {
	kp1, _ := keys.Generate()
	kp2, _ := keys.Generate()

	if kp1.Mnemonic == kp2.Mnemonic {
		t.Error("two Generate() calls produced identical mnemonics")
	}
	if kp1.Address == kp2.Address {
		t.Error("two Generate() calls produced identical addresses")
	}
}

func TestFromMnemonicIsDeterministic(t *testing.T) {
	kp, _ := keys.Generate()
	mnemonic := kp.Mnemonic

	kp2, err := keys.FromMnemonic(mnemonic)
	if err != nil {
		t.Fatalf("FromMnemonic: %v", err)
	}

	// Same mnemonic must produce same address.
	if kp.Address != kp2.Address {
		t.Errorf("FromMnemonic not deterministic: %q != %q", kp.Address, kp2.Address)
	}
}

func TestFromMnemonicRejectsInvalid(t *testing.T) {
	if _, err := keys.FromMnemonic("not a valid mnemonic"); err == nil {
		t.Error("FromMnemonic should reject invalid mnemonic")
	}
	if _, err := keys.FromMnemonic(""); err == nil {
		t.Error("FromMnemonic should reject empty mnemonic")
	}
}

func TestAddressFormat(t *testing.T) {
	kp, _ := keys.Generate()

	if err := keys.ValidateAddress(kp.Address); err != nil {
		t.Errorf("ValidateAddress: %v", err)
	}
	if err := keys.ValidateAddress("cosmos1notaqntmaddress"); err == nil {
		t.Error("ValidateAddress should reject wrong HRP")
	}
	if err := keys.ValidateAddress("qntm1tooshort"); err == nil {
		t.Error("ValidateAddress should reject too-short address")
	}
}
