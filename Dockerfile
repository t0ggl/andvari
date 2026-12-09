# syntax=docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183

# Stage 1: Build Frontend Assets
FROM --platform=$BUILDPLATFORM node:26.15.0-alpine@sha256:86e5f875d14818ce8131f24a3e8936c20694140045b8f03b645e60534852424e AS frontend-builder
RUN apk add --no-cache make
WORKDIR /app

COPY Makefile ./
COPY web/package.json web/package-lock.json ./web/
RUN make install-frontend

COPY web ./web
COPY assets/icon.svg ./web/public/icon.svg
RUN make build-frontend

# Stage 2: Build Go Static Binary
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine@sha256:373193bcdbf03ded14f4fce730caddd5fd877bebf719d7829c50a75589e45c8d AS backend-builder
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata make && \
    mkdir -p /out/root/config/users /out/root/data/users

COPY Makefile go.mod go.sum ./
RUN make install-backend

COPY cmd ./cmd
COPY internal ./internal
COPY web/web.go ./web/web.go
COPY --from=frontend-builder /app/web/dist ./web/dist

ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev

RUN make build-backend

# Stage 3: Minimal Non-Root Runtime
FROM alpine:3.25.0@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc

COPY --from=backend-builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=backend-builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=backend-builder --chown=1000:1000 /out/root/ /
COPY --from=backend-builder /app/bin/andvari /usr/local/bin/andvari

USER 1000:1000
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://127.0.0.1:8080/healthz || exit 1

VOLUME ["/config", "/data"]

ENTRYPOINT ["/usr/local/bin/andvari"]
