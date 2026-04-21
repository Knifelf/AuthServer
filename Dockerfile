# ── Build stage ─────────────────────────────────────────────────────────────
FROM --platform=linux/amd64 golang:1.21-bookworm AS builder

WORKDIR /build

# Install gcc (required by go-sqlite3 via CGO)
RUN apt-get update && apt-get install -y --no-install-recommends gcc libc6-dev && \
    rm -rf /var/lib/apt/lists/*

# Fetch dependencies first (cached layer)
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s" -o authserver .

# ── Runtime stage ────────────────────────────────────────────────────────────
FROM --platform=linux/amd64 debian:bookworm-slim

WORKDIR /app

# ca-certificates for any outbound TLS; no sqlite3 system lib needed (statically linked in)
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && \
    rm -rf /var/lib/apt/lists/*

COPY --from=builder /build/authserver .

# Persistent data directory for SQLite
RUN mkdir -p /data

ENV DB_PATH=/data/authserver.db \
    SERVER_ADDR=:8080 \
    GIN_MODE=release

EXPOSE 8080

VOLUME ["/data"]

CMD ["./authserver"]
