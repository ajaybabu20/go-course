# Go In Depth

A structured Go curriculum for senior engineers who already know TypeScript/Node.js and want to build production infrastructure.

**End goal**: Build a stateless HTTPS credential injection forward proxy (~500 lines) that can run as an ECS sidecar container.

## Course Structure

| Module | Topic | You Build |
|---|---|---|
| 1 | [Fundamentals](./01-fundamentals/) | CLI config reader |
| 2 | [Concurrency](./02-concurrency/) | Concurrent connection pool |
| 3 | [HTTP & Networking](./03-http-networking/) | Forward proxy (opaque tunnel) |
| 4 | [TLS & Crypto](./04-tls-crypto/) | CA + cert forging |
| 5 | [MITM Proxy](./05-mitm-proxy/) | Credential injection proxy |
| 6 | [Testing](./06-testing/) | Full test suite |
| 7 | [Production](./07-production/) | Docker, metrics, health checks |
| 8 | [Advanced](./08-advanced/) | Streaming, SigV4, cert cache |

## Learning Path

- **Week 1**: Modules 1-2 (foundations + concurrency)
- **Week 2**: Modules 3-4 (HTTP + TLS)
- **Week 3**: Modules 5-6 (the proxy + tests)
- **Week 4**: Modules 7-8 (production-ready)

## Prerequisites

- Solid TypeScript/Node.js experience
- Understanding of HTTP, TLS, DNS basics
- Docker familiarity
- `brew install go` (Go 1.22+)

## Quick Start

```bash
# Install Go
brew install go

# Verify
go version

# Start with Module 1
cd 01-fundamentals
go run main.go
```

## Key Resources

| Resource | Purpose |
|---|---|
| [Tour of Go](https://go.dev/tour/) | Interactive basics (1-2 hours) |
| [Effective Go](https://go.dev/doc/effective_go) | Idiomatic patterns |
| [Go by Example](https://gobyexample.com) | Quick reference |
| [Go stdlib net/http](https://pkg.go.dev/net/http) | HTTP deep dive |
| [Go stdlib crypto/tls](https://pkg.go.dev/crypto/tls) | TLS configuration |

## Final Project

The `final-project/` directory contains the complete proxy you'll build through the course:

```
final-project/
├── main.go              # Entry point
├── proxy.go             # CONNECT handler, MITM logic
├── allowlist.go         # Host allowlist + RFC-1918 blocking
├── certs.go             # CA generation + leaf cert forging
├── inject.go            # Credential injection
├── config.go            # YAML config loading
├── health.go            # Health check endpoint
├── metrics.go           # Prometheus metrics
├── proxy_test.go        # Tests
├── config.yaml          # Example config
├── Dockerfile           # Multi-stage, ~10MB
└── go.mod
```
