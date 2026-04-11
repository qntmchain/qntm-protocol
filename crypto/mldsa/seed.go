// seed.go — deterministic ML-DSA key generation from a caller-supplied seed.
//
// This file uses CGO to call the liboqs NIST-KAT deterministic PRNG directly.
// The NIST-KAT PRNG (AES-256-CTR-DRBG) is seeded with caller-supplied material,
// making the subsequent GenerateKeypair call fully deterministic.
//
// Security properties:
//   - The global liboqs RNG state is protected by rngKeygenMu. Any concurrent
//     call to GenerateKeyFromSeed or GenerateKey blocks until the mutex is free.
//     GenerateKey (random) does NOT hold the mutex — only the deterministic path
//     needs it since it changes and restores global state.
//   - After key generation the RNG is immediately switched back to "system".
//     A deferred restore ensures this even on panic.
//   - The seed must be at least SeedSize (32) bytes. Callers should pass
//     HKDF output derived from a BIP-39 mnemonic.
//
// CGO requirement: same as mldsa.go — liboqs must be installed.

package mldsa

// #cgo CFLAGS: -I/usr/local/include
// #cgo LDFLAGS: -loqs
// #include <oqs/rand.h>
// #include <string.h>
import "C"
import (
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"github.com/open-quantum-safe/liboqs-go/oqs"
)

const (
	// SeedSize is the number of seed bytes required by GenerateKeyFromSeed.
	// Matches the NIST-KAT AES-256-CTR-DRBG entropy input length (256 bits).
	SeedSize = 32
)

// rngKeygenMu serialises all calls that mutate the global liboqs RNG state.
// This covers GenerateKeyFromSeed only; GenerateKey uses the system PRNG and
// does not need this mutex.
var rngKeygenMu sync.Mutex

// GenerateKeyFromSeed generates an ML-DSA keypair deterministically from seed.
//
// The same seed always produces the same keypair for a given level. This is
// the correct path for wallet key recovery from a BIP-39 mnemonic: derive 32
// bytes of key material via HKDF and pass them here.
//
// seed must be at least SeedSize (32) bytes. Only the first 32 bytes are used.
func GenerateKeyFromSeed(seed []byte, level Level) (PublicKey, PrivateKey, error) {
	if len(seed) < SeedSize {
		return nil, nil, fmt.Errorf("mldsa: seed must be at least %d bytes, got %d", SeedSize, len(seed))
	}
	algName, err := level.algName()
	if err != nil {
		return nil, nil, err
	}

	rngKeygenMu.Lock()
	defer rngKeygenMu.Unlock()

	// Seed the NIST-KAT AES-256-CTR-DRBG with the caller-supplied material.
	seedPtr := (*C.uint8_t)(unsafe.Pointer(&seed[0]))
	C.OQS_randombytes_nist_kat_init_256bit(seedPtr, nil, 256)

	// Switch to the deterministic PRNG.
	katAlg := C.CString("NIST-KAT")
	defer C.free(unsafe.Pointer(katAlg))
	if rc := C.OQS_randombytes_switch_algorithm(katAlg); rc != 0 {
		// Restore system RNG — belt and suspenders, should not happen.
		sysAlg := C.CString("system")
		C.OQS_randombytes_switch_algorithm(sysAlg)
		C.free(unsafe.Pointer(sysAlg))
		return nil, nil, errors.New("mldsa: failed to switch to NIST-KAT PRNG")
	}

	// Ensure we restore the system PRNG even if GenerateKeypair panics.
	defer func() {
		sysAlg := C.CString("system")
		C.OQS_randombytes_switch_algorithm(sysAlg)
		C.free(unsafe.Pointer(sysAlg))
	}()

	// Generate the keypair — deterministic under the seeded NIST-KAT PRNG.
	signer := oqs.Signature{}
	if err := signer.Init(algName, nil); err != nil {
		return nil, nil, fmt.Errorf("mldsa: init failed: %w", err)
	}
	defer signer.Clean()

	pubKey, err := signer.GenerateKeypair()
	if err != nil {
		return nil, nil, fmt.Errorf("mldsa: deterministic key generation failed: %w", err)
	}
	privKey := signer.ExportSecretKey()
	if len(privKey) == 0 {
		return nil, nil, errors.New("mldsa: exported secret key is empty")
	}

	pub := make(PublicKey, len(pubKey))
	copy(pub, pubKey)
	priv := make(PrivateKey, len(privKey))
	copy(priv, privKey)

	return pub, priv, nil
}
