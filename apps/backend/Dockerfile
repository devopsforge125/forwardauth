# syntax=docker/dockerfile:1

FROM golang:1.25 as build
WORKDIR /src
COPY . ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags "-s -w" -o /out/upstream ./cmd/upstream

FROM gcr.io/distroless/static:nonroot
COPY --from=build /out/upstream /upstream
ENV ADDR=:8081
EXPOSE 8081
ENTRYPOINT ["/upstream"]

