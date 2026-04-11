# BUNDLE OS-A — Repository Bootstrap (Remaining)
**Tasks:** OS-A-10, OS-A-11, OS-A-12, OS-A-13, OS-A-14, OS-A-15, OS-A-16 | **Started:** 2026-04-10 | **Started-At:** 2026-04-10T17:32:59
**Status:** complete | **Est:** 105min | **Actual:** 25min | **Finished:** 2026-04-10T17:45:00 | **Model:** sonnet

## Plan
- [x] OS-A-10 — Add .gitignore (binaries, node_modules, build artifacts, secrets) (Size: XS)
- [x] OS-A-11 — Add .editorconfig (tabs for Go, 2-space for TypeScript/JSON) (Size: XS)
- [x] OS-A-12 — Add Makefile: build/test/lint targets for all components (Size: S)
- [x] OS-A-13 — GitHub Actions CI: build + test + lint on every PR (Go + TypeScript) (Size: M)
- [x] OS-A-14 — gitleaks GitHub Action: block secrets from git (Size: S)
- [x] OS-A-15 — CODEOWNERS: security/ and crypto/ require operator review (Size: XS)
- [x] OS-A-16 — Branch protection config (signed commits, no force push, no direct push) (Size: XS)

## Execution Log

### [17:33] OS-A-10 — .gitignore (actual: 3m)
Covers Go binaries (qntmd, *.test), node_modules, TypeScript dist/, wrangler build output, secrets (*.pem, *.key, priv_validator_key.json, wallet seeds). Explicitly keeps go.sum and package-lock.json committed (provenance requirement).

### [17:35] OS-A-11 — .editorconfig (actual: 2m)
Tabs for Go and Makefile (gofmt standard). 2-space indent for TypeScript/JSON/YAML. 4-space for Solidity. Trailing whitespace trim except Markdown.

### [17:37] OS-A-12 — Makefile (actual: 5m)
Full build/test/lint/clean targets for all 5 components. lint-go skips staticcheck gracefully if not installed. Wallet TypeScript skips cleanly if not yet initialized.

### [17:40] OS-A-13 — GitHub Actions CI (actual: 6m)
Separate jobs for each Go component (node, crypto, consensus, wallet/go) and TypeScript components (btc-checker, wallet/typescript). wallet/typescript job has graceful skip if package.json not yet present — CI won't fail on not-yet-built components.

### [17:42] OS-A-14 — gitleaks secret scan (actual: 2m)
fetch-depth: 0 to scan full git history on every PR. Scans all commits in the PR range, not just HEAD.

### [17:43] OS-A-15 — CODEOWNERS (actual: 2m)
security/ and crypto/ and consensus/ all require @qntmchain/security + @qntmchain/core. CI/.github requires @qntmchain/core only.

### [17:44] OS-A-16 — Branch protection (actual: 3m)
Implemented as a shell script (.github/branch-protection.sh) using gh CLI — branch protection is a GitHub API setting, not a file. Script applies signed commits requirement, no force push, 1 required reviewer, CODEOWNERS enforcement, all CI checks required.

## Files Changed
- .gitignore
- .editorconfig
- Makefile
- .github/workflows/ci.yml
- .github/workflows/gitleaks.yml
- .github/CODEOWNERS
- .github/branch-protection.sh

## Blockers — (none)

## Decisions
- Branch protection as shell script (not YAML file) because GitHub branch protection is API-only; the script is idempotent and reproducible.
- wallet/typescript CI job has graceful skip — CI must not fail on components not yet initialized. This was the right call since wallet/typescript is OS-G territory.
- staticcheck in Makefile is optional (command -v check) — not installed in CI base image, but developers with it get extra lint coverage.
