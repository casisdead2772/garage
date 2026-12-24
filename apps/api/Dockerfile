# syntax=docker/dockerfile:1

# ---------- build ----------
# ВАЖНО: подтверждённые зависимости (echo v4.16.3 и golang.org/x/*) требуют
# Go >= 1.26; golang:1.25-alpine здесь не соберётся (GOTOOLCHAIN=local в образе).
FROM golang:1.26-alpine AS build

WORKDIR /src

RUN apk add --no-cache ca-certificates git tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Статическая сборка: pgx — чистый Go, CGO не нужен.
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/api \
    ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/bootstrap-admin \
    ./cmd/bootstrap-admin
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/rebuild-search \
    ./cmd/rebuild-search

# ---------- runtime ----------
FROM alpine:3.23 AS runtime

ARG API_UID=1000
ARG API_GID=1000

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g "${API_GID}" garage \
    && adduser -S -u "${API_UID}" garage -G garage \
    && mkdir -p /data/uploads /data/private /etc/garage \
    && chown "${API_UID}:${API_GID}" /data/uploads /data/private

COPY --from=build /out/api /usr/local/bin/api
COPY --from=build /out/bootstrap-admin /usr/local/bin/bootstrap-admin
COPY --from=build /out/rebuild-search /usr/local/bin/rebuild-search
COPY config.yaml /etc/garage/config.yaml

WORKDIR /data
USER garage

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/health/live || exit 1

ENTRYPOINT ["/usr/local/bin/api", "-config", "/etc/garage/config.yaml"]
