# BUNDLE OS-F — Testnet Deployment
**Tasks:** OS-F-1 through OS-F-9 | **Started:** 2026-04-10 | **Started-At:** 2026-04-10T22:00:00
**Status:** in_progress | **Est:** 840min | **Model:** sonnet

## Plan
- [ ] OS-F-1 — Provision 3 Hetzner VPS nodes (Size: S) — REQUIRES HUMAN ACTION
- [ ] OS-F-2 — Write Ansible/shell deploy scripts (Size: M)
- [ ] OS-F-3 — Configure persistent peers and seed nodes (Size: S)
- [ ] OS-F-4 — Deploy 3-node testnet (Size: M) — REQUIRES SERVERS
- [ ] OS-F-5 — Deploy faucet: GitHub OAuth → 100 QNTM/day (Size: M)
- [ ] OS-F-6 — Deploy block explorer (Size: M)
- [ ] OS-F-7 — Write public testnet page (docs/guides/testnet.md) (Size: S)
- [ ] OS-F-8 — 30-day stability soak (Size: L) — REQUIRES RUNNING INFRA
- [ ] OS-F-9 — Write llms.txt and llms-full.txt (Size: S)

## Execution Log

## Files Changed

## Blockers
- OS-F-1: Requires Hetzner account + payment. Cannot provision autonomously.
- OS-F-4: Requires provisioned servers. Blocked on OS-F-1.
- OS-F-8: Requires 30 days of running infrastructure. Time-blocked.

## Decisions
- Deploy scripts use shell (not Ansible) — simpler for a 3-node setup, no Ansible dependency.
- Faucet: Go backend with GitHub OAuth. PostgreSQL for rate limiting. Simple HTTP service.
- Block explorer: BigDipper v2 (open source, Cosmos-compatible, supports custom key types).
- llms.txt: canonical source in docs/llms.txt, deployed to qntmchain.ai/.well-known/.
