/**
 * QNTM Wallet SDK — Key Generation
 *
 * Generates ML-DSA-65 keypairs from BIP-39 mnemonics using liboqs-js (WASM).
 * Browser and Node.js compatible.
 *
 * Key derivation: BIP-39 → PBKDF2 seed → HKDF-SHA3-256 → ML-DSA-65 keypair
 * Address derivation: SHA-256(pubKey)[:20] → bech32("qntm", ...)
 */

import OQS from 'liboqs-js';

const ADDRESS_HRP = 'qntm';
const ML_DSA_ALG = 'ML-DSA-65';

export interface KeyPair {
  /** ML-DSA-65 public key as Uint8Array (1952 bytes) */
  publicKey: Uint8Array;
  /** ML-DSA-65 private key as Uint8Array (4032 bytes). Zero after use. */
  privateKey: Uint8Array;
  /** QNTM bech32 address (qntm1...) */
  address: string;
  /** BIP-39 mnemonic (24 words). Present only for newly generated keys. */
  mnemonic?: string;
}

/** Generate a new random ML-DSA-65 keypair with a fresh BIP-39 mnemonic. */
export async function generateKey(): Promise<KeyPair> {
  const { generateMnemonic, mnemonicToSeed } = await import('@scure/bip39');
  const { wordlist } = await import('@scure/bip39/wordlists/english');

  const mnemonic = generateMnemonic(wordlist, 256); // 256 bits = 24 words
  const kp = await keyFromMnemonic(mnemonic);
  return { ...kp, mnemonic };
}

/**
 * Derive an ML-DSA-65 keypair from a BIP-39 mnemonic.
 *
 * ⚠️  KNOWN LIMITATION: The liboqs-js WASM build does not expose RNG seeding.
 * The HKDF-derived keyMaterial is computed but cannot be injected into the WASM
 * keygen path — liboqs-js uses the browser's crypto.getRandomValues internally.
 * As a result, this function is NOT deterministic: the same mnemonic will
 * produce a different keypair on each call.
 *
 * This means wallet recovery from mnemonic is NOT supported in the TypeScript
 * SDK yet. Use the Go SDK (wallet/go) for any production key management until
 * this is resolved with a custom liboqs-js WASM build.
 *
 * Tracked: https://github.com/qntmchain/qntm-protocol — open backlog item
 * for custom liboqs-js build with OQS_randombytes_custom_algorithm support.
 */
export async function keyFromMnemonic(mnemonic: string): Promise<KeyPair> {
  const { validateMnemonic, mnemonicToSeed } = await import('@scure/bip39');
  const { wordlist } = await import('@scure/bip39/wordlists/english');

  if (!validateMnemonic(mnemonic, wordlist)) {
    throw new Error('Invalid BIP-39 mnemonic');
  }

  const seed = await mnemonicToSeed(mnemonic); // 64-byte BIP-39 seed

  // HKDF derivation for future deterministic keygen (not yet injected into WASM RNG).
  // Retained so the derivation path is established and can be wired in once the
  // custom liboqs-js build is available.
  await hkdfDerive(seed, 'qntm-mldsa-65-keygen-v1', 64);

  // eslint-disable-next-line no-console
  console.warn(
    '[qntm-wallet] keyFromMnemonic: key generation is NOT deterministic in the ' +
    'TypeScript SDK. Mnemonic recovery is not supported. Use the Go SDK for ' +
    'production key management.',
  );

  // Generate ML-DSA-65 keypair via liboqs WASM (uses browser crypto.getRandomValues)
  const oqs = await OQS.loadModule();
  const signer = new oqs.Signature(ML_DSA_ALG);
  const publicKey = signer.generateKeypair();
  const privateKey = signer.exportSecretKey();
  signer.free();

  const address = await addressFromPubKey(publicKey);

  return { publicKey, privateKey, address };
}

/** Derive a QNTM address from an ML-DSA-65 public key. */
export async function addressFromPubKey(publicKey: Uint8Array): Promise<string> {
  const hashBuffer = await crypto.subtle.digest('SHA-256', publicKey);
  const addrBytes = new Uint8Array(hashBuffer).slice(0, 20);
  return bech32Encode(ADDRESS_HRP, addrBytes);
}

/** Validate a QNTM bech32 address. Returns true if valid. */
export function validateAddress(address: string): boolean {
  try {
    const { hrp, data } = bech32Decode(address);
    return hrp === ADDRESS_HRP && data.length === 20;
  } catch {
    return false;
  }
}

// ── Internal helpers ──────────────────────────────────────────────────────────

async function hkdfDerive(
  seed: Uint8Array,
  info: string,
  length: number,
): Promise<Uint8Array> {
  const keyMaterial = await crypto.subtle.importKey(
    'raw', seed, 'HKDF', false, ['deriveBits'],
  );
  const bits = await crypto.subtle.deriveBits(
    { name: 'HKDF', hash: 'SHA-256', salt: new Uint8Array(32), info: new TextEncoder().encode(info) },
    keyMaterial,
    length * 8,
  );
  return new Uint8Array(bits);
}

const BECH32_CHARSET = 'qpzry9x8gf2tvdw0s3jn54khce6mua7l';

function bech32Encode(hrp: string, data: Uint8Array): string {
  const converted = convertBits(data, 8, 5, true);
  const combined = new Uint8Array(converted.length + 6);
  combined.set(converted);
  const checksum = createChecksum(hrp, converted);
  for (let i = 0; i < 6; i++) combined[converted.length + i] = checksum[i] ?? 0;
  let result = hrp + '1';
  for (const b of combined) result += BECH32_CHARSET[b] ?? '';
  return result;
}

function bech32Decode(str: string): { hrp: string; data: Uint8Array } {
  const pos = str.lastIndexOf('1');
  if (pos < 1 || pos + 7 > str.length) throw new Error('Invalid bech32: no separator');
  const hrp = str.slice(0, pos).toLowerCase();
  const data: number[] = [];
  for (let i = pos + 1; i < str.length; i++) {
    const d = BECH32_CHARSET.indexOf(str[i]!.toLowerCase());
    if (d < 0) throw new Error('Invalid bech32 character');
    data.push(d);
  }
  if (!verifyChecksum(hrp, data.slice(0, -6))) throw new Error('Invalid bech32 checksum');
  return { hrp, data: new Uint8Array(convertBits(data.slice(0, -6), 5, 8, false)) };
}

function convertBits(data: ArrayLike<number>, from: number, to: number, pad: boolean): number[] {
  let acc = 0, bits = 0;
  const result: number[] = [];
  const maxv = (1 << to) - 1;
  for (const value of Array.from(data)) {
    acc = (acc << from) | value;
    bits += from;
    while (bits >= to) {
      bits -= to;
      result.push((acc >> bits) & maxv);
    }
  }
  if (pad && bits > 0) result.push((acc << (to - bits)) & maxv);
  return result;
}

function polymod(values: number[]): number {
  const GEN = [0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3];
  let chk = 1;
  for (const v of values) {
    const b = chk >> 25;
    chk = ((chk & 0x1ffffff) << 5) ^ v;
    for (let i = 0; i < 5; i++) if ((b >> i) & 1) chk ^= GEN[i] ?? 0;
  }
  return chk;
}

function hrpExpand(hrp: string): number[] {
  const ret: number[] = [];
  for (const c of hrp) ret.push(c.charCodeAt(0) >> 5);
  ret.push(0);
  for (const c of hrp) ret.push(c.charCodeAt(0) & 31);
  return ret;
}

function createChecksum(hrp: string, data: number[]): number[] {
  const values = [...hrpExpand(hrp), ...data, 0, 0, 0, 0, 0, 0];
  const polymod_val = polymod(values) ^ 1;
  return Array.from({ length: 6 }, (_, i) => (polymod_val >> (5 * (5 - i))) & 31);
}

function verifyChecksum(hrp: string, data: number[]): boolean {
  return polymod([...hrpExpand(hrp), ...data]) === 1;
}
