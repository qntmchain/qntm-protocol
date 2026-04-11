/**
 * qntm_keygen.c — QNTM PQC WASM module: keygen, sign, verify.
 *
 * Exported functions:
 *   ML-DSA-65  (FIPS 204): qntm_mldsa65_keypair_from_seed, qntm_mldsa65_sign, qntm_mldsa65_verify
 *   Falcon-512 (FIPS 206): qntm_falcon512_keypair_from_seed, qntm_falcon512_sign, qntm_falcon512_verify
 *
 * Deterministic keygen: ChaCha20 PRNG (RFC 8439) seeded from caller material,
 * installed as the OQS custom RNG callback before keypair generation.
 * WASM is single-threaded — no mutex required.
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
static size_t   cc20_pos;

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
    cc20_state[12]++;
    cc20_pos = 0;
}

static void cc20_init(const uint8_t key[32]) {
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
    cc20_state[12] = 0;
    cc20_state[13] = 0;
    cc20_state[14] = 0;
    cc20_state[15] = 0;
    cc20_pos       = 64;
}

static void cc20_randombytes(uint8_t *out, size_t len) {
    while (len > 0) {
        if (cc20_pos >= 64) cc20_block();
        size_t n = 64 - cc20_pos;
        if (n > len) n = len;
        memcpy(out, cc20_buf + cc20_pos, n);
        out += n; len -= n; cc20_pos += n;
    }
}

/* ── ML-DSA-65 (FIPS 204) ────────────────────────────────────────────────── */

EMSCRIPTEN_KEEPALIVE
int qntm_mldsa65_keypair_from_seed(
    const uint8_t *seed, uint8_t *pk_out, uint8_t *sk_out
) {
    if (!seed || !pk_out || !sk_out) return -1;
    cc20_init(seed);
    OQS_randombytes_custom_algorithm(cc20_randombytes);
    OQS_STATUS rc = OQS_SIG_ml_dsa_65_keypair(pk_out, sk_out);
    OQS_randombytes_switch_algorithm("system");
    memset(cc20_state, 0, sizeof(cc20_state));
    memset(cc20_buf,   0, sizeof(cc20_buf));
    return (rc == OQS_SUCCESS) ? 0 : -1;
}

/**
 * Sign with ML-DSA-65. sig_out must be >= 3309 bytes. sig_len receives actual length.
 */
EMSCRIPTEN_KEEPALIVE
int qntm_mldsa65_sign(
    const uint8_t *sk, const uint8_t *msg, size_t msg_len,
    uint8_t *sig_out, size_t *sig_len
) {
    if (!sk || !msg || !sig_out || !sig_len) return -1;
    return (OQS_SIG_ml_dsa_65_sign(sig_out, sig_len, msg, msg_len, sk) == OQS_SUCCESS) ? 0 : -1;
}

/** Verify ML-DSA-65 signature. Returns 1=valid, 0=invalid, -1=error. */
EMSCRIPTEN_KEEPALIVE
int qntm_mldsa65_verify(
    const uint8_t *pk, const uint8_t *msg, size_t msg_len,
    const uint8_t *sig, size_t sig_len
) {
    if (!pk || !msg || !sig) return -1;
    return (OQS_SIG_ml_dsa_65_verify(msg, msg_len, sig, sig_len, pk) == OQS_SUCCESS) ? 1 : 0;
}

/* ── Falcon-512 / FN-DSA (FIPS 206) ─────────────────────────────────────── */

EMSCRIPTEN_KEEPALIVE
int qntm_falcon512_keypair_from_seed(
    const uint8_t *seed, uint8_t *pk_out, uint8_t *sk_out
) {
    if (!seed || !pk_out || !sk_out) return -1;
    cc20_init(seed);
    OQS_randombytes_custom_algorithm(cc20_randombytes);
    OQS_STATUS rc = OQS_SIG_falcon_512_keypair(pk_out, sk_out);
    OQS_randombytes_switch_algorithm("system");
    memset(cc20_state, 0, sizeof(cc20_state));
    memset(cc20_buf,   0, sizeof(cc20_buf));
    return (rc == OQS_SUCCESS) ? 0 : -1;
}

/**
 * Sign with Falcon-512 (FN-DSA). sig_out must be >= 752 bytes. sig_len receives actual length.
 */
EMSCRIPTEN_KEEPALIVE
int qntm_falcon512_sign(
    const uint8_t *sk, const uint8_t *msg, size_t msg_len,
    uint8_t *sig_out, size_t *sig_len
) {
    if (!sk || !msg || !sig_out || !sig_len) return -1;
    return (OQS_SIG_falcon_512_sign(sig_out, sig_len, msg, msg_len, sk) == OQS_SUCCESS) ? 0 : -1;
}

/** Verify Falcon-512 signature. Returns 1=valid, 0=invalid, -1=error. */
EMSCRIPTEN_KEEPALIVE
int qntm_falcon512_verify(
    const uint8_t *pk, const uint8_t *msg, size_t msg_len,
    const uint8_t *sig, size_t sig_len
) {
    if (!pk || !msg || !sig) return -1;
    return (OQS_SIG_falcon_512_verify(msg, msg_len, sig, sig_len, pk) == OQS_SUCCESS) ? 1 : 0;
}
