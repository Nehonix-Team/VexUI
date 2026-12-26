# syntax=docker/dockerfile:1

# --- Builder stage ---
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git ca-certificates

# Install GoVex CLI (pinned to latest master commit with native upload support)
ARG GOVEX_VERSION=50f09e72a54301dfeb92a5b02bcc34c6e2b86bf6
RUN GOPROXY=direct go install github.com/govex-go/govex/cmd/govex@${GOVEX_VERSION}

WORKDIR /src

# Copy full repo (website imports local VexUI via `vexui -> local "../"`)
COPY . .

# Restore GoVex packages at repo root (for local vexui) and in website/
RUN govex install

WORKDIR /src/website

# Restore GoVex packages (from _mod.lock) and build standalone binary
RUN govex install && CGO_ENABLED=0 GOOS=linux govex build -o /out/vexui-website

# --- Runtime stage ---
FROM alpine:3.21 AS runtime

RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -H -u 10001 app

WORKDIR /app

COPY --from=builder /out/vexui-website /app/vexui-website
COPY --from=builder /src/website/public /app/public

ENV PORT=8080
EXPOSE 8080

USER app

CMD ["/app/vexui-website"]
