# Forward Auth Demo (Go + Envoy/Contour)

This repository provides a Go-based external authorization service that supports both Envoy ext_authz gRPC and HTTP forward-auth modes, plus a simple upstream backend. It includes local Docker Compose, Kubernetes manifests with Contour HTTPProxy and ExtensionService, and CI/CD to GHCR.

## Features
- Echo-based HTTP endpoint: `/api/v1/auth/http/forward/*`
- Envoy ext_authz gRPC `Authorization.Check`
- Deterministic auth decisions via query/path or bearer token
- Structured logging and echo-back of request/response data in backend

## Quick Start (Docker Compose)
- Build and run: `docker compose --profile grpc up --build` (for gRPC) or `--profile http` for HTTP.
- Test HTTP forward-auth: `curl -i localhost:18081/foo?decision=allow`
- Test gRPC auth (via proxy): `curl -i localhost:18080/foo -H 'Authorization: Bearer good'`
- Direct endpoints: auth HTTP `:8080`, gRPC `:9090`, backend `:8081`.

## Kubernetes (Contour/OpenShift)
- Install Contour (or your fork exposing ext_authz).
- Apply base: `kubectl apply -k deploy/k8s/base`.
- Two HTTPProxy examples are provided using `auth-grpc` and `auth-http` ExtensionServices.

## Auth Decision Rules
- `?decision=allow|deny` or path contains `/allow` or `/deny`.
- `Authorization: Bearer <token>` allowed if `<token>` equals `AUTH_ACCEPT_TOKEN` (default `good`).

## Development
- Build: `make build`
- Test (coverage): `make test`
- Lint/format: `make lint` / `make fmt`
- Images: `make docker-build TAG=dev && make docker-push TAG=dev`

Images are published to GHCR by CI on pushes and tags.

