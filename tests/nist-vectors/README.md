# NIST KAT Test Vectors

Known Answer Test (KAT) files for FIPS 203, 204, 205, 206 compliance validation.

KAT files are not committed to this repository due to size (5–50 MB each).
Download them and place in the subdirectories below before running KAT tests.
Standard `go test ./...` skips KAT tests gracefully when files are absent.

## Directory layout

```
testdata/kat/
  mldsa/
    ml-dsa-44.rsp
    ml-dsa-65.rsp
    ml-dsa-87.rsp
  fndsa/
    falcon-512.rsp
    falcon-1024.rsp
  mlkem/
    ml-kem-512.rsp
    ml-kem-768.rsp
    ml-kem-1024.rsp
  slhdsa/
    sphincs-sha2-128s.rsp
    sphincs-sha2-256s.rsp
```

## Sources

Official NIST KAT files from the Cryptographic Algorithm Validation Program (CAVP):

| Algorithm | FIPS | Source |
|---|---|---|
| ML-DSA | FIPS 204 | https://csrc.nist.gov/projects/cryptographic-algorithm-validation-program/digital-signatures#dilithium |
| FN-DSA (Falcon) | FIPS 206 | https://csrc.nist.gov/projects/cryptographic-algorithm-validation-program/digital-signatures#falcon |
| ML-KEM | FIPS 203 | https://csrc.nist.gov/projects/cryptographic-algorithm-validation-program/key-establishment#kyber |
| SLH-DSA | FIPS 205 | https://csrc.nist.gov/projects/cryptographic-algorithm-validation-program/digital-signatures#sphincs |

The liboqs project also publishes compatible KAT files used in its own test suite:
https://github.com/open-quantum-safe/liboqs/tree/main/tests

## Running KAT validation

```bash
# Place .rsp files in the directories above, then:
cd crypto
go test ./... -run TestNISTKAT -v
```

## CI

KAT validation runs in CI when `.rsp` files are present. The standard CI job
(`go test ./...`) skips them gracefully when files are absent, so CI always
passes without manual setup. To run full KAT validation locally, download the
files above and run the test suite.
