// Command faucet is the QNTM testnet faucet.
//
// Drips 100 QNTM (100,000,000 uqntm) per GitHub account per day.
// Authenticates via GitHub OAuth. Rate-limits by GitHub user ID (not IP).
//
// Usage:
//
//	GITHUB_CLIENT_ID=... GITHUB_CLIENT_SECRET=... \
//	  FAUCET_MNEMONIC="..." \
//	  NODE_RPC=http://testnet.qntmchain.ai:26657 \
//	  faucet --port 8080
package main

import (
	"flag"
	"log"
	"os"

	"github.com/qntmchain/qntm-protocol/tools/faucet/internal/auth"
	"github.com/qntmchain/qntm-protocol/tools/faucet/internal/db"
	"github.com/qntmchain/qntm-protocol/tools/faucet/internal/drip"
)

func main() {
	port := flag.String("port", "8080", "HTTP listen port")
	flag.Parse()

	cfg := drip.Config{
		GithubClientID:     requireEnv("GITHUB_CLIENT_ID"),
		GithubClientSecret: requireEnv("GITHUB_CLIENT_SECRET"),
		FaucetMnemonic:     requireEnv("FAUCET_MNEMONIC"),
		NodeRPC:            getEnv("NODE_RPC", "http://localhost:26657"),
		DripAmount:         "100000000uqntm", // 100 QNTM
		DripInterval:       "24h",
		ChainID:            getEnv("CHAIN_ID", "qntm-testnet-1"),
	}

	database, err := db.Open(getEnv("DATABASE_URL", "postgres://faucet:faucet@localhost/faucet"))
	if err != nil {
		log.Fatalf("db.Open: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		log.Fatalf("db.Migrate: %v", err)
	}

	oauthHandler := auth.NewGitHubOAuth(cfg.GithubClientID, cfg.GithubClientSecret)
	dripHandler := drip.NewHandler(cfg, database, oauthHandler)

	server := drip.NewServer(*port, dripHandler)
	log.Printf("QNTM Faucet listening on :%s", *port)
	log.Printf("Drip amount: %s per GitHub account per %s", cfg.DripAmount, cfg.DripInterval)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func requireEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("required environment variable %s is not set", key)
	}
	return v
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
