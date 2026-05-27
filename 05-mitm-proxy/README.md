# Module 5: Building the MITM Proxy

This is the target — a credential-injecting forward proxy.

## Architecture

```
Client (agent)
    │
    │  CONNECT api.anthropic.com:443
    ▼
┌─────────────────────────────┐
│        MITM Proxy           │
│                             │
│  1. Receive CONNECT         │
│  2. Check allowlist         │
│  3. Hijack connection       │
│  4. TLS handshake (MITM)    │
│  5. Read plaintext request  │
│  6. Inject credential       │
│  7. TLS to real upstream    │
│  8. Stream response back    │
└─────────────────────────────┘
    │
    ▼
api.anthropic.com (real TLS)
```

## What Makes This Different from Module 3

In Module 3, we built an opaque CONNECT tunnel. We could see the hostname
but NOT the request content (it was encrypted).

Now we MITM the TLS connection:
- Present a forged cert to the client (signed by our CA)
- Decrypt the request
- Inject credentials
- Re-encrypt to the real upstream

## Exercises

1. **Basic MITM** (`exercises/01-basic-mitm/`) — MITM one host, log the decrypted request
2. **Credential Injection** (`exercises/02-inject/`) — Add API key header based on host
3. **Multi-Host** (`exercises/03-multi-host/`) — Config-driven multi-host proxy
4. **RFC-1918 Blocking** (`exercises/04-netguard/`) — Block private IPs + metadata endpoint
