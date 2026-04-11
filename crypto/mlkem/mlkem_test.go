package mlkem_test

import (
	"bytes"
	"testing"

	"github.com/qntmchain/qntm-protocol/crypto/mlkem"
)

var testLevels = []struct {
	level mlkem.Level
	name  string
}{
	{mlkem.Level1, "ML-KEM-512"},
	{mlkem.Level3, "ML-KEM-768"},
	{mlkem.Level5, "ML-KEM-1024"},
}

func TestGenerateKey(t *testing.T) {
	for _, tc := range testLevels {
		t.Run(tc.name, func(t *testing.T) {
			pub, priv, err := mlkem.GenerateKey(tc.level)
			if err != nil {
				t.Fatalf("GenerateKey: %v", err)
			}
			if len(pub) == 0 {
				t.Fatal("public key is empty")
			}
			if len(priv) == 0 {
				t.Fatal("private key is empty")
			}

			pub2, _, err := mlkem.GenerateKey(tc.level)
			if err != nil {
				t.Fatalf("GenerateKey (second): %v", err)
			}
			if bytes.Equal(pub, pub2) {
				t.Error("two keypairs produced identical public keys")
			}
		})
	}
}

func TestEncapsulateDecapsulate(t *testing.T) {
	for _, tc := range testLevels {
		t.Run(tc.name, func(t *testing.T) {
			pub, priv, err := mlkem.GenerateKey(tc.level)
			if err != nil {
				t.Fatalf("GenerateKey: %v", err)
			}

			ct, senderSS, err := mlkem.Encapsulate(pub, tc.level)
			if err != nil {
				t.Fatalf("Encapsulate: %v", err)
			}
			if len(ct) == 0 {
				t.Fatal("ciphertext is empty")
			}
			if len(senderSS) == 0 {
				t.Fatal("sender shared secret is empty")
			}

			recipientSS, err := mlkem.Decapsulate(priv, ct, tc.level)
			if err != nil {
				t.Fatalf("Decapsulate: %v", err)
			}

			// Core correctness: both sides derive the same shared secret.
			if !bytes.Equal(senderSS, recipientSS) {
				t.Fatal("shared secrets do not match — KEM correctness failure")
			}
		})
	}
}

// TestEncapsulationsProduceDifferentSecrets verifies that two encapsulations
// to the same public key produce different shared secrets (randomised KEM).
func TestEncapsulationsProduceDifferentSecrets(t *testing.T) {
	pub, _, _ := mlkem.GenerateKey(mlkem.Level3)

	_, ss1, _ := mlkem.Encapsulate(pub, mlkem.Level3)
	_, ss2, _ := mlkem.Encapsulate(pub, mlkem.Level3)

	if bytes.Equal(ss1, ss2) {
		t.Error("two encapsulations produced identical shared secrets")
	}
}

// TestDecapsulateWrongKey verifies implicit rejection: decapsulating with the
// wrong private key returns a pseudorandom value, not the original secret.
// ML-KEM uses implicit rejection — no error is returned, just a different value.
func TestDecapsulateWrongKey(t *testing.T) {
	pub, _, _ := mlkem.GenerateKey(mlkem.Level3)
	_, wrongPriv, _ := mlkem.GenerateKey(mlkem.Level3)

	ct, senderSS, _ := mlkem.Encapsulate(pub, mlkem.Level3)

	// Decapsulate with wrong key — implicit rejection returns pseudorandom value.
	wrongSS, err := mlkem.Decapsulate(wrongPriv, ct, mlkem.Level3)
	if err != nil {
		// ML-KEM implicit rejection: no error expected.
		t.Logf("Decapsulate with wrong key returned error (may be acceptable): %v", err)
		return
	}

	if bytes.Equal(senderSS, wrongSS) {
		t.Fatal("wrong private key produced the correct shared secret — critical failure")
	}
}

func TestDecapsulateCorruptedCiphertext(t *testing.T) {
	pub, priv, _ := mlkem.GenerateKey(mlkem.Level3)
	ct, senderSS, _ := mlkem.Encapsulate(pub, mlkem.Level3)

	corrupted := make(mlkem.Ciphertext, len(ct))
	copy(corrupted, ct)
	corrupted[len(corrupted)/2] ^= 0xFF

	wrongSS, err := mlkem.Decapsulate(priv, corrupted, mlkem.Level3)
	if err != nil {
		// Structural error on corrupted input is acceptable.
		return
	}
	// Implicit rejection: returned value must differ from original secret.
	if bytes.Equal(senderSS, wrongSS) {
		t.Fatal("corrupted ciphertext produced the correct shared secret — critical failure")
	}
}

func TestEmptyInputsRejected(t *testing.T) {
	pub, priv, _ := mlkem.GenerateKey(mlkem.Level3)
	ct, _, _ := mlkem.Encapsulate(pub, mlkem.Level3)

	if _, _, err := mlkem.Encapsulate(nil, mlkem.Level3); err == nil {
		t.Error("Encapsulate with nil pubkey should error")
	}
	if _, err := mlkem.Decapsulate(nil, ct, mlkem.Level3); err == nil {
		t.Error("Decapsulate with nil privkey should error")
	}
	if _, err := mlkem.Decapsulate(priv, nil, mlkem.Level3); err == nil {
		t.Error("Decapsulate with nil ciphertext should error")
	}
}

func TestOutputSizes(t *testing.T) {
	for _, tc := range testLevels {
		t.Run(tc.name, func(t *testing.T) {
			pub, priv, _ := mlkem.GenerateKey(tc.level)

			expectedPub, _ := mlkem.PublicKeySize(tc.level)
			if len(pub) != expectedPub {
				t.Errorf("public key: got %d bytes, want %d", len(pub), expectedPub)
			}

			ct, ss, _ := mlkem.Encapsulate(pub, tc.level)
			expectedCT, _ := mlkem.CiphertextSize(tc.level)
			if len(ct) != expectedCT {
				t.Errorf("ciphertext: got %d bytes, want %d", len(ct), expectedCT)
			}

			expectedSS, _ := mlkem.SharedSecretSize(tc.level)
			if len(ss) != expectedSS {
				t.Errorf("shared secret: got %d bytes, want %d", len(ss), expectedSS)
			}
			_ = priv
		})
	}
}

func BenchmarkGenerateKey_Level3(b *testing.B) {
	for b.Loop() {
		if _, _, err := mlkem.GenerateKey(mlkem.Level3); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEncapsulate_Level3(b *testing.B) {
	pub, _, _ := mlkem.GenerateKey(mlkem.Level3)
	b.ResetTimer()
	for b.Loop() {
		if _, _, err := mlkem.Encapsulate(pub, mlkem.Level3); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDecapsulate_Level3(b *testing.B) {
	pub, priv, _ := mlkem.GenerateKey(mlkem.Level3)
	ct, _, _ := mlkem.Encapsulate(pub, mlkem.Level3)
	b.ResetTimer()
	for b.Loop() {
		if _, err := mlkem.Decapsulate(priv, ct, mlkem.Level3); err != nil {
			b.Fatal(err)
		}
	}
}
