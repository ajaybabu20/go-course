# Module 2: Concurrency

Go's killer feature. This is why proxies written in Go handle thousands of concurrent connections trivially.

## Key Concepts

- **Goroutines** — lightweight threads (~4KB stack). Launch with `go func()`
- **Channels** — typed pipes between goroutines (`chan T`)
- **select** — wait on multiple channels (like `Promise.race`)
- **context.Context** — cancellation + timeout propagation
- **sync.Mutex** — protect shared state
- **sync.WaitGroup** — wait for N goroutines to finish
- **atomic** — lock-free counters

## Why This Matters for a Proxy

In Node.js, you have ONE thread. Blocking = frozen server.

In Go, each connection gets its own goroutine. Blocking is FINE:
```go
func handleConnection(conn net.Conn) {
    // This blocks — but only THIS goroutine. Others keep running.
    data, err := io.ReadAll(conn)
}

// Launch 10,000 of these — no problem
for {
    conn, _ := listener.Accept()
    go handleConnection(conn)
}
```

## Exercises

1. **Goroutine Fan-out** (`exercises/01-fanout/`) — Launch N goroutines, collect results via channel
2. **Context Timeout** (`exercises/02-context/`) — HTTP request with 5s timeout, graceful cancellation
3. **Connection Counter** (`exercises/03-counter/`) — Atomic counter of active connections
4. **Worker Pool** (`exercises/04-workerpool/`) — Fixed pool of workers processing a job queue
