# BTC Quantum Safety Checker — API Reference

**Base URL:** `https://api.qntmchain.ai`

---

## Endpoints

### `GET /btc-check`

Assess the quantum vulnerability of a Bitcoin address.

#### Query Parameters

| Parameter | Type   | Required | Description                    |
|-----------|--------|----------|--------------------------------|
| `address` | string | Yes      | Bitcoin address to check       |

Supported address types: P2PKH (`1...`), P2SH (`3...`), P2WPKH (`bc1q...`), P2TR (`bc1p...`)

#### Example Request

```
GET https://api.qntmchain.ai/btc-check?address=1A1zP1eP5QGefi2DMPTfTL5SLmv7Divf6
```

#### Success Response — `200 OK`

```json
{
  "address": "1A1zP1eP5QGefi2DMPTfTL5SLmv7Divf6",
  "addressType": "P2PKH (Unused)",
  "riskLevel": "medium",
  "riskScore": 40,
  "keyReused": false,
  "publicKeyExposed": false,
  "explanation": "This P2PKH address has not yet sent a transaction...",
  "recommendation": "Safe as long as you do not send from this address..."
}
```

#### Response Fields

| Field              | Type    | Description                                                             |
|--------------------|---------|-------------------------------------------------------------------------|
| `address`          | string  | The queried Bitcoin address (echoed back)                               |
| `addressType`      | string  | Human-readable address type label                                       |
| `riskLevel`        | string  | One of: `critical`, `high`, `medium`, `low` — see Risk Levels below    |
| `riskScore`        | number  | 0–100 numeric risk score (higher = more vulnerable)                     |
| `keyReused`        | boolean | `true` if the address has sent transactions (public key visible on-chain)|
| `publicKeyExposed` | boolean | `true` if the public key is visible on-chain                            |
| `explanation`      | string  | Plain-English explanation of the risk                                   |
| `recommendation`   | string  | Recommended action                                                      |

---

## Risk Levels

| Level      | Score | Address Type            | Description                                                         |
|------------|-------|-------------------------|---------------------------------------------------------------------|
| `critical` | 100   | P2PK                    | Public key exposed directly in locking script. Highest risk.        |
| `high`     | 80    | P2PKH (key reused)      | Sent transactions — public key exposed on-chain. Vulnerable to Shor.|
| `medium`   | 50    | P2SH                    | Script hidden until spend. Not quantum-resistant.                   |
| `medium`   | 40    | P2PKH (unused)          | Public key not yet exposed. Becomes high-risk on first spend.       |
| `medium`   | 30    | P2WPKH (Native SegWit)  | Lower immediate exposure, but key revealed on spend.                |
| `low`      | 15    | P2TR (Taproot)          | Best available classical format. Not post-quantum immune.           |

**Key reuse detection:** An address is considered to have an exposed public key when its
`chain_stats.spent_txo_count > 0`, meaning it has signed and broadcast at least one
outgoing transaction.

---

## Error Responses

| HTTP Status | Condition                                      | Response body                                          |
|-------------|------------------------------------------------|--------------------------------------------------------|
| `400`       | Missing `address` parameter                    | `{"error": "address parameter is required"}`           |
| `400`       | Invalid Bitcoin address format                 | `{"error": "Invalid Bitcoin address format"}`          |
| `404`       | Address not found on Mempool.space             | `{"error": "Bitcoin address not found"}`               |
| `405`       | Non-GET/OPTIONS request method                 | `{"error": "Method not allowed"}`                      |
| `502`       | Upstream Mempool.space API error or unreachable| `{"error": "Unable to fetch address data. Please try again."}` |

---

## Special Endpoints

### `GET /health`

Health check. Returns immediately without calling Mempool.space.

```json
{"status": "ok", "service": "qntm-btc-checker"}
```

### `OPTIONS /btc-check`

CORS preflight. Returns `204 No Content` with CORS headers.

---

## Response Headers

| Header                       | Value                              |
|------------------------------|------------------------------------|
| `Content-Type`               | `application/json`                 |
| `Cache-Control`              | `public, max-age=300`              |
| `Access-Control-Allow-Origin`| Configured allowed origin          |
| `Access-Control-Allow-Methods`| `GET, OPTIONS`                    |

Results are cached at the Cloudflare edge for **5 minutes** (300 seconds).
Cloudflare also caches the upstream Mempool.space response for 5 minutes.

---

## Data Source

Address transaction data is fetched from [Mempool.space](https://mempool.space) public API.
Results reflect on-chain data at the time of the request (with up to 5 minutes of caching).

---

## Rate Limits

Running on Cloudflare Workers free tier: **100,000 requests/day**.
No per-IP rate limiting currently enforced.
