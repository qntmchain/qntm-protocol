package mldsa_test

import (
	"bytes"
	"testing"

	"github.com/qntmchain/qntm-protocol/crypto/mldsa"
)

// testLevels covers all three ML-DSA parameter sets.
var testLevels = []struct {
	level mldsa.Level
	name  string
}{
	{mldsa.Level2, "ML-DSA-44"},
	{mldsa.Level3, "ML-DSA-65"},
	{mldsa.Level5, "ML-DSA-87"},
}

func TestGenerateKey(t *testing.T) {
	for _, tc := range testLevels {
		t.Run(tc.name, func(t *testing.T) {
			pub, priv, err := mldsa.GenerateKey(tc.level)
			if err != nil {
				t.Fatalf("GenerateKey: %v", err)
			}
			if len(pub) == 0 {
				t.Fatal("public key is empty")
			}
			if len(priv) == 0 {
				t.Fatal("private key is empty")
			}

			// Two keypairs must differ.
			pub2, priv2, err := mldsa.GenerateKey(tc.level)
			if err != nil {
				t.Fatalf("GenerateKey (second): %v", err)
			}
			if bytes.Equal(pub, pub2) {
				t.Error("two keypairs produced identical public keys")
			}
			if bytes.Equal(priv, priv2) {
				t.Error("two keypairs produced identical private keys")
			}
		})
	}
}

func TestSignVerify(t *testing.T) {
	message := []byte("QNTM: post-quantum blockchain — FIPS 204 ML-DSA signing test")

	for _, tc := range testLevels {
		t.Run(tc.name, func(t *testing.T) {
			pub, priv, err := mldsa.GenerateKey(tc.level)
			if err != nil {
				t.Fatalf("GenerateKey: %v", err)
			}

			sig, err := mldsa.Sign(priv, message, tc.level)
			if err != nil {
				t.Fatalf("Sign: %v", err)
			}
			if len(sig) == 0 {
				t.Fatal("signature is empty")
			}

			valid, err := mldsa.Verify(pub, message, sig, tc.level)
			if err != nil {
				t.Fatalf("Verify: %v", err)
			}
			if !valid {
				t.Fatal("valid signature rejected")
			}
		})
	}
}

func TestVerifyRejectsWrongKey(t *testing.T) {
	message := []byte("test message")
	pub, priv, _ := mldsa.GenerateKey(mldsa.Level3)
	wrongPub, _, _ := mldsa.GenerateKey(mldsa.Level3)

	sig, err := mldsa.Sign(priv, message, mldsa.Level3)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	valid, err := mldsa.Verify(wrongPub, message, sig, mldsa.Level3)
	if err != nil {
		t.Fatalf("Verify (wrong key): %v", err)
	}
	if valid {
		t.Fatal("signature verified under wrong public key — critical failure")
	}

	// Suppress unused variable warning.
	_ = pub
}

func TestVerifyRejectsWrongMessage(t *testing.T) {
	pub, priv, _ := mldsa.GenerateKey(mldsa.Level3)
	sig, _ := mldsa.Sign(priv, []byte("original message"), mldsa.Level3)

	valid, err := mldsa.Verify(pub, []byte("tampered message"), sig, mldsa.Level3)
	if err != nil {
		t.Fatalf("Verify (wrong message): %v", err)
	}
	if valid {
		t.Fatal("signature verified over tampered message — critical failure")
	}
}

func TestVerifyRejectsTamperedSignature(t *testing.T) {
	pub, priv, _ := mldsa.GenerateKey(mldsa.Level3)
	message := []byte("test message")
	sig, _ := mldsa.Sign(priv, message, mldsa.Level3)

	// Flip a byte in the middle of the signature.
	tampered := make(mldsa.Signature, len(sig))
	copy(tampered, sig)
	tampered[len(tampered)/2] ^= 0xFF

	valid, err := mldsa.Verify(pub, message, tampered, mldsa.Level3)
	if err != nil {
		t.Fatalf("Verify (tampered sig): %v", err)
	}
	if valid {
		t.Fatal("tampered signature accepted — critical failure")
	}
}

func TestEmptyInputsRejected(t *testing.T) {
	pub, priv, _ := mldsa.GenerateKey(mldsa.Level3)
	sig, _ := mldsa.Sign(priv, []byte("msg"), mldsa.Level3)

	if _, err := mldsa.Sign(nil, []byte("msg"), mldsa.Level3); err == nil {
		t.Error("Sign with nil key should error")
	}
	if _, err := mldsa.Verify(nil, []byte("msg"), sig, mldsa.Level3); err == nil {
		t.Error("Verify with nil pubkey should error")
	}
	if _, err := mldsa.Verify(pub, []byte("msg"), nil, mldsa.Level3); err == nil {
		t.Error("Verify with nil signature should error")
	}
}

func TestKeySizes(t *testing.T) {
	for _, tc := range testLevels {
		t.Run(tc.name, func(t *testing.T) {
			pub, priv, _ := mldsa.GenerateKey(tc.level)

			expectedPubSize, err := mldsa.PublicKeySize(tc.level)
			if err != nil {
				t.Fatalf("PublicKeySize: %v", err)
			}
			if len(pub) != expectedPubSize {
				t.Errorf("public key: got %d bytes, want %d", len(pub), expectedPubSize)
			}

			expectedPrivSize, err := mldsa.PrivateKeySize(tc.level)
			if err != nil {
				t.Fatalf("PrivateKeySize: %v", err)
			}
			if len(priv) != expectedPrivSize {
				t.Errorf("private key: got %d bytes, want %d", len(priv), expectedPrivSize)
			}
		})
	}
}

func BenchmarkGenerateKey_Level3(b *testing.B) {
	for b.Loop() {
		if _, _, err := mldsa.GenerateKey(mldsa.Level3); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSign_Level3(b *testing.B) {
	_, priv, _ := mldsa.GenerateKey(mldsa.Level3)
	msg := []byte("benchmark message")
	b.ResetTimer()
	for b.Loop() {
		if _, err := mldsa.Sign(priv, msg, mldsa.Level3); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkVerify_Level3(b *testing.B) {
	pub, priv, _ := mldsa.GenerateKey(mldsa.Level3)
	msg := []byte("benchmark message")
	sig, _ := mldsa.Sign(priv, msg, mldsa.Level3)
	b.ResetTimer()
	for b.Loop() {
		if _, err := mldsa.Verify(pub, msg, sig, mldsa.Level3); err != nil {
			b.Fatal(err)
		}
	}
}
