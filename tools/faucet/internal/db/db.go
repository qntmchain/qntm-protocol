// Package db manages the faucet's rate-limiting state.
// One row per GitHub user ID — tracks last claim time.
package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

// DB wraps a PostgreSQL connection for faucet rate limiting.
type DB struct {
	conn *sql.DB
}

// Open opens a PostgreSQL connection.
func Open(dsn string) (*DB, error) {
	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("db: open: %w", err)
	}
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("db: ping: %w", err)
	}
	return &DB{conn: conn}, nil
}

// Close closes the database connection.
func (d *DB) Close() error { return d.conn.Close() }

// Migrate creates the faucet tables if they don't exist.
func (d *DB) Migrate() error {
	_, err := d.conn.Exec(`
		CREATE TABLE IF NOT EXISTS claims (
			github_id    BIGINT      PRIMARY KEY,
			github_login TEXT        NOT NULL,
			address      TEXT        NOT NULL,
			amount       TEXT        NOT NULL,
			tx_hash      TEXT,
			claimed_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS claims_claimed_at ON claims(claimed_at);
	`)
	return err
}

// LastClaim returns the last claim time for a GitHub user, or zero if none.
func (d *DB) LastClaim(githubID int64) (time.Time, error) {
	var t time.Time
	err := d.conn.QueryRow(
		`SELECT claimed_at FROM claims WHERE github_id = $1`, githubID,
	).Scan(&t)
	if err == sql.ErrNoRows {
		return time.Time{}, nil
	}
	return t, err
}

// RecordClaim upserts a claim record for a GitHub user.
func (d *DB) RecordClaim(githubID int64, login, address, amount, txHash string) error {
	_, err := d.conn.Exec(`
		INSERT INTO claims (github_id, github_login, address, amount, tx_hash, claimed_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		ON CONFLICT (github_id) DO UPDATE
		  SET github_login = $2, address = $3, amount = $4, tx_hash = $5, claimed_at = NOW()
	`, githubID, login, address, amount, txHash)
	return err
}
