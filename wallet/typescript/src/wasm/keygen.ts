/**
 * QNTM WASM PQC wrapper — keygen, sign, verify for ML-DSA-65 and Falcon-512.
 *
 * Wraps the custom liboqs WASM module (qntm-keygen.js + qntm-keygen.wasm)
 * built by Dockerfile.wasm-build.
 *
 * All PQC operations (key generation, signing, verification) go through this
 * module — no external liboqs npm dependency required.
 *
 * Deterministic keygen: same seed → same keypair, always.
 * Signing/verification: standard OQS operations with supplied keys.
 *
 * WASM is single-threaded — no concurrency concerns.
 */

// @ts-ignore — generated JS module, no bundled types
import QNTMKeygen from './qntm-keygen.js';

/** Key and signature sizes — must match constants in qntm_keygen.c */
const MLDSA65_PK_BYTES    = 1952;
const MLDSA65_SK_BYTES    = 4032;
const MLDSA65_SIG_BYTES   = 3309;
const FALCON512_PK_BYTES  = 897;
const FALCON512_SK_BYTES  = 1281;
const FALCON512_SIG_BYTES = 752;

// size_t pointer size in WASM (32-bit)
const SIZE_T_BYTES = 4;

// Module singleton
// eslint-disable-next-line @typescript-eslint/no-explicit-any
let _module: any = null;

// eslint-disable-next-line @typescript-eslint/no-explicit-any
async function mod(): Promise<any> {
  if (!_module) _module = await QNTMKeygen();
  return _module;
}

export interface DeterministicKeypair {
  publicKey: Uint8Array;
  secretKey: Uint8Array;
}

// ── ML-DSA-65 (FIPS 204) ──────────────────────────────────────────────────

/** Generate an ML-DSA-65 keypair deterministically from a 32-byte seed. */
export async function mlDSA65KeypairFromSeed(seed32: Uint8Array): Promise<DeterministicKeypair> {
  if (seed32.length < 32) throw new Error(`seed must be ≥ 32 bytes, got ${seed32.length}`);
  const m = await mod();
  const sPtr = m._malloc(32), pkPtr = m._malloc(MLDSA65_PK_BYTES), skPtr = m._malloc(MLDSA65_SK_BYTES);
  try {
    m.HEAPU8.set(seed32.slice(0, 32), sPtr);
    const rc: number = m._qntm_mldsa65_keypair_from_seed(sPtr, pkPtr, skPtr);
    if (rc !== 0) throw new Error('WASM: ML-DSA-65 keygen failed');
    return {
      publicKey: m.HEAPU8.slice(pkPtr, pkPtr + MLDSA65_PK_BYTES),
      secretKey: m.HEAPU8.slice(skPtr, skPtr + MLDSA65_SK_BYTES),
    };
  } finally {
    m.HEAPU8.fill(0, skPtr, skPtr + MLDSA65_SK_BYTES);
    m._free(sPtr); m._free(pkPtr); m._free(skPtr);
  }
}

/** Sign a message with ML-DSA-65. Returns the signature bytes. */
export async function mlDSA65Sign(secretKey: Uint8Array, message: Uint8Array): Promise<Uint8Array> {
  const m = await mod();
  const skPtr  = m._malloc(MLDSA65_SK_BYTES);
  const msgPtr = m._malloc(message.length);
  const sigPtr = m._malloc(MLDSA65_SIG_BYTES);
  const lenPtr = m._malloc(SIZE_T_BYTES);
  try {
    m.HEAPU8.set(secretKey, skPtr);
    m.HEAPU8.set(message, msgPtr);
    const rc: number = m._qntm_mldsa65_sign(skPtr, msgPtr, message.length, sigPtr, lenPtr);
    if (rc !== 0) throw new Error('WASM: ML-DSA-65 sign failed');
    const sigLen = m.HEAPU32[lenPtr >> 2];
    return m.HEAPU8.slice(sigPtr, sigPtr + sigLen);
  } finally {
    m._free(skPtr); m._free(msgPtr); m._free(sigPtr); m._free(lenPtr);
  }
}

/** Verify an ML-DSA-65 signature. Returns true if valid. */
export async function mlDSA65Verify(
  publicKey: Uint8Array, message: Uint8Array, signature: Uint8Array,
): Promise<boolean> {
  const m = await mod();
  const pkPtr  = m._malloc(MLDSA65_PK_BYTES);
  const msgPtr = m._malloc(message.length);
  const sigPtr = m._malloc(signature.length);
  try {
    m.HEAPU8.set(publicKey, pkPtr);
    m.HEAPU8.set(message, msgPtr);
    m.HEAPU8.set(signature, sigPtr);
    const rc: number = m._qntm_mldsa65_verify(pkPtr, msgPtr, message.length, sigPtr, signature.length);
    return rc === 1;
  } finally {
    m._free(pkPtr); m._free(msgPtr); m._free(sigPtr);
  }
}

// ── Falcon-512 / FN-DSA (FIPS 206) ───────────────────────────────────────

/** Generate a Falcon-512 keypair deterministically from a 32-byte seed. */
export async function falcon512KeypairFromSeed(seed32: Uint8Array): Promise<DeterministicKeypair> {
  if (seed32.length < 32) throw new Error(`seed must be ≥ 32 bytes, got ${seed32.length}`);
  const m = await mod();
  const sPtr = m._malloc(32), pkPtr = m._malloc(FALCON512_PK_BYTES), skPtr = m._malloc(FALCON512_SK_BYTES);
  try {
    m.HEAPU8.set(seed32.slice(0, 32), sPtr);
    const rc: number = m._qntm_falcon512_keypair_from_seed(sPtr, pkPtr, skPtr);
    if (rc !== 0) throw new Error('WASM: Falcon-512 keygen failed');
    return {
      publicKey: m.HEAPU8.slice(pkPtr, pkPtr + FALCON512_PK_BYTES),
      secretKey: m.HEAPU8.slice(skPtr, skPtr + FALCON512_SK_BYTES),
    };
  } finally {
    m.HEAPU8.fill(0, skPtr, skPtr + FALCON512_SK_BYTES);
    m._free(sPtr); m._free(pkPtr); m._free(skPtr);
  }
}

/** Sign a message with Falcon-512 (FN-DSA). Returns the signature bytes. */
export async function falcon512Sign(secretKey: Uint8Array, message: Uint8Array): Promise<Uint8Array> {
  const m = await mod();
  const skPtr  = m._malloc(FALCON512_SK_BYTES);
  const msgPtr = m._malloc(message.length);
  const sigPtr = m._malloc(FALCON512_SIG_BYTES);
  const lenPtr = m._malloc(SIZE_T_BYTES);
  try {
    m.HEAPU8.set(secretKey, skPtr);
    m.HEAPU8.set(message, msgPtr);
    const rc: number = m._qntm_falcon512_sign(skPtr, msgPtr, message.length, sigPtr, lenPtr);
    if (rc !== 0) throw new Error('WASM: Falcon-512 sign failed');
    const sigLen = m.HEAPU32[lenPtr >> 2];
    return m.HEAPU8.slice(sigPtr, sigPtr + sigLen);
  } finally {
    m._free(skPtr); m._free(msgPtr); m._free(sigPtr); m._free(lenPtr);
  }
}

/** Verify a Falcon-512 signature. Returns true if valid. */
export async function falcon512Verify(
  publicKey: Uint8Array, message: Uint8Array, signature: Uint8Array,
): Promise<boolean> {
  const m = await mod();
  const pkPtr  = m._malloc(FALCON512_PK_BYTES);
  const msgPtr = m._malloc(message.length);
  const sigPtr = m._malloc(signature.length);
  try {
    m.HEAPU8.set(publicKey, pkPtr);
    m.HEAPU8.set(message, msgPtr);
    m.HEAPU8.set(signature, sigPtr);
    const rc: number = m._qntm_falcon512_verify(pkPtr, msgPtr, message.length, sigPtr, signature.length);
    return rc === 1;
  } finally {
    m._free(pkPtr); m._free(msgPtr); m._free(sigPtr);
  }
}
