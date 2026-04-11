package address_test

import (
	"strings"
	"testing"

	"github.com/qntmchain/qntm-protocol/crypto/mldsa"
	"github.com/qntmchain/qntm-protocol/node/address"
)

func TestFromMLDSAPubKey(t *testing.T) {
	pub, _, err := mldsa.GenerateKey(mldsa.Level3)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}

	addr, err := address.FromMLDSAPubKey(pub)
	if err != nil {
		t.Fatalf("FromMLDSAPubKey: %v", err)
	}

	// Must be 20 bytes.
	if len(addr.Bytes()) != 20 {
		t.Errorf("address bytes: got %d, want 20", len(addr.Bytes()))
	}

	// String must start with qntm1.
	s := addr.String()
	if !strings.HasPrefix(s, "qntm1") {
		t.Errorf("address string %q does not start with qntm1", s)
	}
}

func TestAddressIsDeterministic(t *testing.T) {
	pub, _, _ := mldsa.GenerateKey(mldsa.Level3)

	addr1, _ := address.FromMLDSAPubKey(pub)
	addr2, _ := address.FromMLDSAPubKey(pub)

	if addr1 != addr2 {
		t.Error("same public key produced different addresses")
	}
}

func TestDifferentKeysProduceDifferentAddresses(t *testing.T) {
	pub1, _, _ := mldsa.GenerateKey(mldsa.Level3)
	pub2, _, _ := mldsa.GenerateKey(mldsa.Level3)

	addr1, _ := address.FromMLDSAPubKey(pub1)
	addr2, _ := address.FromMLDSAPubKey(pub2)

	if addr1 == addr2 {
		t.Error("different keys produced the same address")
	}
}

func TestBech32RoundTrip(t *testing.T) {
	pub, _, _ := mldsa.GenerateKey(mldsa.Level3)
	addr, _ := address.FromMLDSAPubKey(pub)

	s := addr.String()
	decoded, err := address.FromBech32(s)
	if err != nil {
		t.Fatalf("FromBech32: %v", err)
	}
	if addr != decoded {
		t.Error("bech32 round-trip failed")
	}
}

func TestFromBech32RejectsWrongHRP(t *testing.T) {
	// cosmos1... address (wrong HRP)
	if _, err := address.FromBech32("cosmos1qxecm6qvkpgapvxaqxp3t5q58zn74m8xsjaxf9"); err == nil {
		t.Error("wrong HRP should be rejected")
	}
}

func TestValidate(t *testing.T) {
	pub, _, _ := mldsa.GenerateKey(mldsa.Level3)
	addr, _ := address.FromMLDSAPubKey(pub)

	if err := address.Validate(addr.String()); err != nil {
		t.Errorf("Validate valid address: %v", err)
	}
	if err := address.Validate("not-an-address"); err == nil {
		t.Error("Validate invalid address should error")
	}
	if err := address.Validate("qntm1"); err == nil {
		t.Error("Validate truncated address should error")
	}
}
