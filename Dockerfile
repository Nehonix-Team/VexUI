# syntax=docker/dockerfile:1

# --- Builder stage ---
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git ca-certificates

# Install GoVex CLI
ARG GOVEX_VERSION=latest
RUN go install github.com/Nehonix-Team/GoX/cmd/govex@${GOVEX_VERSION}

WORKDIR /src

# Copy full repo (website imports local VexUI via `vexui -> local "../"`)
COPY . .

WORKDIR /src/website

# Build standalone GoVex binary
RUN CGO_ENABLED=0 GOOS=linux go env && govex build -o /out/vexui-website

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
