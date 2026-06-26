# Warehouse BC — Go domain service (CP3). Multi-stage, zero external deps.
FROM golang:1.22-alpine AS build
WORKDIR /src
# go.mod first for layer caching; no go.sum because the module has no deps.
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/warehouse .

# --- test stage: `docker compose run --rm test` ---
FROM build AS test
CMD ["go", "test", "./...", "-v", "-count=1"]

# --- runtime: tiny image with just the static binary ---
FROM alpine:3.20 AS runtime
RUN apk add --no-cache curl
COPY --from=build /out/warehouse /usr/local/bin/warehouse
EXPOSE 8081
HEALTHCHECK --interval=10s --timeout=3s --retries=10 \
  CMD curl -fsS http://127.0.0.1:8081/health >/dev/null || exit 1
CMD ["warehouse"]
