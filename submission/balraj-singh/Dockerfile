# Two-stage build producing a static binary on a distroless base. The final
# image carries no shell and no package manager, which is what allows the
# Deployment to run as a non-root user with a read-only root filesystem and all
# capabilities dropped. Dependencies are downloaded before the source is copied
# so that a code change does not invalidate the module cache layer.

FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o config-service ./cmd/main.go

FROM gcr.io/distroless/static-debian12

COPY --from=builder /app/config-service /config-service

USER 65532:65532
EXPOSE 8080

ENTRYPOINT ["/config-service"]
