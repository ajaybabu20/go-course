# Module 7: Production Concerns

Taking your proxy from "works on my machine" to "runs in ECS forever."

## Key Concepts

- Graceful shutdown (`signal.NotifyContext` + `server.Shutdown`)
- Health check endpoints
- Structured logging (`log/slog`)
- Prometheus metrics
- Docker multi-stage builds (scratch base, ~10MB)
- Configuration from environment variables
- RFC-1918 / metadata blocking
- Connection timeouts

## Dockerfile Pattern

```dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /proxy .

FROM scratch
COPY --from=builder /proxy /proxy
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
ENTRYPOINT ["/proxy"]
```

Result: ~10MB image. Starts in <50ms. No shell, no package manager, minimal attack surface.

## ECS Sidecar Deployment

```json
{
  "containerDefinitions": [
    {
      "name": "egress-proxy",
      "image": "your-ecr/egress-proxy:latest",
      "essential": true,
      "portMappings": [{"containerPort": 14322}],
      "secrets": [
        {"name": "ANTHROPIC_API_KEY", "valueFrom": "arn:aws:secretsmanager:..."},
        {"name": "GITHUB_TOKEN", "valueFrom": "arn:aws:secretsmanager:..."}
      ],
      "healthCheck": {
        "command": ["CMD-SHELL", "wget -q --spider http://localhost:14322/health || exit 1"]
      }
    },
    {
      "name": "paperclip-server",
      "image": "your-ecr/paperclip:latest",
      "environment": [
        {"name": "HTTPS_PROXY", "value": "http://localhost:14322"},
        {"name": "ANTHROPIC_API_KEY", "value": "__dummy__"}
      ]
    }
  ]
}
```
