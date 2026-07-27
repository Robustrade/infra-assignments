FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w -X main.version=${VERSION}" \
    -o /out/config-service ./cmd/config-service

    
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/config-service /config-service
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/config-service"]
CMD ["serve"]
