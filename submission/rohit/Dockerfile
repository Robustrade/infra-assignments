# ── Build stage ────────────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Cache dependencies before copying source
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /config-service \
    ./cmd/server

# ── Runtime stage ───────────────────────────────────────────────────────────
FROM gcr.io/distroless/static-debian12

WORKDIR /

# Copy binary and migrations (needed at runtime for golang-migrate)
COPY --from=builder /config-service /config-service
COPY --from=builder /app/migrations /migrations

EXPOSE 8080

ENTRYPOINT ["/config-service"]
