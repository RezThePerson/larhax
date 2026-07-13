# ── Stage 1: Build ────────────────────────────────────────────────────────────
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Download dependencies first (cached layer if go.mod/go.sum unchanged).
COPY server/go.mod server/go.sum ./
RUN go mod download

# Copy source and build a statically-linked binary.
COPY server/ .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o larhax ./cmd/server

# ── Stage 2: Runtime ──────────────────────────────────────────────────────────
FROM alpine:latest

# ca-certificates is required for HTTPS calls to the Aptos node.
RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /app/larhax .

EXPOSE 80

CMD ["./larhax"]
