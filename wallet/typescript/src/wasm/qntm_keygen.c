/**
 * qntm_keygen.c — Deterministic PQC key generation for QNTM WASM module.
 *
 * Exports two functions for deterministic keypair generation:
 *   - qntm_mldsa65_keypair_from_seed  (ML-DSA-65 / Dilithium3, FIPS 204)
 *   - qntm_falcon512_keypair_from_seed (Falcon-512 / FN-DSA, FIPS 206)
 *
 * Both functions:
 *   1. Seed the NIST-KAT AES-256-CTR-DRBG with the caller-supplied 32-byte seed
 *   2. Generate the keypair under that deterministic RNG
 *   3. Restore the system RNG (OpenSSL DRBG via WASM entropy)
 *
 * Thread safety: WASM is single-threaded — no mutex required.
 *
 * Compiled with Emscripten. See Dockerfile.wasm-build.
 *
 * References:
 *   FIPS 204: https://doi.org/10.6028/NIST.FIPS.204
 *   FIPS 206: https://doi.org/10.6028/NIST.FIPS.206
 */

#include <emscripten.h>
#include <stdint.h>
#include <string.h>
#include <oqs/oqs.h>
#include <oqs/rand.h>

/* Key sizes — must match TypeScript constants in keygen.ts */
#define MLDSA65_PUBLIC_KEY_BYTES  1952
#define MLDSA65_SECRET_KEY_BYTES  4032
#define FALCON512_PUBLIC_KEY_BYTES  897
#define FALCON512_SECRET_KEY_BYTES 1281

/**
 * Generate an ML-DSA-65 keypair deterministically from a 32-byte seed.
 *
 * @param seed        Pointer to exactly 32 bytes of seed material.
 *                    Caller must derive this from a strong source (e.g. HKDF
 *                    output from a BIP-39 mnemonic). Never use a weak seed.
 * @param pubkey_out  Output buffer: MLDSA65_PUBLIC_KEY_BYTES (1952) bytes.
 * @param seckey_out  Output buffer: MLDSA65_SECRET_KEY_BYTES (4032) bytes.
 * @return 0 on success, -1 on failure.
 */
EMSCRIPTEN_KEEPALIVE
int qntm_mldsa65_keypair_from_seed(
    const uint8_t *seed,
    uint8_t       *pubkey_out,
    uint8_t       *seckey_out
) {
    if (!seed || !pubkey_out || !seckey_out) return -1;

    /* Seed the NIST-KAT AES-256-CTR-DRBG with caller material. */
    OQS_randombytes_nist_kat_init_256bit(seed, NULL, 256);
    if (OQS_randombytes_switch_algorithm("NIST-KAT") != OQS_SUCCESS) return -1;

    OQS_SIG *sig = OQS_SIG_new(OQS_SIG_alg_ml_dsa_65);
    if (!sig) {
        OQS_randombytes_switch_algorithm("system");
        return -1;
    }

    OQS_STATUS rc = OQS_SIG_keypair(sig, pubkey_out, seckey_out);
    OQS_SIG_free(sig);

    /* Always restore system RNG before returning. */
    OQS_randombytes_switch_algorithm("system");

    return (rc == OQS_SUCCESS) ? 0 : -1;
}

/**
 * Generate a Falcon-512 keypair deterministically from a 32-byte seed.
 * Used for FN-DSA transaction signing (FIPS 206).
 *
 * Derive a different seed from the wallet mnemonic than used for ML-DSA
 * (e.g. use a different HKDF context label) to ensure key independence.
 *
 * @param seed        Pointer to exactly 32 bytes of seed material.
 * @param pubkey_out  Output buffer: FALCON512_PUBLIC_KEY_BYTES (897) bytes.
 * @param seckey_out  Output buffer: FALCON512_SECRET_KEY_BYTES (1281) bytes.
 * @return 0 on success, -1 on failure.
 */
EMSCRIPTEN_KEEPALIVE
int qntm_falcon512_keypair_from_seed(
    const uint8_t *seed,
    uint8_t       *pubkey_out,
    uint8_t       *seckey_out
) {
    if (!seed || !pubkey_out || !seckey_out) return -1;

    OQS_randombytes_nist_kat_init_256bit(seed, NULL, 256);
    if (OQS_randombytes_switch_algorithm("NIST-KAT") != OQS_SUCCESS) return -1;

    OQS_SIG *sig = OQS_SIG_new(OQS_SIG_alg_falcon_512);
    if (!sig) {
        OQS_randombytes_switch_algorithm("system");
        return -1;
    }

    OQS_STATUS rc = OQS_SIG_keypair(sig, pubkey_out, seckey_out);
    OQS_SIG_free(sig);

    OQS_randombytes_switch_algorithm("system");

    return (rc == OQS_SUCCESS) ? 0 : -1;
}
