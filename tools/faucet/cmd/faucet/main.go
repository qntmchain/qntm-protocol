// Command faucet is the QNTM testnet faucet.
//
// Drips 100 QNTM (100_000_000 uqntm) per address per 24 hours.
// No OAuth, no database — rate limit state is persisted to disk so restarts
// do not reset limits.
// Broadcasts real MsgSend transactions via qntmd tx bank send.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

const (
	dripAmount   = "100000000uqntm" // 100 QNTM
	dripCooldown = 24 * time.Hour
	addrPrefix   = "qntm"
	addrMinLen   = 39
	addrMaxLen   = 63

	// bech32Charset is the standard bech32 character set.
	bech32Charset = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"

	// allowedOrigin is the only origin permitted to call the faucet API.
	allowedOrigin = "https://qntmchain.ai"
)

// ── Rate limiter (disk-backed) ────────────────────────────────────────────────

type rateLimiter struct {
	mu       sync.Mutex
	file     string
	lastDrip map[string]time.Time
}

func newRateLimiter(file string) *rateLimiter {
	rl := &rateLimiter{
		file:     file,
		lastDrip: make(map[string]time.Time),
	}
	rl.load()
	return rl
}

// load reads persisted state from disk; silent on missing file.
func (r *rateLimiter) load() {
	data, err := os.ReadFile(r.file)
	if err != nil {
		return // first start or file removed — start fresh
	}
	var raw map[string]int64
	if err := json.Unmarshal(data, &raw); err != nil {
		log.Printf("rate-limiter: could not parse %s: %v — starting fresh", r.file, err)
		return
	}
	for addr, ts := range raw {
		r.lastDrip[addr] = time.Unix(ts, 0)
	}
	log.Printf("rate-limiter: loaded %d entries from %s", len(r.lastDrip), r.file)
}

// save persists rate-limit state atomically (write tmp, rename).
// Must be called with r.mu held.
func (r *rateLimiter) save() {
	raw := make(map[string]int64, len(r.lastDrip))
	for addr, t := range r.lastDrip {
		raw[addr] = t.Unix()
	}
	data, err := json.Marshal(raw)
	if err != nil {
		log.Printf("rate-limiter: marshal error: %v", err)
		return
	}
	tmp := r.file + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		log.Printf("rate-limiter: write error: %v", err)
		return
	}
	if err := os.Rename(tmp, r.file); err != nil {
		log.Printf("rate-limiter: rename error: %v", err)
	}
}

func (r *rateLimiter) allow(address string) (bool, time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	last, seen := r.lastDrip[address]
	if seen && time.Since(last) < dripCooldown {
		return false, last.Add(dripCooldown)
	}
	r.lastDrip[address] = time.Now()
	r.save()
	return true, time.Time{}
}

// ── Address validation ────────────────────────────────────────────────────────

// validateAddress checks that addr is a structurally valid QNTM bech32 address.
// It validates the bech32 checksum — not just prefix and length.
func validateAddress(addr string) error {
	if len(addr) < addrMinLen || len(addr) > addrMaxLen {
		return fmt.Errorf("address length must be between %d and %d characters", addrMinLen, addrMaxLen)
	}
	lower := strings.ToLower(addr)
	sep := strings.LastIndex(lower, "1")
	if sep < 1 || sep+7 > len(lower) {
		return fmt.Errorf("invalid bech32: missing separator")
	}
	hrp := lower[:sep]
	if hrp != addrPrefix {
		return fmt.Errorf("address must use HRP %q, got %q", addrPrefix, hrp)
	}
	// Decode and verify checksum
	decoded := make([]int, 0, len(lower)-sep-1)
	for _, c := range lower[sep+1:] {
		d := strings.IndexRune(bech32Charset, c)
		if d < 0 {
			return fmt.Errorf("invalid bech32 character: %q", c)
		}
		decoded = append(decoded, d)
	}
	if !bech32VerifyChecksum(hrp, decoded) {
		return fmt.Errorf("invalid bech32 checksum")
	}
	return nil
}

func bech32VerifyChecksum(hrp string, data []int) bool {
	return bech32Polymod(bech32HRPExpand(hrp), data) == 1
}

func bech32HRPExpand(hrp string) []int {
	out := make([]int, 0, len(hrp)*2+1)
	for _, c := range hrp {
		out = append(out, int(c)>>5)
	}
	out = append(out, 0)
	for _, c := range hrp {
		out = append(out, int(c)&31)
	}
	return out
}

func bech32Polymod(hrpExpanded, data []int) int {
	gen := []int{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3}
	chk := 1
	for _, v := range append(hrpExpanded, data...) {
		b := chk >> 25
		chk = ((chk & 0x1ffffff) << 5) ^ v
		for i, g := range gen {
			if (b>>i)&1 == 1 {
				chk ^= g
			}
		}
	}
	return chk
}

// ── NODE_RPC validation ───────────────────────────────────────────────────────

func validateNodeRPC(rpc string) error {
	u, err := url.Parse(rpc)
	if err != nil {
		return fmt.Errorf("NODE_RPC is not a valid URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("NODE_RPC scheme must be http or https, got %q", u.Scheme)
	}
	if u.Host == "" {
		return fmt.Errorf("NODE_RPC missing host")
	}
	return nil
}

// ── Faucet transaction ────────────────────────────────────────────────────────

// faucetSequence tracks the faucet account's transaction sequence number.
var (
	faucetSeqMu sync.Mutex
	faucetSeq   uint64
)

func sendTokens(nodeRPC, chainID, address, amount string) (string, error) {
	home := getEnv("QNTMD_HOME", "/home/qntm/.qntmd")
	fromKey := getEnv("FAUCET_KEY", "faucet-key")
	accNum := getEnv("FAUCET_ACCOUNT_NUMBER", "1")

	faucetSeqMu.Lock()
	seq := faucetSeq
	faucetSeq++
	faucetSeqMu.Unlock()

	// nodeRPC and address are validated before reaching here; safe to pass as args.
	cmd := exec.Command("qntmd", "tx", "send",
		fromKey, address, amount,
		"--chain-id", chainID,
		"--node", nodeRPC,
		"--keyring-backend", "test",
		"--home", home,
		"--output", "json",
		"--fees", "1000uqntm",
		"--gas", "200000",
		"--offline",
		"--account-number", accNum,
		"--sequence", fmt.Sprintf("%d", seq),
		"-y",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("sendTokens error: addr=%s seq=%d stderr=%s", address, seq, string(out))
		faucetSeqMu.Lock()
		faucetSeq = seq
		faucetSeqMu.Unlock()
		return "", fmt.Errorf("tx broadcast failed: %w", err)
	}

	var result struct {
		TxHash string `json:"txhash"`
		Code   int    `json:"code"`
		RawLog string `json:"raw_log"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		log.Printf("sendTokens parse error: addr=%s raw=%s", address, string(out))
		return "", fmt.Errorf("parse tx result: %w", err)
	}
	if result.Code != 0 {
		return "", fmt.Errorf("tx failed (code %d): %s", result.Code, result.RawLog)
	}

	log.Printf("drip: amount=%s addr=%s tx=%s seq=%d", amount, address, result.TxHash, seq)
	return result.TxHash, nil
}

// ── HTTP helpers ──────────────────────────────────────────────────────────────

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// setCORSHeaders sets permissive CORS for the faucet — only the configured origin
// is allowed. Called on every response including errors.
func setCORSHeaders(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin == allowedOrigin {
		w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
	}
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Max-Age", "86400")
	w.Header().Set("X-Content-Type-Options", "nosniff")
}

// ── Main ──────────────────────────────────────────────────────────────────────

func main() {
	port := flag.String("port", "8080", "HTTP listen port")
	flag.Parse()

	portNum := 0
	if _, err := fmt.Sscanf(*port, "%d", &portNum); err != nil || portNum < 1 || portNum > 65535 {
		log.Fatalf("invalid port: %q", *port)
	}

	nodeRPC := getEnv("NODE_RPC", "http://localhost:26657")
	if err := validateNodeRPC(nodeRPC); err != nil {
		log.Fatalf("NODE_RPC validation failed: %v", err)
	}
	chainID := getEnv("CHAIN_ID", "qntm-testnet-1")
	rlFile := getEnv("RATE_LIMIT_FILE", "/tmp/qntm-faucet-rl.json")

	rl := newRateLimiter(rlFile)
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		setCORSHeaders(w, r)
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/request", func(w http.ResponseWriter, r *http.Request) {
		setCORSHeaders(w, r)

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodGet {
			log.Printf("request: method_not_allowed method=%s remote=%s", r.Method, r.RemoteAddr)
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}

		address := strings.TrimSpace(r.URL.Query().Get("address"))
		if address == "" {
			log.Printf("request: missing_address remote=%s", r.RemoteAddr)
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing required query parameter: address"})
			return
		}
		if err := validateAddress(address); err != nil {
			log.Printf("request: invalid_address addr=%s remote=%s err=%v", address, r.RemoteAddr, err)
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}

		ok, retryAfter := rl.allow(address)
		if !ok {
			remaining := int(time.Until(retryAfter).Seconds())
			w.Header().Set("Retry-After", fmt.Sprintf("%d", remaining))
			log.Printf("request: rate_limited addr=%s retry_in=%ds", address, remaining)
			writeJSON(w, http.StatusTooManyRequests, map[string]string{
				"error":       "rate limited: one drip per address per 24 hours",
				"retry_after": retryAfter.UTC().Format(time.RFC3339),
			})
			return
		}

		txHash, err := sendTokens(nodeRPC, chainID, address, dripAmount)
		if err != nil {
			log.Printf("request: send_failed addr=%s err=%v", address, err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to send tokens"})
			return
		}

		log.Printf("request: success addr=%s tx=%s", address, txHash)
		writeJSON(w, http.StatusOK, map[string]string{
			"txHash":  txHash,
			"amount":  dripAmount,
			"address": address,
		})
	})

	addr := ":" + *port
	log.Printf("QNTM Faucet listening on %s (node=%s chain=%s rl_file=%s)", addr, nodeRPC, chainID, rlFile)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
