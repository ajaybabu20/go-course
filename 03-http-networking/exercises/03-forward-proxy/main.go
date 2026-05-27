package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"time"
)

// Allowlist of hosts the proxy will connect to.
var allowedHosts = map[string]bool{
	"httpbin.org:443":       true,
	"api.anthropic.com:443": true,
	"api.github.com:443":    true,
}

// handleConnect handles HTTPS CONNECT tunneling.
// This is an OPAQUE tunnel — we can't see or modify the encrypted content.
// Module 5 adds MITM to decrypt and inject credentials.
func handleConnect(w http.ResponseWriter, r *http.Request) {
	host := r.Host

	// Check allowlist
	if !allowedHosts[host] {
		log.Printf("DENIED: %s", host)
		http.Error(w, "Host not allowed", http.StatusForbidden)
		return
	}

	log.Printf("CONNECT: %s", host)

	// Connect to the upstream
	upstreamConn, err := net.DialTimeout("tcp", host, 10*time.Second)
	if err != nil {
		http.Error(w, "Failed to connect upstream", http.StatusBadGateway)
		return
	}

	// Hijack the client connection (take over raw TCP)
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Hijacking not supported", http.StatusInternalServerError)
		upstreamConn.Close()
		return
	}

	clientConn, _, err := hijacker.Hijack()
	if err != nil {
		upstreamConn.Close()
		return
	}

	// Tell client the tunnel is established
	clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

	// Bidirectional copy (opaque tunnel)
	go func() {
		io.Copy(upstreamConn, clientConn)
		upstreamConn.Close()
	}()
	io.Copy(clientConn, upstreamConn)
	clientConn.Close()
}

func main() {
	server := &http.Server{
		Addr: ":8080",
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodConnect {
				handleConnect(w, r)
			} else {
				http.Error(w, "Only CONNECT supported", http.StatusMethodNotAllowed)
			}
		}),
	}

	fmt.Println("Forward proxy on :8080")
	fmt.Println("Try: curl -x http://localhost:8080 https://httpbin.org/ip")
	fmt.Printf("Allowed hosts: %v\n", allowedHosts)
	log.Fatal(server.ListenAndServe())
}
