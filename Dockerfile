# ── Stage 1: build ───────────────────────────────────────────────
FROM golang:1.23-alpine AS builder

WORKDIR /app

# copy dependency manifests first for layer caching
COPY go.mod go.sum ./
RUN go mod download

# copy source
COPY . .

# build a static, single binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o drawly ./cmd/server/main.go

# ── Stage 2: runtime ─────────────────────────────────────────────
FROM alpine:3.19

# ca-certs needed if the app ever makes outbound TLS calls
RUN apk add --no-cache ca-certificates

WORKDIR /app

# copy binary from builder
COPY --from=builder /app/drawly .

# copy the frontend so the binary can serve it
COPY --from=builder /app/frontend ./frontend

EXPOSE 8080

# allow easy overrides via docker run -e PORT=9090 …
ENV PORT=8080
ENV MAX_ROOMS=100
ENV ROUND_TIME=80
ENV GRACE_PERIOD=30

CMD ["./drawly"]
