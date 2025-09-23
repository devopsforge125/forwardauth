# syntax=docker/dockerfile:1

FROM golang:1.25 as build
ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=${GOPROXY}
ENV GOFLAGS=-mod=mod \
    CGO_ENABLED=0 \
    GOOS=linux
WORKDIR /src
COPY go.mod ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . ./
RUN --mount=type=cache,target=/go/pkg/mod go mod tidy
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags "-s -w" -o /out/upstream ./cmd/upstream

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata curl bash busybox-extras netcat-openbsd bind-tools iproute2
RUN adduser -D -u 10001 appuser
USER 10001
COPY --from=build /out/upstream /usr/local/bin/upstream
ENV ADDR=:8081
EXPOSE 8081
ENTRYPOINT ["/usr/local/bin/upstream"]
