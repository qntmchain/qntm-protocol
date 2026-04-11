/**
 * Unit tests for QNTM BTC Quantum Safety Checker Worker
 *
 * Tests: all address types, all risk levels, all error paths.
 * Uses vitest with vi.stubGlobal('fetch', ...) to mock upstream Mempool.space calls.
 */

import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import worker, { type Env } from './worker.js';

// ── Test fixtures ─────────────────────────────────────────────────────────────

const ENV: Env = {
  MEMPOOL_API: 'https://mempool.space/api',
  ALLOWED_ORIGIN: 'https://qntmchain.ai',
};

/** Build a test Request for the worker's fetch handler */
function makeRequest(address?: string, method = 'GET', origin?: string): Request {
  const url = address
    ? `https://api.qntmchain.ai/btc-check?address=${encodeURIComponent(address)}`
    : 'https://api.qntmchain.ai/btc-check';
  return new Request(url, {
    method,
    headers: origin ? { Origin: origin } : {},
  });
}

/** Build a mocked Mempool.space address response */
function mempoolData(txCount: number, spentTxoCount: number) {
  return {
    chain_stats: {
      tx_count: txCount,
      funded_txo_count: txCount,
      spent_txo_count: spentTxoCount,
    },
  };
}

/** Mock global fetch to return the given mempool data */
function mockMempool(data: object, status = 200) {
  vi.stubGlobal(
    'fetch',
    vi.fn().mockResolvedValue(
      new Response(JSON.stringify(data), {
        status,
        headers: { 'Content-Type': 'application/json' },
      })
    )
  );
}

// Bitcoin address samples — these are test vectors, not real wallets
const ADDRESSES = {
  p2pkh:   '1A1zP1eP5QGefi2DMPTfTL5SLmv7Divf6',  // Satoshi genesis — never spent
  p2sh:    '3J98t1WpEZ73CNmQviecrnyiWrnqRhWNLy',
  p2wpkh:  'bc1qar0srrr7xfkvy5l643lydnw9re59gtzzwf5mdq',
  p2tr:    'bc1p5d7rjq7g6rdk2yhzks9smlaqtedr4dekq08ge8ztwac72sfr9rusxg3297',
};

// ── Test suite ────────────────────────────────────────────────────────────────

beforeEach(() => {
  vi.restoreAllMocks();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('Health check', () => {
  it('GET /health returns 200 ok', async () => {
    const req = new Request('https://api.qntmchain.ai/health', { method: 'GET' });
    const res = await worker.fetch(req, ENV, {} as ExecutionContext);
    expect(res.status).toBe(200);
    const body = await res.json() as Record<string, string>;
    expect(body.status).toBe('ok');
    expect(body.service).toBe('qntm-btc-checker');
  });
});

describe('CORS preflight', () => {
  it('OPTIONS returns 204 with CORS headers', async () => {
    const req = new Request('https://api.qntmchain.ai/btc-check', {
      method: 'OPTIONS',
      headers: { Origin: 'https://qntmchain.ai' },
    });
    const res = await worker.fetch(req, ENV, {} as ExecutionContext);
    expect(res.status).toBe(204);
    expect(res.headers.get('Access-Control-Allow-Origin')).toBe('https://qntmchain.ai');
    expect(res.headers.get('Access-Control-Allow-Methods')).toContain('GET');
  });
});

describe('Input validation', () => {
  it('missing address returns 400', async () => {
    const req = makeRequest(undefined);
    const res = await worker.fetch(req, ENV, {} as ExecutionContext);
    expect(res.status).toBe(400);
    const body = await res.json() as Record<string, string>;
    expect(body.error).toMatch(/address parameter is required/i);
  });

  it('too-short address returns 400', async () => {
    const req = makeRequest('1abc');
    const res = await worker.fetch(req, ENV, {} as ExecutionContext);
    expect(res.status).toBe(400);
    const body = await res.json() as Record<string, string>;
    expect(body.error).toMatch(/invalid bitcoin address/i);
  });

  it('too-long address returns 400', async () => {
    const req = makeRequest('1' + 'a'.repeat(63));
    const res = await worker.fetch(req, ENV, {} as ExecutionContext);
    expect(res.status).toBe(400);
    const body = await res.json() as Record<string, string>;
    expect(body.error).toMatch(/invalid bitcoin address/i);
  });

  it('address with invalid characters returns 400', async () => {
    // '0', 'O', 'I', 'l' are excluded from base58
    const req = makeRequest('1O0IlInvalidBase58Address123456');
    const res = await worker.fetch(req, ENV, {} as ExecutionContext);
    expect(res.status).toBe(400);
  });

  it('POST returns 405', async () => {
    const req = makeRequest(ADDRESSES.p2pkh, 'POST');
    const res = await worker.fetch(req, ENV, {} as ExecutionContext);
    expect(res.status).toBe(405);
    const body = await res.json() as Record<string, string>;
    expect(body.error).toMatch(/method not allowed/i);
  });
});

describe('Address type detection and risk levels', () => {
  describe('P2PKH — unused (no outgoing transactions)', () => {
    it('returns medium risk with score 40', async () => {
      mockMempool(mempoolData(1, 0));  // received but never spent
      const req = makeRequest(ADDRESSES.p2pkh);
      const res = await worker.fetch(req, ENV, {} as ExecutionContext);
      expect(res.status).toBe(200);
      const body = await res.json() as Record<string, unknown>;
      expect(body.riskLevel).toBe('medium');
      expect(body.riskScore).toBe(40);
      expect(body.keyReused).toBe(false);
      expect(body.publicKeyExposed).toBe(false);
      expect(body.addressType).toContain('P2PKH');
    });
  });

  describe('P2PKH — reused (has outgoing transactions)', () => {
    it('returns high risk with score 80', async () => {
      mockMempool(mempoolData(3, 2));  // has spent outputs — key exposed
      const req = makeRequest(ADDRESSES.p2pkh);
      const res = await worker.fetch(req, ENV, {} as ExecutionContext);
      expect(res.status).toBe(200);
      const body = await res.json() as Record<string, unknown>;
      expect(body.riskLevel).toBe('high');
      expect(body.riskScore).toBe(80);
      expect(body.keyReused).toBe(true);
      expect(body.publicKeyExposed).toBe(true);
      expect(body.addressType).toContain('Reused');
    });
  });

  describe('P2SH', () => {
    it('returns medium risk with score 50', async () => {
      mockMempool(mempoolData(1, 0));
      const req = makeRequest(ADDRESSES.p2sh);
      const res = await worker.fetch(req, ENV, {} as ExecutionContext);
      expect(res.status).toBe(200);
      const body = await res.json() as Record<string, unknown>;
      expect(body.riskLevel).toBe('medium');
      expect(body.riskScore).toBe(50);
      expect(body.addressType).toContain('P2SH');
    });
  });

  describe('P2WPKH (Native SegWit)', () => {
    it('returns medium risk with score 30', async () => {
      mockMempool(mempoolData(1, 0));
      const req = makeRequest(ADDRESSES.p2wpkh);
      const res = await worker.fetch(req, ENV, {} as ExecutionContext);
      expect(res.status).toBe(200);
      const body = await res.json() as Record<string, unknown>;
      expect(body.riskLevel).toBe('medium');
      expect(body.riskScore).toBe(30);
      expect(body.addressType).toContain('SegWit');
    });
  });

  describe('P2TR (Taproot)', () => {
    it('returns low risk with score 15', async () => {
      mockMempool(mempoolData(1, 0));
      const req = makeRequest(ADDRESSES.p2tr);
      const res = await worker.fetch(req, ENV, {} as ExecutionContext);
      expect(res.status).toBe(200);
      const body = await res.json() as Record<string, unknown>;
      expect(body.riskLevel).toBe('low');
      expect(body.riskScore).toBe(15);
      expect(body.addressType).toContain('Taproot');
    });
  });

  describe('Response shape', () => {
    it('response includes all required fields', async () => {
      mockMempool(mempoolData(1, 0));
      const req = makeRequest(ADDRESSES.p2pkh);
      const res = await worker.fetch(req, ENV, {} as ExecutionContext);
      const body = await res.json() as Record<string, unknown>;
      expect(body).toHaveProperty('address');
      expect(body).toHaveProperty('addressType');
      expect(body).toHaveProperty('riskLevel');
      expect(body).toHaveProperty('riskScore');
      expect(body).toHaveProperty('keyReused');
      expect(body).toHaveProperty('publicKeyExposed');
      expect(body).toHaveProperty('explanation');
      expect(body).toHaveProperty('recommendation');
    });

    it('address field in response matches input address', async () => {
      mockMempool(mempoolData(0, 0));
      const req = makeRequest(ADDRESSES.p2tr);
      const res = await worker.fetch(req, ENV, {} as ExecutionContext);
      const body = await res.json() as Record<string, unknown>;
      expect(body.address).toBe(ADDRESSES.p2tr);
    });
  });
});

describe('Upstream error handling', () => {
  it('Mempool 404 returns 404 to client', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(new Response(null, { status: 404 }))
    );
    const req = makeRequest(ADDRESSES.p2pkh);
    const res = await worker.fetch(req, ENV, {} as ExecutionContext);
    expect(res.status).toBe(404);
    const body = await res.json() as Record<string, string>;
    expect(body.error).toMatch(/not found/i);
  });

  it('Mempool 500 returns 502 to client', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(new Response(null, { status: 500 }))
    );
    const req = makeRequest(ADDRESSES.p2pkh);
    const res = await worker.fetch(req, ENV, {} as ExecutionContext);
    expect(res.status).toBe(502);
    const body = await res.json() as Record<string, string>;
    expect(body.error).toMatch(/unable to fetch/i);
  });

  it('Mempool network error returns 502', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockRejectedValue(new Error('network failure'))
    );
    const req = makeRequest(ADDRESSES.p2pkh);
    const res = await worker.fetch(req, ENV, {} as ExecutionContext);
    expect(res.status).toBe(502);
  });
});

describe('Cache and CORS headers on success', () => {
  it('success response includes Cache-Control with 300s TTL', async () => {
    mockMempool(mempoolData(0, 0));
    const req = makeRequest(ADDRESSES.p2tr);
    const res = await worker.fetch(req, ENV, {} as ExecutionContext);
    expect(res.headers.get('Cache-Control')).toContain('max-age=300');
  });

  it('success response includes CORS header', async () => {
    mockMempool(mempoolData(0, 0));
    const req = makeRequest(ADDRESSES.p2tr);
    const res = await worker.fetch(req, ENV, {} as ExecutionContext);
    expect(res.headers.get('Access-Control-Allow-Origin')).toBe('https://qntmchain.ai');
  });
});
