package tx_test

import (
	"bytes"
	"testing"

	"github.com/qntmchain/qntm-protocol/node/tx"
)

func TestGenerateKey(t *testing.T) {
	priv, err := tx.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}

	if len(priv.Bytes()) != tx.PrivKeySize {
		t.Errorf("private key: got %d bytes, want %d", len(priv.Bytes()), tx.PrivKeySize)
	}

	pub := priv.PubKey()
	if len(pub.Bytes()) != tx.PubKeySize {
		t.Errorf("public key: got %d bytes, want %d", len(pub.Bytes()), tx.PubKeySize)
	}
	if pub.Algorithm() != tx.SignatureAlgorithm {
		t.Errorf("Algorithm: got %q, want %q", pub.Algorithm(), tx.SignatureAlgorithm)
	}
}

func TestSignVerifyTransaction(t *testing.T) {
	priv, _ := tx.GenerateKey()

	// Simulate a Cosmos SDK SignDoc (serialised protobuf bytes).
	txBytes := []byte(`{"body":{"messages":[{"@type":"/cosmos.bank.v1beta1.MsgSend","amount":[{"amount":"1000000","denom":"uqntm"}]}]}}`)

	sig, err := priv.Sign(txBytes)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	if len(sig) == 0 {
		t.Fatal("signature is empty")
	}
	if len(sig) > tx.MaxSignatureSize {
		t.Errorf("signature too large: %d bytes (max %d)", len(sig), tx.MaxSignatureSize)
	}

	if !priv.PubKey().VerifySignature(txBytes, sig) {
		t.Fatal("valid transaction signature rejected")
	}
}

func TestSignRejectsEmptyTx(t *testing.T) {
	priv, _ := tx.GenerateKey()
	if _, err := priv.Sign(nil); err == nil {
		t.Error("Sign with nil txBytes should error")
	}
	if _, err := priv.Sign([]byte{}); err == nil {
		t.Error("Sign with empty txBytes should error")
	}
}

func TestVerifyRejectsWrongKey(t *testing.T) {
	priv, _ := tx.GenerateKey()
	wrongPriv, _ := tx.GenerateKey()

	txBytes := []byte("transfer 100 QNTM to qntm1xyz")
	sig, _ := priv.Sign(txBytes)

	if wrongPriv.PubKey().VerifySignature(txBytes, sig) {
		t.Fatal("signature verified with wrong key — critical failure")
	}
}

func TestVerifyRejectsTamperedTx(t *testing.T) {
	priv, _ := tx.GenerateKey()
	txBytes := []byte("send 100 QNTM")
	sig, _ := priv.Sign(txBytes)

	if priv.PubKey().VerifySignature([]byte("send 1000 QNTM"), sig) {
		t.Fatal("tampered transaction accepted — critical failure")
	}
}

func TestPrivKeyRoundtrip(t *testing.T) {
	priv, _ := tx.GenerateKey()
	b := priv.Bytes()

	loaded, err := tx.NewPrivKeyFromBytes(b)
	if err != nil {
		t.Fatalf("NewPrivKeyFromBytes: %v", err)
	}

	if !bytes.Equal(priv.Bytes(), loaded.Bytes()) {
		t.Error("private key round-trip failed")
	}

	// Loaded key must produce valid signatures.
	txBytes := []byte("round-trip transaction")
	sig, _ := loaded.Sign(txBytes)
	if !loaded.PubKey().VerifySignature(txBytes, sig) {
		t.Fatal("round-trip key cannot verify its own signatures")
	}
}

func TestTransactionSigningLifecycle(t *testing.T) {
	// Full lifecycle: keygen → sign → verify
	// This mirrors the flow: wallet creates key, signs tx, node verifies.

	// 1. Wallet generates signing key.
	priv, err := tx.GenerateKey()
	if err != nil {
		t.Fatalf("Wallet: GenerateKey: %v", err)
	}

	// 2. Wallet constructs and signs the transaction.
	signDoc := []byte(`{"chain_id":"qntm-testnet-1","account_number":"1","sequence":"0","body_bytes":"...","auth_info_bytes":"..."}`)
	sig, err := priv.Sign(signDoc)
	if err != nil {
		t.Fatalf("Wallet: Sign: %v", err)
	}

	// 3. Node receives transaction and verifies signature.
	// In production: the AnteHandler calls PubKey().VerifySignature()
	pubKey := priv.PubKey()
	if !pubKey.VerifySignature(signDoc, sig) {
		t.Fatal("Node: signature verification failed")
	}

	// 4. Ensure the signature is not valid for a different SignDoc.
	differentSignDoc := []byte(`{"chain_id":"qntm-testnet-1","account_number":"1","sequence":"1","body_bytes":"...","auth_info_bytes":"..."}`)
	if pubKey.VerifySignature(differentSignDoc, sig) {
		t.Fatal("Node: signature valid for wrong SignDoc — replay attack possible")
	}
}

func BenchmarkSign(b *testing.B) {
	priv, _ := tx.GenerateKey()
	txBytes := make([]byte, 256) // typical tx size
	b.ResetTimer()
	for b.Loop() {
		if _, err := priv.Sign(txBytes); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkVerify(b *testing.B) {
	priv, _ := tx.GenerateKey()
	txBytes := make([]byte, 256)
	sig, _ := priv.Sign(txBytes)
	pub := priv.PubKey()
	b.ResetTimer()
	for b.Loop() {
		pub.VerifySignature(txBytes, sig)
	}
}
