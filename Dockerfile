# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS builder

WORKDIR /src

ENV GOPROXY=https://goproxy.cn,https://proxy.golang.org,direct

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/oyasumi ./cmd/server

FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 app

ENV TZ=Asia/Shanghai

WORKDIR /app
COPY --from=builder /out/oyasumi /app/oyasumi
RUN mkdir -p /app/logs && chown -R app:app /app

USER app
EXPOSE 18848

ENTRYPOINT ["/app/oyasumi"]
