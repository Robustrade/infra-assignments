# Multi-stage build: the toolchain stays in the builder, the runtime image
# holds a single static binary.
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Module files first so dependency download is cached independently of source
# changes.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO disabled so the binary is static and runs on a distroless base.
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/config-service ./cmd

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /out/config-service /config-service

USER nonroot:nonroot

EXPOSE 8080

ENTRYPOINT ["/config-service"]
