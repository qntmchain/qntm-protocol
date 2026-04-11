# crypto — QNTM PQC Library Wrappers

Go wrappers for NIST-final post-quantum cryptographic algorithms, built on
[liboqs](https://github.com/open-quantum-safe/liboqs) via
[liboqs-go](https://github.com/open-quantum-safe/liboqs-go).

All implementations are **NIST-final only** (FIPS 203/204/205/206).
No pre-standard algorithms. No exceptions.

---

## Algorithm Selection

| Algorithm | FIPS | Former Name | QNTM Use | Package |
|-----------|------|-------------|----------|---------|
| ML-DSA-65 | 204  | Dilithium3  | Validator signing | `mldsa` |
| FN-DSA-512 | 206 | Falcon-512  | Transaction signing | `fndsa` |
| ML-KEM-768 | 203 | Kyber768    | P2P TLS key exchange | `mlkem` |
| SLH-DSA-SHA2-256s | 205 | SPHINCS+ | Archival signing | `slhdsa` |

### Why these algorithms?

**ML-DSA** (validator keys): Lattice-based, deterministic signing, compact signatures.
NIST Category 3 (~128-bit quantum security). The standard for high-throughput signing
where determinism matters (validator equivocation detection requires it).

**FN-DSA** (transaction signing): Falcon uses NTRU lattices, producing the smallest
signatures of all NIST signature finalists (~666 bytes vs ~2420 bytes for ML-DSA-65).
Block space efficiency is critical at scale. Randomised signing is acceptable for
transactions (unlike validators).

**ML-KEM** (key exchange): The only NIST KEM finalist. Replaces ECDH in P2P TLS.
Well-studied, conservative design, fast encap/decap.

**SLH-DSA** (archival): Hash-based, not lattice-based. Provides a cryptographic
diversity hedge — if lattice assumptions are ever broken, SLH-DSA remains secure.
Used for protocol governance records, not the hot path (signing is ~100x slower).

---

## Build Requirements

This package uses CGO to call liboqs (a C library).

### Linux (CI and production)
```bash
sudo apt-get install -y liboqs-dev
go test -race ./...
```

### macOS
```bash
brew install liboqs
go test -race ./...
```

### Windows
Build liboqs from source:
```powershell
git clone https://github.com/open-quantum-safe/liboqs
cd liboqs && mkdir build && cd build
cmake .. -DCMAKE_INSTALL_PREFIX=C:/liboqs
cmake --build . --config Release
cmake --install .
# Then set:
$env:CGO_CFLAGS="-IC:/liboqs/include"
$env:CGO_LDFLAGS="-LC:/liboqs/lib -loqs"
go test -race ./...
```

---

## Usage

### ML-DSA (validator signing)

```go
import "github.com/qntmchain/qntm-protocol/crypto/mldsa"

// Key generation
pub, priv, err := mldsa.GenerateKey(mldsa.Level3) // ML-DSA-65

// Sign
sig, err := mldsa.Sign(priv, message, mldsa.Level3)

// Verify
valid, err := mldsa.Verify(pub, message, sig, mldsa.Level3)
```

### FN-DSA (transaction signing)

```go
import "github.com/qntmchain/qntm-protocol/crypto/fndsa"

pub, priv, err := fndsa.GenerateKey(fndsa.Level1) // Falcon-512
sig, err := fndsa.Sign(priv, txBytes, fndsa.Level1)
valid, err := fndsa.Verify(pub, txBytes, sig, fndsa.Level1)
```

### ML-KEM (P2P key exchange)

```go
import "github.com/qntmchain/qntm-protocol/crypto/mlkem"

// Recipient generates keypair
pub, priv, err := mlkem.GenerateKey(mlkem.Level3) // ML-KEM-768

// Sender encapsulates
ciphertext, sharedSecret, err := mlkem.Encapsulate(pub, mlkem.Level3)

// Recipient decapsulates
sharedSecret, err := mlkem.Decapsulate(priv, ciphertext, mlkem.Level3)
// → derive session key: hkdf.New(sha3.New256, sharedSecret, salt, info)
```

### SLH-DSA (archival signing)

```go
import "github.com/qntmchain/qntm-protocol/crypto/slhdsa"

pub, priv, err := slhdsa.GenerateKey(slhdsa.SHA2256s)
sig, err := slhdsa.Sign(priv, document, slhdsa.SHA2256s)   // slow — ~seconds
valid, err := slhdsa.Verify(pub, document, sig, slhdsa.SHA2256s)
```

---

## Security Properties

### Timing side-channels
All signature verification results are compared with `crypto/subtle.ConstantTimeCompare`.
No branching on key material outside of the liboqs library itself.
liboqs implements constant-time arithmetic for all supported algorithms.

### Key lifecycle
- Private keys are zeroed by `signer.Clean()` / `kem.Clean()` (deferred in all callers)
- Keys are copied out of liboqs buffers before `Clean()` is called
- Never log, persist in plaintext, or transmit private key material

### Algorithm agility
Each algorithm is in its own package with a `Level` / `Variant` type enum.
Adding a new parameter set requires only adding a case to `algName()` — no API change.

---

## Testing

```bash
# Functional tests (no KAT files required)
go test -race ./...

# With NIST KAT validation (requires KAT files — see testdata/kat/README.md)
go test -race -run TestNISTKAT ./...

# Benchmarks
go test -bench=. -benchmem ./...
```

---

## References

- [FIPS 203 — ML-KEM](https://doi.org/10.6028/NIST.FIPS.203)
- [FIPS 204 — ML-DSA](https://doi.org/10.6028/NIST.FIPS.204)
- [FIPS 205 — SLH-DSA](https://doi.org/10.6028/NIST.FIPS.205)
- [FIPS 206 — FN-DSA](https://doi.org/10.6028/NIST.FIPS.206)
- [liboqs](https://github.com/open-quantum-safe/liboqs)
- [liboqs-go](https://github.com/open-quantum-safe/liboqs-go)
