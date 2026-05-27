package main

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

func fetchWithTimeout(url string, timeout time.Duration) (int, error) {
	// Create a context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel() // Always call cancel to release resources

	// Create request with context
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, fmt.Errorf("creating request: %w", err)
	}

	// Execute — will automatically cancel if timeout expires
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		// Check if it was a timeout
		if ctx.Err() == context.DeadlineExceeded {
			return 0, fmt.Errorf("request timed out after %v", timeout)
		}
		return 0, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	return resp.StatusCode, nil
}

func main() {
	urls := []struct {
		url     string
		timeout time.Duration
	}{
		{"https://httpbin.org/delay/1", 5 * time.Second},  // Should succeed
		{"https://httpbin.org/delay/10", 2 * time.Second}, // Should timeout
		{"https://httpbin.org/status/200", 5 * time.Second},
	}

	for _, u := range urls {
		fmt.Printf("Fetching %s (timeout: %v)...\n", u.url, u.timeout)
		status, err := fetchWithTimeout(u.url, u.timeout)
		if err != nil {
			fmt.Printf("  ❌ Error: %v\n\n", err)
		} else {
			fmt.Printf("  ✅ Status: %d\n\n", status)
		}
	}
}
