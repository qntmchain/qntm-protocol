# NIST KAT Test Vectors

Known Answer Test (KAT) files for FIPS 203, 204, 205, 206 compliance validation.

## Source

Official KAT files from NIST Algorithm Validation Testing:
- FIPS 203 (ML-KEM): https://csrc.nist.gov/projects/cryptographic-algorithm-validation-program
- FIPS 204 (ML-DSA): https://csrc.nist.gov/projects/cryptographic-algorithm-validation-program
- FIPS 205 (SLH-DSA): https://csrc.nist.gov/projects/cryptographic-algorithm-validation-program
- FIPS 206 (FN-DSA): https://csrc.nist.gov/projects/cryptographic-algorithm-validation-program

## Format

Each `.rsp` file follows the NIST KAT response format:
```
# <algorithm name>

count = 0
seed = <hex>
mlen = <int>
msg = <hex>
pk = <hex>
sk = <hex>
smlen = <int>
sm = <hex>

count = 1
...
```

## Downloading

KAT files are large (5–50 MB each) and are not committed to this repository.
Download and place them here before running KAT validation tests:

```bash
# Example: download ML-DSA KAT files
# Replace with actual NIST ACVTS URLs when available
mkdir -p testdata/kat/mldsa testdata/kat/fndsa testdata/kat/mlkem testdata/kat/slhdsa

# Then run:
go test ./... -run TestNISTKAT -v
```

## CI

KAT validation runs in a separate CI job (see .github/workflows/ci.yml)
that downloads KAT files from a private artifact store before running tests.
Standard `go test ./...` skips KAT tests if files are absent (tests are
guarded with `testdata/kat/<alg>/*.rsp` existence checks).
