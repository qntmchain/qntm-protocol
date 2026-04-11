# QNTM BTC Quantum Safety Checker

A Cloudflare Worker that assesses the quantum vulnerability of any Bitcoin address.

Enter a Bitcoin address → get back a risk level, risk score, and plain-English explanation
of what a quantum computer could do to that address today vs. after Q-Day.

**Live API:** `https://api.qntmchain.ai/btc-check?address=<your-address>`

---

## What It Does

Bitcoin addresses have different levels of exposure to quantum attacks, depending on how
much of the public key is visible on-chain:

- **P2PK** — public key directly in the locking script. Critical risk.
- **P2PKH (reused)** — sent at least one transaction, public key now visible. High risk.
- **P2PKH (unused)** — never spent from. Key hidden until first spend. Medium risk.
- **P2SH** — script hidden, but still ECDSA underneath. Medium risk.
- **P2WPKH (Native SegWit)** — key revealed on spend. Medium risk.
- **P2TR (Taproot)** — best available classical format. Not post-quantum immune. Low risk.

The checker calls [Mempool.space](https://mempool.space) to determine if an address has
sent transactions (public key exposed), then applies the risk model above.

---

## API

Full API documentation: [docs/api.md](docs/api.md)

Quick reference:

```
GET https://api.qntmchain.ai/btc-check?address=1A1zP1eP5QGefi2DMPTfTL5SLmv7Divf6

{
  "address": "1A1zP1eP5QGefi2DMPTfTL5SLmv7Divf6",
  "addressType": "P2PKH (Unused)",
  "riskLevel": "medium",
  "riskScore": 40,
  "keyReused": false,
  "publicKeyExposed": false,
  "explanation": "...",
  "recommendation": "..."
}
```

---

## Development

### Prerequisites

- Node.js 18+
- [Wrangler CLI](https://developers.cloudflare.com/workers/wrangler/) (`npm install -g wrangler`)
- Cloudflare account (free tier is sufficient)

### Install

```bash
cd tools/btc-checker
npm install
```

### Run locally

```bash
npm run dev
# Worker runs at http://localhost:8787
# Test: curl "http://localhost:8787/btc-check?address=1A1zP1eP5QGefi2DMPTfTL5SLmv7Divf6"
```

### Type-check

```bash
npm run check   # tsc --noEmit
```

### Test

```bash
npm test        # vitest run — 19 tests
```

---

## Deploy

### First-time setup

1. Authenticate wrangler:
   ```bash
   wrangler login
   ```

2. Verify `wrangler.toml` matches your Cloudflare zone and route:
   ```toml
   [[routes]]
   pattern = "api.qntmchain.ai/btc-check*"
   zone_name = "qntmchain.ai"
   ```

3. Deploy:
   ```bash
   npm run deploy
   # or: wrangler deploy
   ```

### Environment variables

Set in `wrangler.toml` under `[vars]`:

| Variable         | Default                          | Description                   |
|------------------|----------------------------------|-------------------------------|
| `MEMPOOL_API`    | `https://mempool.space/api`      | Mempool.space API base URL    |
| `ALLOWED_ORIGIN` | `https://qntmchain.ai`           | CORS allowed origin           |

For secret variables (if added later), use:
```bash
wrangler secret put MY_SECRET
```

### Update

```bash
wrangler deploy   # deploys current src/worker.ts
```

Changes are live globally within ~30 seconds.

---

## Architecture

```
Client → Cloudflare Edge (Worker) → Mempool.space API
                  ↓
         Risk assessment (stateless)
                  ↓
         JSON response (cached 5 min)
```

- **Stateless** — no KV, no R2, no database. Every request is self-contained.
- **Cached** — Cloudflare caches responses at the edge for 5 minutes. Mempool.space
  upstream is also cached 5 minutes via `cf: { cacheTtl: 300 }`.
- **Free tier** — 100,000 requests/day, $0/month.

---

## License

MIT — see [LICENSE-MIT](../../LICENSE-MIT)
