FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/url-shortener ./cmd/main

FROM alpine:3.21

RUN addgroup -S app && adduser -S app -G app

WORKDIR /app

COPY --from=builder /bin/url-shortener /app/url-shortener
COPY --from=builder /app/config /app/config

USER app

EXPOSE 8080

ENTRYPOINT ["/app/url-shortener", "-config", "/app/config/config.yaml"]
