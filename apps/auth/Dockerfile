# syntax=docker/dockerfile:1

FROM golang:1.25 as build
WORKDIR /src
COPY . ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION:-dev} -X main.commit=${COMMIT:-dev}" -o /out/forwardauth ./cmd/forwardauth

FROM gcr.io/distroless/static:nonroot
WORKDIR /
COPY --from=build /out/forwardauth /forwardauth
ENV HTTP_ADDR=:8080 GRPC_ADDR=:9090
EXPOSE 8080 9090
ENTRYPOINT ["/forwardauth"]

