# ── Stage 1: build ──────────────────────────────────────────────────────────────────────────────
FROM golang:1.27.4-alpine AS builder

# the build context is the repository root: the server replaces github.com/rthomazel/mcp/pkg with ../pkg
WORKDIR /build
COPY pkg pkg
COPY investments_br investments_br
WORKDIR /build/investments_br
RUN go mod download

ARG VERSION
RUN CGO_ENABLED=0 go build \
    -ldflags="-s -w -X main.version=${VERSION:-local}" \
    -o investments-br-mcp ./cmd/investments_br

# ── Stage 2: runtime ────────────────────────────────────────────────────────────────────────────
FROM debian:trixie-slim

ENV DEBIAN_FRONTEND=noninteractive

# ca-certificates: TLS for database and provider connections
# python3 + pip: mcp-proxy transport
RUN apt-get update && apt-get install -y \
    ca-certificates \
    python3 python3-pip \
    && rm -rf /var/lib/apt/lists/*

RUN pip install mcp-proxy==0.15.0 "mcp<2.0.0" --break-system-packages

RUN groupadd -g 9999 investments && useradd -u 9999 -g 9999 -s /sbin/nologin -r investments

COPY --from=builder /build/investments_br/investments-br-mcp /usr/local/bin/investments-br-mcp
COPY investments_br/bin/investmentsbrmcphttp /usr/local/bin/investmentsbrmcphttp
RUN chmod +x /usr/local/bin/investmentsbrmcphttp

USER investments

# image metadata (OCI); last so a new version only invalidates this layer
ARG VERSION=local
ARG REVISION=unknown
LABEL org.opencontainers.image.title="investments-br-mcp" \
      org.opencontainers.image.source="https://github.com/rthomazel/mcp" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${REVISION}"

EXPOSE 8001

CMD ["investmentsbrmcphttp"]
