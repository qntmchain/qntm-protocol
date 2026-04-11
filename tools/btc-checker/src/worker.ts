/**
 * QNTM BTC Quantum Safety Checker — Cloudflare Worker
 *
 * Runs at the edge, zero cold start, global CDN.
 * Calls Mempool.space public API to get address data.
 * Returns quantum vulnerability assessment.
 *
 * Route: api.qntmchain.ai/btc-check?address=...
 */

export interface Env {
  MEMPOOL_API: string;
  ALLOWED_ORIGIN: string;
}

interface AddressResult {
  address: string;
  addressType: string;
  riskLevel: 'critical' | 'high' | 'medium' | 'low';
  riskScore: number;
  keyReused: boolean;
  publicKeyExposed: boolean;
  explanation: string;
  recommendation: string;
}

interface MempoolAddress {
  chain_stats: {
    tx_count: number;
    funded_txo_count: number;
    spent_txo_count: number;
  };
}

function detectAddressType(address: string): string {
  if (address.startsWith('bc1p')) return 'p2tr';
  if (address.startsWith('bc1q')) return 'p2wpkh';
  if (address.startsWith('3')) return 'p2sh';
  if (address.startsWith('1')) return 'p2pkh';
  return 'unknown';
}

function validateBitcoinAddress(address: string): boolean {
  // Basic format check — not a full validator but catches obvious garbage
  if (!address || address.length < 25 || address.length > 62) return false;
  return /^(1|3|bc1)[a-zA-HJ-NP-Z0-9]{24,60}$/.test(address);
}

function corsHeaders(origin: string): Record<string, string> {
  return {
    'Access-Control-Allow-Origin': origin,
    'Access-Control-Allow-Methods': 'GET, OPTIONS',
    'Access-Control-Allow-Headers': 'Content-Type',
    'Access-Control-Max-Age': '86400',
  };
}

function buildResult(address: string, type: string, data: MempoolAddress): AddressResult {
  const hasSentTx = data.chain_stats.spent_txo_count > 0;
  const effectiveType = type === 'p2pkh' && hasSentTx ? 'p2pkh_reused' : type;

  const CONFIG: Record<string, { level: AddressResult['riskLevel']; score: number; label: string }> = {
    p2pkh_reused: { level: 'high',     score: 80, label: 'P2PKH (Reused Key)' },
    p2pkh:        { level: 'medium',   score: 40, label: 'P2PKH (Unused)' },
    p2sh:         { level: 'medium',   score: 50, label: 'P2SH (Script Hash)' },
    p2wpkh:       { level: 'medium',   score: 30, label: 'Native SegWit (P2WPKH)' },
    p2tr:         { level: 'low',      score: 15, label: 'Taproot (P2TR)' },
    p2pk:         { level: 'critical', score: 100, label: 'P2PK (Pay-to-Public-Key)' },
    unknown:      { level: 'medium',   score: 50, label: 'Unknown type' },
  };

  const cfg = CONFIG[effectiveType] || CONFIG['unknown'];
  const publicKeyExposed = hasSentTx || type === 'p2pk';

  const EXPLANATIONS: Record<string, string> = {
    p2pkh_reused: 'This P2PKH address has sent transactions, exposing the public key on-chain. Shor\'s algorithm can derive the private key from an exposed public key on a sufficiently powerful quantum computer.',
    p2pkh: 'This P2PKH address has not yet sent a transaction. The public key is not exposed. The moment you send from it, the key becomes visible and the address becomes vulnerable.',
    p2sh: 'P2SH hides the script until spending. Risk depends on the underlying redeem script. Not quantum-resistant regardless of script type.',
    p2wpkh: 'Native SegWit reduces some exposure through script hashing, but the public key is revealed when you spend. Not quantum-resistant.',
    p2tr: 'Taproot is the most forward-looking classical Bitcoin address format. It is not post-quantum resistant. The underlying key scheme remains ECDSA-vulnerable.',
    p2pk: 'P2PK addresses expose the full public key directly in the locking script. This is the highest-risk address type. Vulnerable today to a sufficiently capable quantum attacker.',
    unknown: 'Address type could not be determined. Treat as medium risk and do not reuse.',
  };

  const RECOMMENDATIONS: Record<string, string> = {
    p2pkh_reused: 'Move funds to a fresh address as a precaution. Plan for quantum-resistant alternatives before Q-Day.',
    p2pkh: 'Safe as long as you do not send from this address. Move to a quantum-resistant chain before Q-Day if holding significant value.',
    p2sh: 'Migrate to a quantum-resistant solution before the ECDSA break threshold is reached.',
    p2wpkh: 'Lower immediate risk but not immune. Plan your migration before Q-Day.',
    p2tr: 'Best available classical option. Still not post-quantum immune. Plan accordingly.',
    p2pk: 'Treat as compromised in a post-quantum world. Migrate immediately if holding significant value.',
    unknown: 'Unable to assess. Migrate to a known address type and plan for post-quantum alternatives.',
  };

  return {
    address,
    addressType: cfg.label,
    riskLevel: cfg.level,
    riskScore: cfg.score,
    keyReused: hasSentTx,
    publicKeyExposed,
    explanation: EXPLANATIONS[effectiveType] || EXPLANATIONS['unknown'],
    recommendation: RECOMMENDATIONS[effectiveType] || RECOMMENDATIONS['unknown'],
  };
}

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    const url = new URL(request.url);
    const origin = request.headers.get('Origin') || env.ALLOWED_ORIGIN;
    const headers = {
      'Content-Type': 'application/json',
      'Cache-Control': 'public, max-age=300', // cache results 5 min
      ...corsHeaders(env.ALLOWED_ORIGIN),
    };

    // CORS preflight
    if (request.method === 'OPTIONS') {
      return new Response(null, { status: 204, headers });
    }

    // Health check
    if (url.pathname === '/health' || url.pathname.endsWith('/health')) {
      return Response.json({ status: 'ok', service: 'qntm-btc-checker' }, { headers });
    }

    // Only GET allowed
    if (request.method !== 'GET') {
      return Response.json({ error: 'Method not allowed' }, { status: 405, headers });
    }

    const address = url.searchParams.get('address')?.trim();

    if (!address) {
      return Response.json({ error: 'address parameter is required' }, { status: 400, headers });
    }

    if (!validateBitcoinAddress(address)) {
      return Response.json({ error: 'Invalid Bitcoin address format' }, { status: 400, headers });
    }

    try {
      const mempoolResponse = await fetch(`${env.MEMPOOL_API}/address/${address}`, {
        headers: { 'User-Agent': 'qntmchain.ai/btc-checker' },
        // Cloudflare Workers cache the upstream response
        cf: { cacheTtl: 300, cacheEverything: true },
      } as RequestInit);

      if (!mempoolResponse.ok) {
        if (mempoolResponse.status === 404) {
          return Response.json({ error: 'Bitcoin address not found' }, { status: 404, headers });
        }
        throw new Error(`Mempool.space API error: ${mempoolResponse.status}`);
      }

      const data: MempoolAddress = await mempoolResponse.json();
      const type = detectAddressType(address);
      const result = buildResult(address, type, data);

      return Response.json(result, { headers });

    } catch (err) {
      console.error('BTC checker error:', err);
      return Response.json(
        { error: 'Unable to fetch address data. Please try again.' },
        { status: 502, headers }
      );
    }
  },
};
