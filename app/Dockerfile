# --- build stage ---
FROM golang:1.22-alpine AS builder
WORKDIR /src

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/config-service ./cmd/server

# --- runtime stage ---
# Distroless-style minimal base: no shell, no package manager, smaller
# attack surface than a full alpine image at runtime.
FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY --from=builder /out/config-service /app/config-service

USER nonroot:nonroot
EXPOSE 8080

ENTRYPOINT ["/app/config-service"]
