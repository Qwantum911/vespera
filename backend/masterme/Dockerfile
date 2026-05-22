# ── Stage 1: build ────────────────────────────────────────────────────────────
FROM golang:1.26-alpine AS builder
ENV GOTOOLCHAIN=local
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o server ./cmd/api && \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o goose github.com/pressly/goose/v3/cmd/goose

# ── Stage 2: runtime ──────────────────────────────────────────────────────────
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /app/server       ./server
COPY --from=builder /app/goose        ./goose
COPY migrations                       ./migrations
COPY entrypoint.sh                    ./entrypoint.sh
RUN chmod +x entrypoint.sh server

EXPOSE 8080
ENTRYPOINT ["./entrypoint.sh"]
