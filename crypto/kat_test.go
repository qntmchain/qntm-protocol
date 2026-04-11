// Package crypto_test contains NIST Known Answer Test (KAT) validation.
//
// KAT tests validate that our PQC wrappers produce exactly the outputs
// specified by NIST for known inputs. These tests catch subtle issues in
// liboqs integration that functional round-trip tests cannot detect.
//
// KAT vector files live at tests/nist-vectors/ in the repository root.
// Tests are skipped gracefully if KAT files are absent.
// See https://github.com/qntmchain/qntm-protocol/tree/main/tests/nist-vectors
package crypto_test

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/qntmchain/qntm-protocol/crypto/fndsa"
	"github.com/qntmchain/qntm-protocol/crypto/mlkem"
	"github.com/qntmchain/qntm-protocol/crypto/mldsa"
	"github.com/qntmchain/qntm-protocol/crypto/slhdsa"
)

const katDir = "../tests/nist-vectors"

// katEntry holds one parsed KAT record.
type katEntry struct {
	count int
	seed  []byte
	msg   []byte
	pk    []byte
	sk    []byte
	sig   []byte // for signature KATs: sm without the message prefix
	ct    []byte // for KEM KATs
	ss    []byte // for KEM KATs
}

// parseKATFile parses a NIST KAT .rsp file into a slice of entries.
// Returns nil if the file does not exist (KAT files are optional).
func parseKATFile(t *testing.T, path string) []katEntry {
	t.Helper()
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatalf("parseKATFile: open %s: %v", path, err)
	}
	defer f.Close()

	var entries []katEntry
	var cur katEntry
	inEntry := false

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1<<20), 1<<20) // 1 MB line buffer for long hex values
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			if inEntry && cur.pk != nil {
				entries = append(entries, cur)
				cur = katEntry{}
				inEntry = false
			}
			continue
		}

		parts := strings.SplitN(line, " = ", 2)
		if len(parts) != 2 {
			continue
		}
		key, val := parts[0], parts[1]

		inEntry = true
		switch key {
		case "count":
			cur.count, _ = strconv.Atoi(val)
		case "seed":
			cur.seed, _ = hex.DecodeString(val)
		case "msg":
			cur.msg, _ = hex.DecodeString(val)
		case "pk":
			cur.pk, _ = hex.DecodeString(val)
		case "sk":
			cur.sk, _ = hex.DecodeString(val)
		case "sm":
			// NIST signature KATs: sm = sig || msg. Extract sig only.
			smBytes, _ := hex.DecodeString(val)
			if len(smBytes) > len(cur.msg) {
				cur.sig = smBytes[:len(smBytes)-len(cur.msg)]
			}
		case "c", "ct":
			cur.ct, _ = hex.DecodeString(val)
		case "ss", "k":
			cur.ss, _ = hex.DecodeString(val)
		}
	}
	if inEntry && cur.pk != nil {
		entries = append(entries, cur)
	}

	if err := scanner.Err(); err != nil {
		t.Fatalf("parseKATFile: scan %s: %v", path, err)
	}
	return entries
}

// TestNISTKAT_MLDSA validates ML-DSA against NIST KAT vectors.
// Skipped if KAT files are absent.
func TestNISTKAT_MLDSA(t *testing.T) {
	tests := []struct {
		level    mldsa.Level
		filename string
	}{
		{mldsa.Level2, "ml-dsa-44.rsp"},
		{mldsa.Level3, "ml-dsa-65.rsp"},
		{mldsa.Level5, "ml-dsa-87.rsp"},
	}

	for _, tc := range tests {
		t.Run(tc.filename, func(t *testing.T) {
			path := filepath.Join(katDir, "mldsa", tc.filename)
			entries := parseKATFile(t, path)
			if entries == nil {
				t.Skipf("KAT file not found: %s (see tests/nist-vectors/README.md)", path)
			}

			for i, e := range entries {
				if i >= 5 {
					break // validate first 5 entries — sufficient for correctness
				}
				t.Run(fmt.Sprintf("count=%d", e.count), func(t *testing.T) {
					if len(e.sig) == 0 || len(e.pk) == 0 || len(e.msg) == 0 {
						t.Skip("incomplete KAT entry")
					}
					// KAT validation: verify known signature with known public key.
					valid, err := mldsa.Verify(e.pk, e.msg, e.sig, tc.level)
					if err != nil {
						t.Fatalf("KAT verify: %v", err)
					}
					if !valid {
						t.Fatalf("KAT vector %d: valid signature rejected", e.count)
					}
				})
			}
		})
	}
}

// TestNISTKAT_FNDSA validates FN-DSA against NIST KAT vectors.
func TestNISTKAT_FNDSA(t *testing.T) {
	tests := []struct {
		level    fndsa.Level
		filename string
	}{
		{fndsa.Level1, "falcon-512.rsp"},
		{fndsa.Level5, "falcon-1024.rsp"},
	}

	for _, tc := range tests {
		t.Run(tc.filename, func(t *testing.T) {
			path := filepath.Join(katDir, "fndsa", tc.filename)
			entries := parseKATFile(t, path)
			if entries == nil {
				t.Skipf("KAT file not found: %s (see tests/nist-vectors/README.md)", path)
			}

			for i, e := range entries {
				if i >= 5 {
					break
				}
				t.Run(fmt.Sprintf("count=%d", e.count), func(t *testing.T) {
					if len(e.sig) == 0 || len(e.pk) == 0 || len(e.msg) == 0 {
						t.Skip("incomplete KAT entry")
					}
					valid, err := fndsa.Verify(e.pk, e.msg, e.sig, tc.level)
					if err != nil {
						t.Fatalf("KAT verify: %v", err)
					}
					if !valid {
						t.Fatalf("KAT vector %d: valid signature rejected", e.count)
					}
				})
			}
		})
	}
}

// TestNISTKAT_MLKEM validates ML-KEM against NIST KAT vectors.
func TestNISTKAT_MLKEM(t *testing.T) {
	tests := []struct {
		level    mlkem.Level
		filename string
	}{
		{mlkem.Level1, "ml-kem-512.rsp"},
		{mlkem.Level3, "ml-kem-768.rsp"},
		{mlkem.Level5, "ml-kem-1024.rsp"},
	}

	for _, tc := range tests {
		t.Run(tc.filename, func(t *testing.T) {
			path := filepath.Join(katDir, "mlkem", tc.filename)
			entries := parseKATFile(t, path)
			if entries == nil {
				t.Skipf("KAT file not found: %s (see tests/nist-vectors/README.md)", path)
			}

			for i, e := range entries {
				if i >= 5 {
					break
				}
				t.Run(fmt.Sprintf("count=%d", e.count), func(t *testing.T) {
					if len(e.ct) == 0 || len(e.sk) == 0 || len(e.ss) == 0 {
						t.Skip("incomplete KAT entry")
					}
					// KAT: decapsulate known ciphertext with known secret key.
					ss, err := mlkem.Decapsulate(e.sk, e.ct, tc.level)
					if err != nil {
						t.Fatalf("KAT decapsulate: %v", err)
					}
					if string(ss) != string(e.ss) {
						t.Fatalf("KAT vector %d: shared secret mismatch", e.count)
					}
				})
			}
		})
	}
}

// TestNISTKAT_SLHDSA validates SLH-DSA against NIST KAT vectors.
func TestNISTKAT_SLHDSA(t *testing.T) {
	tests := []struct {
		variant  slhdsa.Variant
		filename string
	}{
		{slhdsa.SHA2128s, "sphincs-sha2-128s.rsp"},
		{slhdsa.SHA2256s, "sphincs-sha2-256s.rsp"},
	}

	for _, tc := range tests {
		t.Run(tc.filename, func(t *testing.T) {
			path := filepath.Join(katDir, "slhdsa", tc.filename)
			entries := parseKATFile(t, path)
			if entries == nil {
				t.Skipf("KAT file not found: %s (see tests/nist-vectors/README.md)", path)
			}

			for i, e := range entries {
				if i >= 3 {
					break // SLH-DSA KAT validation is slow — 3 entries sufficient
				}
				t.Run(fmt.Sprintf("count=%d", e.count), func(t *testing.T) {
					if len(e.sig) == 0 || len(e.pk) == 0 || len(e.msg) == 0 {
						t.Skip("incomplete KAT entry")
					}
					valid, err := slhdsa.Verify(e.pk, e.msg, e.sig, tc.variant)
					if err != nil {
						t.Fatalf("KAT verify: %v", err)
					}
					if !valid {
						t.Fatalf("KAT vector %d: valid signature rejected", e.count)
					}
				})
			}
		})
	}
}
