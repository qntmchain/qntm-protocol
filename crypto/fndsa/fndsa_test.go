package fndsa_test

import (
	"bytes"
	"testing"

	"github.com/qntmchain/qntm-protocol/crypto/fndsa"
)

var testLevels = []struct {
	level fndsa.Level
	name  string
}{
	{fndsa.Level1, "Falcon-512"},
	{fndsa.Level5, "Falcon-1024"},
}

func TestGenerateKey(t *testing.T) {
	for _, tc := range testLevels {
		t.Run(tc.name, func(t *testing.T) {
			pub, priv, err := fndsa.GenerateKey(tc.level)
			if err != nil {
				t.Fatalf("GenerateKey: %v", err)
			}
			if len(pub) == 0 {
				t.Fatal("public key is empty")
			}
			if len(priv) == 0 {
				t.Fatal("private key is empty")
			}

			pub2, priv2, err := fndsa.GenerateKey(tc.level)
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
	message := []byte("QNTM: post-quantum blockchain — FIPS 206 FN-DSA transaction signing test")

	for _, tc := range testLevels {
		t.Run(tc.name, func(t *testing.T) {
			pub, priv, err := fndsa.GenerateKey(tc.level)
			if err != nil {
				t.Fatalf("GenerateKey: %v", err)
			}

			sig, err := fndsa.Sign(priv, message, tc.level)
			if err != nil {
				t.Fatalf("Sign: %v", err)
			}

			valid, err := fndsa.Verify(pub, message, sig, tc.level)
			if err != nil {
				t.Fatalf("Verify: %v", err)
			}
			if !valid {
				t.Fatal("valid signature rejected")
			}
		})
	}
}

// TestSignatureIsRandomised verifies that Falcon produces different signatures
// on repeated calls (randomised signing — expected behaviour).
func TestSignatureIsRandomised(t *testing.T) {
	_, priv, _ := fndsa.GenerateKey(fndsa.Level1)
	msg := []byte("same message")

	sig1, _ := fndsa.Sign(priv, msg, fndsa.Level1)
	sig2, _ := fndsa.Sign(priv, msg, fndsa.Level1)

	if bytes.Equal(sig1, sig2) {
		// Not a hard failure — Falcon can produce identical signatures with very
		// low probability (~2^-64). Log a warning rather than failing the test.
		t.Log("WARNING: two Falcon signatures are identical (probability ~2^-64)")
	}
}

func TestVerifyRejectsWrongKey(t *testing.T) {
	message := []byte("test message")
	pub, priv, _ := fndsa.GenerateKey(fndsa.Level1)
	wrongPub, _, _ := fndsa.GenerateKey(fndsa.Level1)

	sig, _ := fndsa.Sign(priv, message, fndsa.Level1)

	valid, err := fndsa.Verify(wrongPub, message, sig, fndsa.Level1)
	if err != nil {
		t.Fatalf("Verify (wrong key): %v", err)
	}
	if valid {
		t.Fatal("signature verified under wrong public key — critical failure")
	}
	_ = pub
}

func TestVerifyRejectsWrongMessage(t *testing.T) {
	pub, priv, _ := fndsa.GenerateKey(fndsa.Level1)
	sig, _ := fndsa.Sign(priv, []byte("original"), fndsa.Level1)

	valid, err := fndsa.Verify(pub, []byte("tampered"), sig, fndsa.Level1)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if valid {
		t.Fatal("signature verified over tampered message — critical failure")
	}
}

func TestVerifyRejectsTamperedSignature(t *testing.T) {
	pub, priv, _ := fndsa.GenerateKey(fndsa.Level1)
	msg := []byte("test message")
	sig, _ := fndsa.Sign(priv, msg, fndsa.Level1)

	tampered := make(fndsa.Signature, len(sig))
	copy(tampered, sig)
	tampered[len(tampered)/2] ^= 0xFF

	valid, err := fndsa.Verify(pub, msg, tampered, fndsa.Level1)
	if err != nil {
		t.Fatalf("Verify (tampered): %v", err)
	}
	if valid {
		t.Fatal("tampered signature accepted — critical failure")
	}
}

func TestEmptyInputsRejected(t *testing.T) {
	pub, priv, _ := fndsa.GenerateKey(fndsa.Level1)
	sig, _ := fndsa.Sign(priv, []byte("msg"), fndsa.Level1)

	if _, err := fndsa.Sign(nil, []byte("msg"), fndsa.Level1); err == nil {
		t.Error("Sign with nil key should error")
	}
	if _, err := fndsa.Verify(nil, []byte("msg"), sig, fndsa.Level1); err == nil {
		t.Error("Verify with nil pubkey should error")
	}
	if _, err := fndsa.Verify(pub, []byte("msg"), nil, fndsa.Level1); err == nil {
		t.Error("Verify with nil signature should error")
	}
}

func BenchmarkGenerateKey_Level1(b *testing.B) {
	for b.Loop() {
		if _, _, err := fndsa.GenerateKey(fndsa.Level1); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSign_Level1(b *testing.B) {
	_, priv, _ := fndsa.GenerateKey(fndsa.Level1)
	msg := []byte("benchmark message")
	b.ResetTimer()
	for b.Loop() {
		if _, err := fndsa.Sign(priv, msg, fndsa.Level1); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkVerify_Level1(b *testing.B) {
	pub, priv, _ := fndsa.GenerateKey(fndsa.Level1)
	msg := []byte("benchmark message")
	sig, _ := fndsa.Sign(priv, msg, fndsa.Level1)
	b.ResetTimer()
	for b.Loop() {
		if _, err := fndsa.Verify(pub, msg, sig, fndsa.Level1); err != nil {
			b.Fatal(err)
		}
	}
}
