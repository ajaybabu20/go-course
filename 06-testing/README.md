# Module 6: Testing

Go has first-class testing built into the toolchain. No Jest, no Mocha, no test runners to configure.

## Key Concepts

- `go test ./...` — run all tests
- `_test.go` suffix — test files
- `testing.T` — test context
- Table-driven tests — Go's testing idiom
- `httptest.NewServer` — spin up test HTTP servers
- `httptest.NewRecorder` — capture HTTP responses
- Benchmarks — `func BenchmarkXxx(b *testing.B)`
- `go test -race` — race condition detector
- `go test -cover` — code coverage

## Example: Table-Driven Test

```go
func TestAllowlist(t *testing.T) {
    tests := []struct {
        name string
        host string
        want bool
    }{
        {"allowed host", "api.anthropic.com", true},
        {"blocked host", "evil.com", false},
        {"private IP", "10.0.0.1", false},
        {"metadata", "169.254.169.254", false},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := isAllowed(tt.host)
            if got != tt.want {
                t.Errorf("isAllowed(%q) = %v, want %v", tt.host, got, tt.want)
            }
        })
    }
}
```

## Commands

```bash
go test ./...              # Run all tests
go test -v ./...           # Verbose output
go test -run TestAllowlist # Run specific test
go test -race ./...        # Detect race conditions
go test -bench=. ./...     # Run benchmarks
go test -cover ./...       # Coverage report
```
