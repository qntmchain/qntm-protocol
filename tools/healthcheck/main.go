// Command healthcheck is a minimal static HTTP health probe for distroless containers.
//
// Usage:
//
//	healthcheck <url>
//
// Exits 0 if the URL returns HTTP 200, 1 otherwise.
// Built with CGO_ENABLED=0 so it runs in distroless/static with no dependencies.
package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	url := "http://localhost:8080/health"
	if len(os.Args) > 1 {
		url = os.Args[1]
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url) //nolint:noctx
	if err != nil {
		fmt.Fprintf(os.Stderr, "unhealthy: %v\n", err)
		os.Exit(1)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "unhealthy: HTTP %d\n", resp.StatusCode)
		os.Exit(1)
	}
}
