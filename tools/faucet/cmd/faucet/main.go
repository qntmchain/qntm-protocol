// Command faucet is the QNTM testnet faucet.
//
// Drips 100 QNTM (100_000_000 uqntm) per address per 24 hours.
// No OAuth, no database — pure stdlib, in-memory rate limiting.
// Broadcasts real MsgSend transactions via qntmd tx bank send.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

const (
	dripAmount   = "100000000uqntm" // 100 QNTM
	dripCooldown = 24 * time.Hour
	addrPrefix   = "qntm1"
	addrMinLen   = 39
	addrMaxLen   = 63
)

type rateLimiter struct {
	mu       sync.Mutex
	lastDrip map[string]time.Time
}

func newRateLimiter() *rateLimiter {
	return &rateLimiter{lastDrip: make(map[string]time.Time)}
}

func (r *rateLimiter) allow(address string) (bool, time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	last, seen := r.lastDrip[address]
	if seen && time.Since(last) < dripCooldown {
		return false, last.Add(dripCooldown)
	}
	r.lastDrip[address] = time.Now()
	return true, time.Time{}
}

func validateAddress(addr string) error {
	if !strings.HasPrefix(addr, addrPrefix) {
		return fmt.Errorf("address must start with %q", addrPrefix)
	}
	if len(addr) < addrMinLen || len(addr) > addrMaxLen {
		return fmt.Errorf("address length must be between %d and %d characters", addrMinLen, addrMaxLen)
	}
	return nil
}

// faucetSequence tracks the faucet account's transaction sequence number.
// Incremented after each successful broadcast to avoid sequence mismatches.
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
		log.Printf("sendTokens stderr: %s", string(out))
		// Reset sequence on error (might be out of sync)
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
		log.Printf("sendTokens raw: %s", string(out))
		return "", fmt.Errorf("parse tx result: %w", err)
	}
	if result.Code != 0 {
		return "", fmt.Errorf("tx failed (code %d): %s", result.Code, result.RawLog)
	}

	log.Printf("drip: %s → %s tx=%s seq=%d", amount, address, result.TxHash, seq)
	return result.TxHash, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func main() {
	port := flag.String("port", "8080", "HTTP listen port")
	flag.Parse()

	nodeRPC := getEnv("NODE_RPC", "http://localhost:26657")
	chainID := getEnv("CHAIN_ID", "qntm-testnet-1")

	rl := newRateLimiter()
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/request", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		address := strings.TrimSpace(r.URL.Query().Get("address"))
		if address == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing required query parameter: address"})
			return
		}
		if err := validateAddress(address); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		ok, retryAfter := rl.allow(address)
		if !ok {
			w.Header().Set("Retry-After", fmt.Sprintf("%d", int(time.Until(retryAfter).Seconds())))
			writeJSON(w, http.StatusTooManyRequests, map[string]string{
				"error":       "rate limited: one drip per address per 24 hours",
				"retry_after": retryAfter.UTC().Format(time.RFC3339),
			})
			return
		}
		txHash, err := sendTokens(nodeRPC, chainID, address, dripAmount)
		if err != nil {
			log.Printf("sendTokens error for %s: %v", address, err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to send tokens"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{
			"txHash":  txHash,
			"amount":  dripAmount,
			"address": address,
		})
	})

	addr := ":" + *port
	log.Printf("QNTM Faucet listening on %s (node=%s chain=%s)", addr, nodeRPC, chainID)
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
