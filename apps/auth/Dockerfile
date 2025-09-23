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
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION:-dev} -X main.commit=${COMMIT:-dev}" -o /out/forwardauth ./cmd/forwardauth

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata curl bash busybox-extras netcat-openbsd bind-tools iproute2
WORKDIR /
RUN adduser -D -u 10001 appuser
USER 10001
COPY --from=build /out/forwardauth /usr/local/bin/forwardauth
ENV HTTP_ADDR=:8080 GRPC_ADDR=:9090
EXPOSE 8080 9090
ENTRYPOINT ["/usr/local/bin/forwardauth"]
