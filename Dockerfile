FROM golang:1.26.5 AS go-builder

WORKDIR /build

COPY go.mod go.sum ./
RUN --mount=type=cache,target="$(go env GOMODCACHE)" \
    --mount=type=cache,target="$(go env GOCACHE)" \
    go mod download 

COPY --exclude=frontend . .
RUN --mount=type=cache,target="$(go env GOMODCACHE)" \
    --mount=type=cache,target="$(go env GOCACHE)" \
    CGO_ENABLED=0 go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /build/main \
    ./cmd/server

FROM scratch

COPY --from=go-builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=go-builder /usr/share/zoneinfo /usr/share/zoneinfo

COPY --from=go-builder /build/main /app/main

WORKDIR /app
ENV APP_ADDR=:8080
ENV APP_INTERVAL=1m
EXPOSE 8080

ENTRYPOINT ["/app/main"]