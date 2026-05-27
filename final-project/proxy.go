package main

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type Proxy struct {
	config    *Config
	rules     map[string]Rule
	secrets   map[string]string
	caCert    *x509.Certificate
	caKey     *ecdsa.PrivateKey
	certCache sync.Map
	client    *http.Client
}

func NewProxy(cfg *Config) (*Proxy, error) {
	p := &Proxy{
		config:  cfg,
		rules:   make(map[string]Rule),
		secrets: make(map[string]string),
	}

	// Build rules map
	for _, rule := range cfg.Rules {
		p.rules[rule.Host] = rule
		// Load secret from environment
		if rule.SecretEnv != "" {
			val := os.Getenv(rule.SecretEnv)
			if val == "" {
				slog.Warn("secret env not set", "env", rule.SecretEnv, "host", rule.Host)
			}
			p.secrets[rule.SecretEnv] = val
		}
	}

	// Generate CA
	if err := p.generateCA(); err != nil {
		return nil, fmt.Errorf("generating CA: %w", err)
	}

	// HTTP client for upstream requests
	p.client = &http.Client{
		Timeout: 120 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	return p, nil
}

func (p *Proxy) generateCA() error {
	var err error
	p.caKey, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}

	template := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "Paperclip Egress Proxy CA"},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(10 * 365 * 24 * time.Hour),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
	}

	caBytes, err := x509.CreateCertificate(rand.Reader, template, template, &p.caKey.PublicKey, p.caKey)
	if err != nil {
		return err
	}

	p.caCert, err = x509.ParseCertificate(caBytes)
	return err
}

func (p *Proxy) forgeCert(hostname string) (*tls.Certificate, error) {
	// Check cache
	if cached, ok := p.certCache.Load(hostname); ok {
		return cached.(*tls.Certificate), nil
	}

	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}

	template := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: hostname},
		DNSNames:     []string{hostname},
		NotBefore:    time.Now(),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}

	leafBytes, err := x509.CreateCertificate(rand.Reader, template, p.caCert, &leafKey.PublicKey, p.caKey)
	if err != nil {
		return nil, err
	}

	cert := &tls.Certificate{
		Certificate: [][]byte{leafBytes},
		PrivateKey:  leafKey,
	}

	p.certCache.Store(hostname, cert)
	return cert, nil
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		p.handleConnect(w, r)
	} else {
		http.Error(w, "Only CONNECT method supported", http.StatusMethodNotAllowed)
	}
}

func (p *Proxy) handleConnect(w http.ResponseWriter, r *http.Request) {
	hostname := strings.Split(r.Host, ":")[0]

	// Check allowlist
	rule, allowed := p.rules[hostname]
	if !allowed {
		if p.config.DefaultPolicy == "deny" {
			slog.Warn("blocked: host not in allowlist", "host", hostname)
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
	}

	// DNS resolution + private IP check
	if p.config.BlockPrivateIPs {
		ips, err := net.LookupIP(hostname)
		if err != nil {
			http.Error(w, "DNS resolution failed", http.StatusBadGateway)
			return
		}
		for _, ip := range ips {
			if isPrivateIP(ip) {
				slog.Warn("blocked: private IP", "host", hostname, "ip", ip)
				http.Error(w, "Forbidden: private IP", http.StatusForbidden)
				return
			}
		}
	}

	// Passthrough mode: tunnel without MITM
	if rule.AuthType == AuthTypePassthrough {
		p.handleTunnel(w, r)
		return
	}

	// MITM mode: decrypt, inject, re-encrypt
	p.handleMITM(w, r, hostname, rule)
}

func (p *Proxy) handleTunnel(w http.ResponseWriter, r *http.Request) {
	upstream, err := net.DialTimeout("tcp", r.Host, 10*time.Second)
	if err != nil {
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
		return
	}

	hijacker, _ := w.(http.Hijacker)
	client, _, _ := hijacker.Hijack()
	client.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

	go func() { io.Copy(upstream, client); upstream.Close() }()
	io.Copy(client, upstream)
	client.Close()
}

func (p *Proxy) handleMITM(w http.ResponseWriter, r *http.Request, hostname string, rule Rule) {
	// Hijack connection
	hijacker, _ := w.(http.Hijacker)
	clientConn, _, err := hijacker.Hijack()
	if err != nil {
		slog.Error("hijack failed", "error", err)
		return
	}
	clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

	// MITM TLS handshake
	tlsConfig := &tls.Config{
		GetCertificate: func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
			return p.forgeCert(hello.ServerName)
		},
	}
	tlsConn := tls.Server(clientConn, tlsConfig)
	if err := tlsConn.Handshake(); err != nil {
		slog.Error("TLS handshake failed", "host", hostname, "error", err)
		clientConn.Close()
		return
	}
	defer tlsConn.Close()

	// Read decrypted request
	reader := bufio.NewReader(tlsConn)
	proxyReq, err := http.ReadRequest(reader)
	if err != nil {
		slog.Error("read request failed", "error", err)
		return
	}

	// Inject credential
	p.injectCredential(proxyReq, rule)

	// Forward to upstream
	proxyReq.URL.Scheme = "https"
	proxyReq.URL.Host = hostname
	proxyReq.RequestURI = ""

	slog.Info("proxying",
		"host", hostname,
		"method", proxyReq.Method,
		"path", proxyReq.URL.Path,
		"injected", rule.HeaderName,
	)

	resp, err := p.client.Do(proxyReq)
	if err != nil {
		slog.Error("upstream request failed", "host", hostname, "error", err)
		tlsConn.Write([]byte("HTTP/1.1 502 Bad Gateway\r\n\r\n"))
		return
	}
	defer resp.Body.Close()

	// Stream response back
	resp.Write(tlsConn)
}

func (p *Proxy) injectCredential(req *http.Request, rule Rule) {
	secret := p.secrets[rule.SecretEnv]

	switch rule.AuthType {
	case AuthTypeBearer:
		prefix := "Bearer "
		if rule.HeaderPrefix != "" {
			prefix = rule.HeaderPrefix
		}
		req.Header.Set("Authorization", prefix+secret)

	case AuthTypeAPIKey:
		headerName := rule.HeaderName
		if headerName == "" {
			headerName = "Authorization"
		}
		req.Header.Set(headerName, secret)

	case AuthTypeAWSSigV4:
		// TODO: Implement AWS SigV4 signing (Module 8)
		slog.Warn("AWS SigV4 not yet implemented", "host", rule.Host)

	case AuthTypePassthrough:
		// No injection
	}
}

func (p *Proxy) HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":       "healthy",
		"rules_loaded": len(p.rules),
		"timestamp":    time.Now().Format(time.RFC3339),
	})
}
