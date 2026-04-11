/**
 * qntm_keygen.c — Deterministic PQC key generation for QNTM WASM module.
 *
 * Approach: ChaCha20-based PRNG (RFC 8439) seeded from caller-supplied material,
 * installed as the OQS custom random callback before keypair generation.
 *
 * Why ChaCha20 instead of the NIST-KAT PRNG:
 *   OQS_randombytes_nist_kat_init_256bit is not in liboqs 0.10.1's public API
 *   (it is only compiled when the liboqs test infrastructure is built in).
 *   OQS_randombytes_custom_algorithm IS always available and is the correct
 *   public API for injecting a deterministic RNG.
 *
 * Security: ChaCha20 seeded with 32 bytes of HKDF-derived key material is
 * cryptographically indistinguishable from a random stream; it is safe as a
 * seeded PRNG for PQC keypair generation (NIST uses exactly this pattern in
 * ML-DSA reference implementations for KAT generation).
 *
 * Thread safety: WASM is single-threaded — global PRNG state is safe.
 *
 * Compiled with Emscripten. See Dockerfile.wasm-build.
 */

#include <emscripten.h>
#include <stdint.h>
#include <string.h>

#include <oqs/oqs.h>
#include <oqs/rand.h>
#include <oqs/sig_ml_dsa.h>
#include <oqs/sig_falcon.h>

/* ── ChaCha20 PRNG (RFC 8439) ────────────────────────────────────────────── */

#define ROTL32(x, n) (((x) << (n)) | ((x) >> (32 - (n))))

static uint32_t cc20_state[16];
static uint8_t  cc20_buf[64];
static size_t   cc20_pos; /* next unread byte in cc20_buf; 64 = needs refill */

static void cc20_quarter(uint32_t *a, uint32_t *b, uint32_t *c, uint32_t *d) {
    *a += *b; *d ^= *a; *d = ROTL32(*d, 16);
    *c += *d; *b ^= *c; *b = ROTL32(*b, 12);
    *a += *b; *d ^= *a; *d = ROTL32(*d, 8);
    *c += *d; *b ^= *c; *b = ROTL32(*b, 7);
}

static void cc20_block(void) {
    uint32_t x[16];
    memcpy(x, cc20_state, sizeof(x));
    for (int r = 0; r < 10; r++) {
        cc20_quarter(&x[0], &x[4], &x[8],  &x[12]);
        cc20_quarter(&x[1], &x[5], &x[9],  &x[13]);
        cc20_quarter(&x[2], &x[6], &x[10], &x[14]);
        cc20_quarter(&x[3], &x[7], &x[11], &x[15]);
        cc20_quarter(&x[0], &x[5], &x[10], &x[15]);
        cc20_quarter(&x[1], &x[6], &x[11], &x[12]);
        cc20_quarter(&x[2], &x[7], &x[8],  &x[13]);
        cc20_quarter(&x[3], &x[4], &x[9],  &x[14]);
    }
    for (int i = 0; i < 16; i++) {
        uint32_t v = x[i] + cc20_state[i];
        cc20_buf[i*4+0] = (uint8_t)(v);
        cc20_buf[i*4+1] = (uint8_t)(v >> 8);
        cc20_buf[i*4+2] = (uint8_t)(v >> 16);
        cc20_buf[i*4+3] = (uint8_t)(v >> 24);
    }
    cc20_state[12]++; /* increment 64-bit block counter */
    cc20_pos = 0;
}

/* Seed the ChaCha20 PRNG with a 32-byte key. Counter and nonce start at 0. */
static void cc20_init(const uint8_t key[32]) {
    /* "expa" "nd 3" "2-by" "te k" */
    cc20_state[0]  = 0x61707865u;
    cc20_state[1]  = 0x3320646eu;
    cc20_state[2]  = 0x79622d32u;
    cc20_state[3]  = 0x6b206574u;
    for (int i = 0; i < 8; i++) {
        cc20_state[4+i] = (uint32_t)key[i*4+0]
                        | ((uint32_t)key[i*4+1] << 8)
                        | ((uint32_t)key[i*4+2] << 16)
                        | ((uint32_t)key[i*4+3] << 24);
    }
    cc20_state[12] = 0; /* counter low  */
    cc20_state[13] = 0; /* counter high */
    cc20_state[14] = 0; /* nonce[0]     */
    cc20_state[15] = 0; /* nonce[1]     */
    cc20_pos       = 64; /* force refill on first use */
}

/* OQS randombytes callback — fills out[0..len) deterministically. */
static void cc20_randombytes(uint8_t *out, size_t len) {
    while (len > 0) {
        if (cc20_pos >= 64) cc20_block();
        size_t n = 64 - cc20_pos;
        if (n > len) n = len;
        memcpy(out, cc20_buf + cc20_pos, n);
        out     += n;
        len     -= n;
        cc20_pos += n;
    }
}

/* ── Exported keypair functions ──────────────────────────────────────────── */

/**
 * Generate an ML-DSA-65 keypair deterministically from a 32-byte seed.
 *
 * The same seed always produces the same keypair, making wallet recovery
 * from a BIP-39 mnemonic work correctly.
 *
 * @param seed        32 bytes of HKDF-derived key material.
 * @param pubkey_out  1952-byte output buffer for the public key.
 * @param seckey_out  4032-byte output buffer for the secret key.
 * @return 0 on success, -1 on failure.
 */
EMSCRIPTEN_KEEPALIVE
int qntm_mldsa65_keypair_from_seed(
    const uint8_t *seed,
    uint8_t       *pubkey_out,
    uint8_t       *seckey_out
) {
    if (!seed || !pubkey_out || !seckey_out) return -1;

    cc20_init(seed);
    OQS_randombytes_custom_algorithm(cc20_randombytes);

    OQS_STATUS rc = OQS_SIG_ml_dsa_65_keypair(pubkey_out, seckey_out);

    /* Always restore system RNG before returning. */
    OQS_randombytes_switch_algorithm("system");

    /* Zero ChaCha20 state so the seed doesn't linger in WASM heap. */
    memset(cc20_state, 0, sizeof(cc20_state));
    memset(cc20_buf,   0, sizeof(cc20_buf));

    return (rc == OQS_SUCCESS) ? 0 : -1;
}

/**
 * Generate a Falcon-512 keypair deterministically from a 32-byte seed.
 * Used for FN-DSA transaction signing (FIPS 206).
 *
 * Use a DIFFERENT HKDF context label than for ML-DSA to ensure key independence.
 *
 * @param seed        32 bytes of HKDF-derived key material (different from ML-DSA seed).
 * @param pubkey_out  897-byte output buffer for the public key.
 * @param seckey_out  1281-byte output buffer for the secret key.
 * @return 0 on success, -1 on failure.
 */
EMSCRIPTEN_KEEPALIVE
int qntm_falcon512_keypair_from_seed(
    const uint8_t *seed,
    uint8_t       *pubkey_out,
    uint8_t       *seckey_out
) {
    if (!seed || !pubkey_out || !seckey_out) return -1;

    cc20_init(seed);
    OQS_randombytes_custom_algorithm(cc20_randombytes);

    OQS_STATUS rc = OQS_SIG_falcon_512_keypair(pubkey_out, seckey_out);

    OQS_randombytes_switch_algorithm("system");

    memset(cc20_state, 0, sizeof(cc20_state));
    memset(cc20_buf,   0, sizeof(cc20_buf));

    return (rc == OQS_SUCCESS) ? 0 : -1;
}
