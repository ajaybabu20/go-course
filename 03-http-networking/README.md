# Module 3: HTTP & Networking

The core of your proxy. Go's `net/http` package is both your web framework AND your HTTP client.

## Key Concepts

- `http.Handler` interface — the ONE interface everything plugs into
- `http.Server` — configuring timeouts, TLS, graceful shutdown
- `http.Client` + `http.Transport` — connection pooling, TLS config
- `http.Hijacker` — taking over raw TCP (needed for CONNECT)
- `httputil.ReverseProxy` — stdlib reverse proxy
- `net.Dial` / `net.Listen` — raw TCP

## The http.Handler Interface

```go
// This is ALL of Go's HTTP. Everything implements this.
type Handler interface {
    ServeHTTP(ResponseWriter, *Request)
}
```

Your proxy IS an `http.Handler`. That's it.

## Exercises

1. **HTTP Server** (`exercises/01-server/`) — Health check endpoint with JSON response
2. **Reverse Proxy** (`exercises/02-reverse-proxy/`) — Proxy to httpbin.org with header injection
3. **Forward Proxy** (`exercises/03-forward-proxy/`) — Handle CONNECT tunneling (opaque, no MITM)
4. **Connection Hijacking** (`exercises/04-hijack/`) — Take over raw TCP connection
