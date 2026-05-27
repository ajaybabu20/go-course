package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Simulate checking if a host is reachable (like DNS resolution)
func checkHost(host string) (string, time.Duration) {
	// Simulate network latency
	latency := time.Duration(rand.Intn(500)) * time.Millisecond
	time.Sleep(latency)
	return host, latency
}

func main() {
	hosts := []string{
		"api.anthropic.com",
		"api.openai.com",
		"api.github.com",
		"bedrock-runtime.amazonaws.com",
		"registry.npmjs.org",
	}

	fmt.Println("Checking hosts concurrently...\n")
	start := time.Now()

	// Method 1: WaitGroup + Mutex (collect results)
	var mu sync.Mutex
	var wg sync.WaitGroup
	results := make(map[string]time.Duration)

	for _, host := range hosts {
		wg.Add(1)
		go func(h string) {
			defer wg.Done()
			_, latency := checkHost(h)
			mu.Lock()
			results[h] = latency
			mu.Unlock()
		}(host)
	}

	wg.Wait()

	fmt.Printf("All %d hosts checked in %v (concurrent)\n\n", len(hosts), time.Since(start))
	for host, latency := range results {
		fmt.Printf("  %-40s %v\n", host, latency)
	}

	// Method 2: Channels (preferred Go idiom)
	fmt.Println("\n--- Now with channels ---\n")
	start = time.Now()

	type Result struct {
		Host    string
		Latency time.Duration
	}

	ch := make(chan Result, len(hosts))

	for _, host := range hosts {
		go func(h string) {
			_, latency := checkHost(h)
			ch <- Result{Host: h, Latency: latency}
		}(host)
	}

	// Collect all results
	for i := 0; i < len(hosts); i++ {
		res := <-ch
		fmt.Printf("  %-40s %v\n", res.Host, res.Latency)
	}

	fmt.Printf("\nDone in %v\n", time.Since(start))
}
