package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"time"
)

func main() {
	// Generate EC P-256 private key
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to generate key: %v\n", err)
		os.Exit(1)
	}

	// Define the CA certificate template
	ca := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			Organization: []string{"Paperclip Egress Proxy CA"},
			CommonName:   "Paperclip Proxy Root CA",
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(10 * 365 * 24 * time.Hour), // 10 years
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		MaxPathLen:            0,
	}

	// Self-sign the CA certificate
	caBytes, err := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create CA cert: %v\n", err)
		os.Exit(1)
	}

	// Write CA certificate to PEM file
	certFile, _ := os.Create("ca.pem")
	pem.Encode(certFile, &pem.Block{Type: "CERTIFICATE", Bytes: caBytes})
	certFile.Close()

	// Write CA private key to PEM file
	keyBytes, _ := x509.MarshalECPrivateKey(caKey)
	keyFile, _ := os.Create("ca-key.pem")
	pem.Encode(keyFile, &pem.Block{Type: "EC PRIVATE KEY", Bytes: keyBytes})
	keyFile.Close()

	fmt.Println("✅ CA certificate generated:")
	fmt.Println("   ca.pem      — Root CA certificate (give to clients)")
	fmt.Println("   ca-key.pem  — Root CA private key (keep secret!)")
	fmt.Println("")
	fmt.Println("Verify with:")
	fmt.Println("   openssl x509 -in ca.pem -text -noout")
}
