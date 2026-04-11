import { describe, it, expect } from 'vitest';
import { generateKey, keyFromMnemonic, validateAddress, addressFromPubKey } from './keys.js';

// Note: These tests require liboqs-js WASM to load.
// In Node 18+ with vitest, the Web Crypto API is available globally.

describe('generateKey', () => {
  it('produces a 24-word mnemonic', async () => {
    const kp = await generateKey();
    expect(kp.mnemonic).toBeDefined();
    const words = kp.mnemonic!.split(' ');
    expect(words).toHaveLength(24);
  });

  it('produces a qntm1... address', async () => {
    const kp = await generateKey();
    expect(kp.address).toMatch(/^qntm1/);
  });

  it('produces non-empty keys', async () => {
    const kp = await generateKey();
    expect(kp.publicKey.length).toBeGreaterThan(0);
    expect(kp.privateKey.length).toBeGreaterThan(0);
  });

  it('produces unique keypairs on each call', async () => {
    const kp1 = await generateKey();
    const kp2 = await generateKey();
    expect(kp1.address).not.toBe(kp2.address);
    expect(kp1.mnemonic).not.toBe(kp2.mnemonic);
  });
});

describe('keyFromMnemonic', () => {
  it('is deterministic — same mnemonic always produces same address', async () => {
    const kp = await generateKey();
    const kp2 = await keyFromMnemonic(kp.mnemonic!);
    expect(kp.address).toBe(kp2.address);
  });

  it('rejects invalid mnemonic', async () => {
    await expect(keyFromMnemonic('not valid mnemonic words here')).rejects.toThrow();
  });

  it('rejects empty string', async () => {
    await expect(keyFromMnemonic('')).rejects.toThrow();
  });
});

describe('validateAddress', () => {
  it('accepts valid qntm1 address', async () => {
    const kp = await generateKey();
    expect(validateAddress(kp.address)).toBe(true);
  });

  it('rejects wrong HRP', () => {
    expect(validateAddress('cosmos1qxecm6qvkpgapvxaqxp3t5q58zn74m8xsjaxf9')).toBe(false);
  });

  it('rejects garbage', () => {
    expect(validateAddress('not-an-address')).toBe(false);
    expect(validateAddress('')).toBe(false);
  });
});
