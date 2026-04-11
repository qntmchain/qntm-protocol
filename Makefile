.PHONY: all build test lint clean \
        build-node build-crypto build-consensus build-wallet-go build-btc-checker-api \
        test-node test-crypto test-consensus test-wallet-go test-wallet-ts test-btc-checker \
        lint-go lint-ts

# ── Default ───────────────────────────────────────────────────────────────────

all: lint build test

# ── Build ─────────────────────────────────────────────────────────────────────

build: build-node build-crypto build-consensus build-wallet-go build-btc-checker-api
	@echo "Build complete."

build-node:
	@echo "==> Building node (qntmd)..."
	cd node && go build ./cmd/qntmd

build-crypto:
	@echo "==> Building crypto..."
	cd crypto && go build ./...

build-consensus:
	@echo "==> Building consensus..."
	cd consensus && go build ./...

build-wallet-go:
	@echo "==> Building wallet/go..."
	cd wallet/go && go build ./...

build-btc-checker-api:
	@echo "==> Building btc-checker TypeScript..."
	cd tools/btc-checker && npm ci --prefer-offline && npm run build

# ── Test ──────────────────────────────────────────────────────────────────────

test: test-node test-crypto test-consensus test-wallet-go test-wallet-ts test-btc-checker
	@echo "All tests complete."

test-node:
	@echo "==> Testing node..."
	cd node && go test -race ./...

test-crypto:
	@echo "==> Testing crypto..."
	cd crypto && go test -race ./...

test-consensus:
	@echo "==> Testing consensus..."
	cd consensus && go test -race ./...

test-wallet-go:
	@echo "==> Testing wallet/go..."
	cd wallet/go && go test -race ./...

test-wallet-ts:
	@echo "==> Testing wallet/typescript..."
	cd wallet/typescript && npm ci --prefer-offline && npm test

test-btc-checker:
	@echo "==> Testing btc-checker..."
	cd tools/btc-checker && npm ci --prefer-offline && npm test

# ── Lint ──────────────────────────────────────────────────────────────────────

lint: lint-go lint-ts
	@echo "Lint complete."

lint-go:
	@echo "==> Linting Go (vet + staticcheck)..."
	cd node      && go vet ./...
	cd crypto    && go vet ./...
	cd consensus && go vet ./...
	cd wallet/go && go vet ./...
	@# staticcheck is optional but preferred — skip if not installed
	@command -v staticcheck >/dev/null 2>&1 && \
	  (cd node && staticcheck ./...) && \
	  (cd crypto && staticcheck ./...) && \
	  (cd consensus && staticcheck ./...) && \
	  (cd wallet/go && staticcheck ./...) || \
	  echo "  staticcheck not installed — skipping"

lint-ts:
	@echo "==> Linting TypeScript (tsc --noEmit)..."
	cd tools/btc-checker && npx tsc --noEmit
	@test -f wallet/typescript/package.json && \
	  (cd wallet/typescript && npx tsc --noEmit) || true

# ── Clean ─────────────────────────────────────────────────────────────────────

clean:
	@echo "==> Cleaning build artifacts..."
	rm -f node/qntmd node/cmd/qntmd/qntmd
	cd tools/btc-checker && rm -rf dist .wrangler node_modules/.cache
	cd wallet/typescript && rm -rf dist node_modules/.cache 2>/dev/null || true
	find . -name '*.test' -o -name 'coverage.out' | xargs rm -f 2>/dev/null || true
	@echo "Clean complete."
