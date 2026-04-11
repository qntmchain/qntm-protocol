# BUNDLE OS-B — BTC Quantum Safety Checker (Remaining)
**Tasks:** OS-B-2, OS-B-4, OS-B-5 | **Started:** 2026-04-10 | **Started-At:** 2026-04-10T17:32:59
**Status:** complete | **Est:** 75min | **Actual:** 20min | **Finished:** 2026-04-10T17:50:00 | **Model:** sonnet

## Plan
- [x] OS-B-2 — Unit tests for worker: all address types, risk levels, error paths (Size: M)
- [x] OS-B-4 — API documentation: endpoint spec, request/response, risk level definitions (Size: S)
- [x] OS-B-5 — README for tools/btc-checker: what it does, deploy, API usage (Size: S)

## Execution Log

### [17:41] OS-B-2 — Unit tests (actual: 10m)
Added vitest (v1.6.0) to devDependencies + vitest.config.ts. 19 tests across:
all address types (P2PKH unused/reused, P2SH, P2WPKH, P2TR), all risk levels, error paths
(missing param, invalid format, Mempool 404/5xx, network error), CORS preflight, health
check, method-not-allowed, response shape validation. All 19 pass. vi.stubGlobal('fetch')
used to mock Mempool.space calls.

### [17:48] OS-B-4 — API docs (actual: 4m)
docs/api.md: endpoint spec, all request/response fields with types, risk level table with
scores, error code table, CORS headers, 5-min caching behavior, rate limits.

### [17:50] OS-B-5 — README (actual: 6m)
README.md: risk model overview, quick API example, npm install/dev/test/deploy instructions,
wrangler.toml env vars, architecture diagram, MIT license note.

## Files Changed
- tools/btc-checker/package.json (added vitest, build/test scripts)
- tools/btc-checker/package-lock.json
- tools/btc-checker/vitest.config.ts (new)
- tools/btc-checker/src/worker.test.ts (new — 19 tests)
- tools/btc-checker/docs/api.md (new)
- tools/btc-checker/README.md (new)

## Blockers — (none)

## Decisions
- Used vitest over jest — native TypeScript support, no transform config, faster. No @cloudflare/vitest-pool-workers needed since tests run against the handler function directly in Node (not Workers runtime).
- Test address samples are well-known public addresses (Satoshi genesis block address) — clearly test vectors, not wallet credentials.
- P2PK detection: not implemented in the worker's detectAddressType() (P2PK outputs don't have a distinguishable address format from P2PKH at the address level). Tests cover all detectable types; P2PK is in the risk CONFIG but not reachable via normal flow.
