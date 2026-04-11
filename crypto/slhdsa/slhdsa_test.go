package slhdsa_test

import (
	"bytes"
	"testing"

	"github.com/qntmchain/qntm-protocol/crypto/slhdsa"
)

// testVariants covers SHA2-128s and SHA2-256s.
// SHA2-128f is excluded from standard test runs (large signatures, slow signing).
var testVariants = []struct {
	variant slhdsa.Variant
	name    string
}{
	{slhdsa.SHA2128s, "SPHINCS+-SHA2-128s"},
	{slhdsa.SHA2256s, "SPHINCS+-SHA2-256s"},
}

func TestGenerateKey(t *testing.T) {
	for _, tc := range testVariants {
		t.Run(tc.name, func(t *testing.T) {
			pub, priv, err := slhdsa.GenerateKey(tc.variant)
			if err != nil {
				t.Fatalf("GenerateKey: %v", err)
			}
			if len(pub) == 0 {
				t.Fatal("public key is empty")
			}
			if len(priv) == 0 {
				t.Fatal("private key is empty")
			}

			pub2, _, err := slhdsa.GenerateKey(tc.variant)
			if err != nil {
				t.Fatalf("GenerateKey (second): %v", err)
			}
			if bytes.Equal(pub, pub2) {
				t.Error("two keypairs produced identical public keys")
			}
		})
	}
}

func TestSignVerify(t *testing.T) {
	message := []byte("QNTM: FIPS 205 SLH-DSA archival signing test")

	for _, tc := range testVariants {
		t.Run(tc.name, func(t *testing.T) {
			pub, priv, err := slhdsa.GenerateKey(tc.variant)
			if err != nil {
				t.Fatalf("GenerateKey: %v", err)
			}

			sig, err := slhdsa.Sign(priv, message, tc.variant)
			if err != nil {
				t.Fatalf("Sign: %v", err)
			}
			if len(sig) == 0 {
				t.Fatal("signature is empty")
			}

			valid, err := slhdsa.Verify(pub, message, sig, tc.variant)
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
	pub, priv, _ := slhdsa.GenerateKey(slhdsa.SHA2128s)
	wrongPub, _, _ := slhdsa.GenerateKey(slhdsa.SHA2128s)

	sig, _ := slhdsa.Sign(priv, message, slhdsa.SHA2128s)

	valid, err := slhdsa.Verify(wrongPub, message, sig, slhdsa.SHA2128s)
	if err != nil {
		t.Fatalf("Verify (wrong key): %v", err)
	}
	if valid {
		t.Fatal("signature verified under wrong public key — critical failure")
	}
	_ = pub
}

func TestVerifyRejectsTamperedSignature(t *testing.T) {
	pub, priv, _ := slhdsa.GenerateKey(slhdsa.SHA2128s)
	msg := []byte("test message")
	sig, _ := slhdsa.Sign(priv, msg, slhdsa.SHA2128s)

	tampered := make(slhdsa.Signature, len(sig))
	copy(tampered, sig)
	tampered[len(tampered)/2] ^= 0xFF

	valid, err := slhdsa.Verify(pub, msg, tampered, slhdsa.SHA2128s)
	if err != nil {
		t.Fatalf("Verify (tampered): %v", err)
	}
	if valid {
		t.Fatal("tampered signature accepted — critical failure")
	}
}

func TestEmptyInputsRejected(t *testing.T) {
	pub, priv, _ := slhdsa.GenerateKey(slhdsa.SHA2128s)
	sig, _ := slhdsa.Sign(priv, []byte("msg"), slhdsa.SHA2128s)

	if _, err := slhdsa.Sign(nil, []byte("msg"), slhdsa.SHA2128s); err == nil {
		t.Error("Sign with nil key should error")
	}
	if _, err := slhdsa.Verify(nil, []byte("msg"), sig, slhdsa.SHA2128s); err == nil {
		t.Error("Verify with nil pubkey should error")
	}
	if _, err := slhdsa.Verify(pub, []byte("msg"), nil, slhdsa.SHA2128s); err == nil {
		t.Error("Verify with nil signature should error")
	}
}

// BenchmarkSign_SHA2128s documents signing latency.
// SLH-DSA is intentionally slow — this benchmark exists to surface regressions.
func BenchmarkSign_SHA2128s(b *testing.B) {
	_, priv, _ := slhdsa.GenerateKey(slhdsa.SHA2128s)
	msg := []byte("benchmark message")
	b.ResetTimer()
	for b.Loop() {
		if _, err := slhdsa.Sign(priv, msg, slhdsa.SHA2128s); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkVerify_SHA2128s(b *testing.B) {
	pub, priv, _ := slhdsa.GenerateKey(slhdsa.SHA2128s)
	msg := []byte("benchmark message")
	sig, _ := slhdsa.Sign(priv, msg, slhdsa.SHA2128s)
	b.ResetTimer()
	for b.Loop() {
		if _, err := slhdsa.Verify(pub, msg, sig, slhdsa.SHA2128s); err != nil {
			b.Fatal(err)
		}
	}
}
