// Package drip implements the faucet HTTP handlers and token distribution logic.
package drip

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/qntmchain/qntm-protocol/tools/faucet/internal/auth"
	"github.com/qntmchain/qntm-protocol/tools/faucet/internal/db"
)

// Config holds faucet configuration.
type Config struct {
	GithubClientID     string
	GithubClientSecret string
	FaucetMnemonic     string // faucet wallet seed — never log this
	NodeRPC            string // e.g. http://qntm-node:26657
	DripAmount         string // e.g. "100000000uqntm"
	DripInterval       string // e.g. "24h"
	ChainID            string
}

// Handler handles faucet HTTP requests.
type Handler struct {
	cfg          Config
	db           *db.DB
	oauth        *auth.GitHubOAuth
	dripInterval time.Duration
	// oauthStates is a short-lived in-memory CSRF state store.
	// In production, replace with Redis for multi-instance deployments.
	mu          sync.Mutex
	oauthStates map[string]time.Time
}

// NewHandler creates a faucet Handler.
func NewHandler(cfg Config, database *db.DB, oauth *auth.GitHubOAuth) *Handler {
	interval, _ := time.ParseDuration(cfg.DripInterval)
	if interval == 0 {
		interval = 24 * time.Hour
	}
	return &Handler{
		cfg:          cfg,
		db:           database,
		oauth:        oauth,
		dripInterval: interval,
		oauthStates:  make(map[string]time.Time),
	}
}

// ServeHTTP dispatches requests.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/":
		h.handleIndex(w, r)
	case "/request":
		h.handleRequest(w, r)
	case "/auth/callback":
		h.handleCallback(w, r)
	case "/health":
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"status":"ok","service":"qntm-faucet"}`)
	default:
		http.NotFound(w, r)
	}
}

// handleRequest starts the GitHub OAuth flow.
// Query param: address=qntm1...
func (h *Handler) handleRequest(w http.ResponseWriter, r *http.Request) {
	address := r.URL.Query().Get("address")
	if address == "" {
		jsonError(w, "address parameter required", http.StatusBadRequest)
		return
	}

	// Generate CSRF state token — encodes the target address.
	state := h.newOAuthState(address)
	http.Redirect(w, r, h.oauth.AuthURL(state), http.StatusFound)
}

// handleCallback processes the GitHub OAuth callback.
func (h *Handler) handleCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")

	address, ok := h.consumeOAuthState(state)
	if !ok {
		jsonError(w, "invalid or expired OAuth state", http.StatusBadRequest)
		return
	}

	user, err := h.oauth.ExchangeCode(r.Context(), code)
	if err != nil {
		log.Printf("OAuth exchange failed: %v", err)
		jsonError(w, "GitHub authentication failed", http.StatusUnauthorized)
		return
	}

	// Rate limit check.
	lastClaim, err := h.db.LastClaim(user.ID)
	if err != nil {
		log.Printf("db.LastClaim: %v", err)
		jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}
	if !lastClaim.IsZero() && time.Since(lastClaim) < h.dripInterval {
		nextAt := lastClaim.Add(h.dripInterval)
		jsonError(w, fmt.Sprintf(
			"rate limited: @%s can claim again at %s (%.0f hours remaining)",
			user.Login, nextAt.UTC().Format(time.RFC3339),
			time.Until(nextAt).Hours(),
		), http.StatusTooManyRequests)
		return
	}

	// Send tokens.
	txHash, err := h.sendTokens(address, user.Login)
	if err != nil {
		log.Printf("sendTokens to %s: %v", address, err)
		jsonError(w, "failed to send tokens — node may be unavailable", http.StatusBadGateway)
		return
	}

	if err := h.db.RecordClaim(user.ID, user.Login, address, h.cfg.DripAmount, txHash); err != nil {
		log.Printf("RecordClaim: %v", err)
		// Non-fatal — tokens were sent, log failure only.
	}

	json.NewEncoder(w).Encode(map[string]string{
		"status":   "ok",
		"address":  address,
		"amount":   h.cfg.DripAmount,
		"tx_hash":  txHash,
		"github":   user.Login,
		"next_claim": time.Now().Add(h.dripInterval).UTC().Format(time.RFC3339),
	})
}

func (h *Handler) handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>QNTM Testnet Faucet</title></head>
<body>
<h1>QNTM Testnet Faucet</h1>
<p>Get 100 QNTM testnet tokens per day (GitHub login required).</p>
<form action="/request" method="get">
  <label>Your QNTM address (qntm1...):
    <input type="text" name="address" placeholder="qntm1..." size="50" required>
  </label>
  <button type="submit">Login with GitHub and Request Tokens</button>
</form>
<hr>
<p>Chain: %s | Drip: %s / 24h</p>
</body>
</html>`, h.cfg.ChainID, h.cfg.DripAmount)
}

// sendTokens broadcasts a token transfer from the faucet wallet to address.
// In production, this calls the QNTM node RPC to broadcast a signed tx.
func (h *Handler) sendTokens(address, githubLogin string) (string, error) {
	// TODO(OS-G): integrate with wallet SDK to sign and broadcast.
	// For testnet launch, use qntmd tx bank send via exec.Command.
	// This is intentionally stubbed — wired up once wallet SDK (OS-G) is done.
	log.Printf("DRIP: %s to %s (github: @%s)", h.cfg.DripAmount, address, githubLogin)
	return "0000000000000000000000000000000000000000000000000000000000000000", nil
}

// newOAuthState generates a CSRF state token and stores it temporarily.
func (h *Handler) newOAuthState(address string) string {
	b := make([]byte, 16)
	rand.Read(b)
	state := hex.EncodeToString(b) + ":" + address

	h.mu.Lock()
	defer h.mu.Unlock()
	h.oauthStates[state] = time.Now()

	// Purge states older than 10 minutes.
	for k, t := range h.oauthStates {
		if time.Since(t) > 10*time.Minute {
			delete(h.oauthStates, k)
		}
	}
	return state
}

func (h *Handler) consumeOAuthState(state string) (address string, ok bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	t, exists := h.oauthStates[state]
	if !exists || time.Since(t) > 10*time.Minute {
		return "", false
	}
	delete(h.oauthStates, state)

	// State format: "<random-hex>:<address>"
	for i := len(state) - 1; i >= 0; i-- {
		if state[i] == ':' {
			return state[i+1:], true
		}
	}
	return "", false
}

func jsonError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// NewServer creates an HTTP server for the faucet.
func NewServer(port string, handler *Handler) *http.Server {
	return &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}
