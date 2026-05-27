# Module 4: TLS & Crypto

Essential for the MITM proxy. Go's stdlib has everything you need — no external crypto libraries.

## Key Concepts

- `crypto/tls` — TLS configuration, client + server
- `crypto/x509` — X.509 certificates, parsing, creating
- `crypto/ecdsa` — Key generation (P-256)
- `crypto/rand` — Cryptographically secure random
- `tls.Config.GetCertificate` — Dynamic cert selection (critical for MITM)
- Certificate chains: Root CA → Leaf cert

## How MITM TLS Works

```
1. Client connects to proxy: CONNECT api.anthropic.com:443
2. Proxy says: 200 Connection Established
3. Client starts TLS handshake (sends SNI: api.anthropic.com)
4. Proxy GENERATES a cert for api.anthropic.com, signed by its own CA
5. Client accepts (because it trusts the proxy CA)
6. Proxy decrypts traffic, injects headers, re-encrypts to upstream
```

The client must trust the proxy's CA certificate. Set via:
- `NODE_EXTRA_CA_CERTS` (Node.js)
- `SSL_CERT_FILE` (general)
- `REQUESTS_CA_BUNDLE` (Python)

## Exercises

1. **Generate CA** (`exercises/01-generate-ca/`) — Create a root CA cert + key
2. **Forge Leaf Cert** (`exercises/02-forge-cert/`) — Generate a cert for a hostname, signed by CA
3. **TLS Server** (`exercises/03-tls-server/`) — Serve HTTPS with your forged cert
4. **Dynamic Certs** (`exercises/04-dynamic-certs/`) — Use GetCertificate callback for per-host certs
