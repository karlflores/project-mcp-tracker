# ── Stage 1: Frontend build ───────────────────────────────────────────────────
FROM docker.io/library/node:22-alpine AS web-builder

WORKDIR /app/web

COPY web/package.json web/package-lock.json* ./
RUN npm ci

COPY web/ ./
RUN npm run build

# ── Stage 2: Go build ─────────────────────────────────────────────────────────
FROM docker.io/library/golang:1.26-alpine AS builder

RUN apk --no-cache add git ca-certificates

WORKDIR /app

# Download dependencies first (cached layer unless go.mod/go.sum change)
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /app/bin/api ./cmd/api

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /app/bin/migrate ./cmd/migrate

# ── Stage 3: Runtime ──────────────────────────────────────────────────────────
FROM docker.io/library/alpine:3.20

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/bin/api       ./api
COPY --from=builder /app/bin/migrate   ./migrate
COPY --from=web-builder /app/web/dist  ./web/dist

# migrations are embedded in the binary via go:embed
EXPOSE 8080 8081

ENTRYPOINT ["./api"]
