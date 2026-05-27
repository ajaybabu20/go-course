# Multi-stage build: compile Go binary, run in scratch (no OS)
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /hello .

# Final image: just the binary. ~2MB total.
FROM scratch
COPY --from=builder /hello /hello
ENTRYPOINT ["/hello"]
