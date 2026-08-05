# Build Stage
FROM golang:1.24 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o config-service ./cmd

# Runtime Stage
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/config-service .

EXPOSE 8080

CMD ["./config-service"]