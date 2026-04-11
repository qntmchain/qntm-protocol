package validator_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/qntmchain/qntm-protocol/consensus/validator"
)

func TestGenKey(t *testing.T) {
	priv, err := validator.GenKey()
	if err != nil {
		t.Fatalf("GenKey: %v", err)
	}

	// Private key must be non-empty.
	if len(priv.Bytes()) == 0 {
		t.Fatal("private key bytes are empty")
	}
	if len(priv.Bytes()) != validator.PrivKeySize {
		t.Errorf("private key: got %d bytes, want %d", len(priv.Bytes()), validator.PrivKeySize)
	}

	// Public key must be non-empty.
	pub := priv.PubKey()
	if len(pub.Bytes()) != validator.PubKeySize {
		t.Errorf("public key: got %d bytes, want %d", len(pub.Bytes()), validator.PubKeySize)
	}

	// Two keys must differ.
	priv2, _ := validator.GenKey()
	if bytes.Equal(priv.Bytes(), priv2.Bytes()) {
		t.Error("two generated keys are identical")
	}
}

func TestSignVerify(t *testing.T) {
	priv, err := validator.GenKey()
	if err != nil {
		t.Fatalf("GenKey: %v", err)
	}
	pub := priv.PubKey()

	// Vote bytes — matches CometBFT's SignBytes pattern.
	voteBytes := []byte(`{"chain_id":"qntm-testnet-1","type":"vote","height":1,"round":0}`)

	sig, err := priv.Sign(voteBytes)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if len(sig) == 0 {
		t.Fatal("signature is empty")
	}
	if len(sig) > validator.SignatureSize {
		t.Errorf("signature too large: %d bytes (max %d)", len(sig), validator.SignatureSize)
	}

	if !pub.VerifySignature(voteBytes, sig) {
		t.Fatal("valid vote signature rejected")
	}
}

func TestVerifyRejectsWrongKey(t *testing.T) {
	priv, _ := validator.GenKey()
	wrongPriv, _ := validator.GenKey()
	wrongPub := wrongPriv.PubKey()

	msg := []byte("vote bytes")
	sig, _ := priv.Sign(msg)

	if wrongPub.VerifySignature(msg, sig) {
		t.Fatal("signature verified under wrong public key — critical failure")
	}
}

func TestVerifyRejectsTamperedMsg(t *testing.T) {
	priv, _ := validator.GenKey()
	pub := priv.PubKey()

	sig, _ := priv.Sign([]byte("original vote"))
	if pub.VerifySignature([]byte("tampered vote"), sig) {
		t.Fatal("signature verified over tampered message — critical failure")
	}
}

func TestVerifyRejectsTamperedSig(t *testing.T) {
	priv, _ := validator.GenKey()
	pub := priv.PubKey()
	msg := []byte("vote")
	sig, _ := priv.Sign(msg)

	tampered := make([]byte, len(sig))
	copy(tampered, sig)
	tampered[len(tampered)/2] ^= 0xFF

	if pub.VerifySignature(msg, tampered) {
		t.Fatal("tampered signature accepted — critical failure")
	}
}

func TestAddress(t *testing.T) {
	priv, _ := validator.GenKey()
	addr := priv.PubKey().Address()

	if len(addr) != 20 {
		t.Errorf("address: got %d bytes, want 20", len(addr))
	}

	// Same key always produces the same address.
	addr2 := priv.PubKey().Address()
	if !bytes.Equal(addr, addr2) {
		t.Error("address is not deterministic")
	}

	// Different keys produce different addresses.
	priv2, _ := validator.GenKey()
	addr3 := priv2.PubKey().Address()
	if bytes.Equal(addr, addr3) {
		t.Error("different keys produced the same address")
	}
}

func TestEquals(t *testing.T) {
	priv, _ := validator.GenKey()
	priv2, _ := validator.GenKey()

	if !priv.Equals(priv) {
		t.Error("key should equal itself")
	}
	if priv.Equals(priv2) {
		t.Error("different keys should not be equal")
	}

	pub := priv.PubKey()
	pub2 := priv2.PubKey()
	if !pub.Equals(pub) {
		t.Error("pubkey should equal itself")
	}
	if pub.Equals(pub2) {
		t.Error("different pubkeys should not be equal")
	}
}

func TestKeyType(t *testing.T) {
	priv, _ := validator.GenKey()
	if priv.Type() != validator.KeyType {
		t.Errorf("PrivKey.Type(): got %q, want %q", priv.Type(), validator.KeyType)
	}
	if priv.PubKey().Type() != validator.KeyType {
		t.Errorf("PubKey.Type(): got %q, want %q", priv.PubKey().Type(), validator.KeyType)
	}
}

func TestPrivKeyRoundtrip(t *testing.T) {
	priv, _ := validator.GenKey()

	// Serialise to JSON.
	data, err := json.Marshal(priv)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	// Deserialise.
	var loaded validator.MLDSAPrivKey
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if !priv.Equals(loaded) {
		t.Error("private key round-trip failed")
	}

	// Verify that the loaded key can still sign and verify.
	msg := []byte("round-trip test")
	sig, _ := loaded.Sign(msg)
	if !loaded.PubKey().VerifySignature(msg, sig) {
		t.Fatal("round-trip key cannot verify its own signatures")
	}
}

func TestNewPrivKeyFromBytes(t *testing.T) {
	priv, _ := validator.GenKey()
	b := priv.Bytes()

	loaded, err := validator.NewPrivKeyFromBytes(b)
	if err != nil {
		t.Fatalf("NewPrivKeyFromBytes: %v", err)
	}
	if !priv.Equals(loaded) {
		t.Error("key loaded from bytes does not match original")
	}

	// Wrong length.
	if _, err := validator.NewPrivKeyFromBytes([]byte{1, 2, 3}); err == nil {
		t.Error("NewPrivKeyFromBytes with wrong length should error")
	}
}

func TestBlockSigningLifecycle(t *testing.T) {
	// Simulate the block signing lifecycle:
	// 1. Validator generates key
	// 2. Signs a vote
	// 3. Other validators verify
	// 4. Signs a proposal
	// 5. Other validators verify

	validatorKey, err := validator.GenKey()
	if err != nil {
		t.Fatalf("GenKey: %v", err)
	}
	validatorPub := validatorKey.PubKey()

	// Step 2: Sign vote.
	voteBytes := []byte(`{"type":"precommit","height":100,"round":0,"block_id":"AABBCC"}`)
	voteSig, err := validatorKey.Sign(voteBytes)
	if err != nil {
		t.Fatalf("Sign vote: %v", err)
	}
	if !validatorPub.VerifySignature(voteBytes, voteSig) {
		t.Fatal("vote signature verification failed")
	}

	// Step 4: Sign proposal.
	proposalBytes := []byte(`{"type":"proposal","height":100,"round":0,"pol_round":-1}`)
	proposalSig, err := validatorKey.Sign(proposalBytes)
	if err != nil {
		t.Fatalf("Sign proposal: %v", err)
	}
	if !validatorPub.VerifySignature(proposalBytes, proposalSig) {
		t.Fatal("proposal signature verification failed")
	}

	// Vote and proposal signatures must differ (different messages).
	if bytes.Equal(voteSig, proposalSig) {
		t.Error("vote and proposal produced identical signatures (should differ)")
	}
}
