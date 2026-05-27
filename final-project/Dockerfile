# Build stage
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /proxy .

# Runtime stage: scratch = no OS, just the binary
# ~10MB total image size
FROM scratch
COPY --from=builder /proxy /proxy
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY config.yaml /config.yaml
ENV CONFIG_PATH=/config.yaml
EXPOSE 14322 14323
ENTRYPOINT ["/proxy"]
