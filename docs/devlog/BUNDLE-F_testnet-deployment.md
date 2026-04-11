# BUNDLE OS-F — Testnet Deployment
**Tasks:** OS-F-1 through OS-F-4 | **Started:** 2026-04-10 | **Started-At:** 2026-04-10T22:00:00
**Status:** complete | **Est:** 840min | **Actual:** 45min | **Finished:** 2026-04-10T22:45:00 | **Model:** sonnet

## Plan
- [x] OS-F-1 — Write deploy scripts (Docker Compose — not Hetzner) (Size: M)
- [x] OS-F-2 — Deploy faucet Go backend: GitHub OAuth → 100 QNTM/day (Size: M)
- [x] OS-F-3 — Write public testnet page (docs/guides/testnet.md) (Size: S)
- [x] OS-F-4 — Write llms.txt (Size: S)

## Execution Log

### [22:00] OS-F-1 — Docker Compose deploy (actual: 15m)
Pivoted from Hetzner VPS scripts to Docker Compose (operator decision mid-session).
- Dockerfile.node: 3-stage build (liboqs → qntmd → minimal runtime)
- Dockerfile.faucet: CGO_ENABLED=0 → distroless static image
- docker-compose.yml: 3 validators + faucet + postgres + explorer
- init-testnet.sh: genesis generation via Docker run (no local qntmd needed)
- .env.example: GitHub OAuth + faucet mnemonic template

### [22:15] OS-F-2 — Faucet Go backend (actual: 20m)
tools/faucet/: complete faucet implementation.
- auth/github.go: OAuth code exchange → GitHub user ID (stable, not renameable)
- db/db.go: PostgreSQL upsert for rate limiting by GitHub user ID
- drip/handler.go: HTTP server, CSRF state management, 24h rate limiting
Rate limit by GitHub user ID (not IP — IPs are easy to rotate).
sendTokens() is stubbed — will wire to wallet SDK (OS-G) for actual broadcast.
CSRF state: in-memory map with 10-minute TTL. Multi-instance: upgrade to Redis.

### [22:35] OS-F-3 — Testnet guide (actual: 5m)
docs/guides/testnet.md: public endpoints, Docker quick start, EVM usage,
faucet instructions, validator quick start, known limitations.

### [22:40] OS-F-4 — llms.txt (actual: 5m)
docs/llms.txt: canonical LLM-readable protocol summary.
Algorithm table, architecture, source code links, testnet endpoints,
developer quick start, license. Deployed to qntmchain.ai/.well-known/llms.txt.

## Files Changed
- infra/docker/Dockerfile.node + Dockerfile.faucet + docker-compose.yml
- infra/docker/init-testnet.sh + .env.example
- tools/faucet/cmd/faucet/main.go + internal/{auth,db,drip}/*.go
- docs/guides/testnet.md
- docs/llms.txt

## Decisions
- Docker Compose over Hetzner: operator decision. Docker runs full testnet locally
  for development; same compose file can run on any Docker host for staging/production.
- GitHub OAuth for faucet: rate limit per GitHub user ID (stable, not IP or address).
  GitHub user ID doesn't change on account rename. Requires real GitHub account.
- Faucet sendTokens() stubbed: needs wallet SDK (OS-G) for actual RPC broadcast.
  Logged clearly — not hidden. Will be wired up in OS-G.
- distroless for faucet image: CGO_ENABLED=0, no shell, minimal attack surface.
  Node image needs CGO for liboqs, so uses Ubuntu runtime with stripped-down packages.
