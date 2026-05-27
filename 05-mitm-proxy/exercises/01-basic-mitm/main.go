package main

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"strings"
	"time"
)

var (
	caCert *x509.Certificate
	caKey  *ecdsa.PrivateKey
)

func init() {
	// Generate CA at startup (in production, load from file/secret)
	var err error
	caKey, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		log.Fatal(err)
	}

	template := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "MITM Proxy CA"},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
	}

	caBytes, err := x509.CreateCertificate(rand.Reader, template, template, &caKey.PublicKey, caKey)
	if err != nil {
		log.Fatal(err)
	}

	caCert, err = x509.ParseCertificate(caBytes)
	if err != nil {
		log.Fatal(err)
	}
}

// forgeCert generates a TLS certificate for the given hostname, signed by our CA.
func forgeCert(hostname string) (*tls.Certificate, error) {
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

	leafBytes, err := x509.CreateCertificate(rand.Reader, template, caCert, &leafKey.PublicKey, caKey)
	if err != nil {
		return nil, err
	}

	return &tls.Certificate{
		Certificate: [][]byte{leafBytes},
		PrivateKey:  leafKey,
	}, nil
}

func handleConnect(w http.ResponseWriter, r *http.Request) {
	hostname := strings.Split(r.Host, ":")[0]
	log.Printf("CONNECT: %s", r.Host)

	// Hijack the connection
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Hijacking not supported", 500)
		return
	}
	clientConn, _, err := hijacker.Hijack()
	if err != nil {
		log.Printf("Hijack failed: %v", err)
		return
	}

	// Tell client tunnel is ready
	clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

	// TLS handshake with client (MITM — present forged cert)
	tlsConfig := &tls.Config{
		GetCertificate: func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
			return forgeCert(hello.ServerName)
		},
	}
	tlsConn := tls.Server(clientConn, tlsConfig)
	if err := tlsConn.Handshake(); err != nil {
		log.Printf("TLS handshake failed: %v", err)
		clientConn.Close()
		return
	}
	defer tlsConn.Close()

	// Read the decrypted HTTP request!
	reader := bufio.NewReader(tlsConn)
	proxyReq, err := http.ReadRequest(reader)
	if err != nil {
		log.Printf("Failed to read request: %v", err)
		return
	}

	log.Printf("DECRYPTED: %s %s%s", proxyReq.Method, hostname, proxyReq.URL.Path)
	log.Printf("  Headers: %v", proxyReq.Header)

	// Forward to real upstream
	proxyReq.URL.Scheme = "https"
	proxyReq.URL.Host = hostname
	proxyReq.RequestURI = ""

	resp, err := http.DefaultClient.Do(proxyReq)
	if err != nil {
		log.Printf("Upstream error: %v", err)
		tlsConn.Write([]byte("HTTP/1.1 502 Bad Gateway\r\n\r\n"))
		return
	}
	defer resp.Body.Close()

	// Write response back to client
	resp.Write(tlsConn)

	// Log
	body := make([]byte, 200)
	n, _ := io.ReadAtLeast(resp.Body, body, 1)
	log.Printf("  Response: %d (first %d bytes logged)", resp.StatusCode, n)
}

func main() {
	server := &http.Server{
		Addr: ":8080",
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodConnect {
				handleConnect(w, r)
			} else {
				http.Error(w, "Use CONNECT", http.StatusMethodNotAllowed)
			}
		}),
	}

	fmt.Println("MITM Proxy on :8080")
	fmt.Println("")
	fmt.Println("To test, you need to trust the CA. Export it first (exercise for you!),")
	fmt.Println("then: curl --cacert ca.pem -x http://localhost:8080 https://httpbin.org/headers")
	fmt.Println("")
	fmt.Println("You'll see the DECRYPTED request in the proxy logs!")
	log.Fatal(server.ListenAndServe())
}
