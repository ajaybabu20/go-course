# Module 8: Advanced Topics

## Topics

### 8.1 — Streaming (SSE)

Anthropic returns Server-Sent Events. Must stream, not buffer:
```go
// Flush each chunk as it arrives
io.Copy(clientWriter, resp.Body)
```

### 8.2 — Certificate Caching

Generating a cert per request is expensive. Cache them:
```go
type CertCache struct {
    mu    sync.RWMutex
    certs map[string]*tls.Certificate
}
```

### 8.3 — AWS SigV4 Signing (Bedrock)

Bedrock doesn't use API keys — it uses AWS Signature V4:
```go
import "github.com/aws/aws-sdk-go-v2/aws/signer/v4"

signer := v4.NewSigner()
signer.SignHTTP(ctx, creds, req, hash, "bedrock", region, time.Now())
```

### 8.4 — HTTP/2 Support

Some upstreams (Bedrock) use HTTP/2. Go's client supports it out of the box:
```go
import "golang.org/x/net/http2"

transport := &http2.Transport{}
client := &http.Client{Transport: transport}
```

### 8.5 — Connection Pooling

Go's `http.Transport` pools connections automatically. Tune:
```go
transport := &http.Transport{
    MaxIdleConns:        100,
    MaxIdleConnsPerHost: 10,
    IdleConnTimeout:     90 * time.Second,
}
```

### 8.6 — Generics (Go 1.18+)

```go
type Cache[K comparable, V any] struct {
    items map[K]V
}

func (c *Cache[K, V]) Get(key K) (V, bool) {
    v, ok := c.items[key]
    return v, ok
}
```
