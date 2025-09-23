# Repository Guidelines

## Project Structure & Module Organization
- Entry points: `cmd/forwardauth/main.go` (one binary per folder under `cmd/`).
- Internal code: `internal/...` for app packages; `pkg/...` only for reusable public libraries.
- Config: document env vars in `.env.example`; never commit real secrets.
- Ops: `deploy/k8s/` with `kustomize` (`base/`, `overlays/{dev,prod,openshift}`); helper scripts in `scripts/`.

## Build, Test, and Development Commands
Use `Makefile` targets to keep workflows consistent.
- `make setup`: install dev tools (e.g., `golangci-lint`, `kustomize`).
- `make build`: `go build -trimpath -ldflags "-s -w" ./cmd/forwardauth`.
- `make test`: `go test ./... -race -coverprofile=coverage.out`.
- `make lint` / `make fmt`: `golangci-lint run` and `gofmt -s -w . && go mod tidy`.
- `make docker-build`: build `ghcr.io/<owner>/<repo>:<tag>`.
- `make docker-push`: push to GitHub Container Registry (GHCR).

## Coding Style & Naming Conventions
- Go formatting: always run `gofmt` (or `go fmt ./...`); no manual style tweaks.
- Package names: short, lower-case, no underscores; exported names in PascalCase, locals in camelCase.
- Errors: wrap with context (`fmt.Errorf("...: %w", err)`); prefer sentinel errors over strings.
- Linting: keep `golangci-lint` clean before pushing.

## Testing Guidelines
- Use Go’s `testing` package; place tests beside code as `*_test.go`; keep fixtures in `testdata/`.
- Aim for ≥80% coverage; enforce with `-coverprofile` in CI.
- Prefer table-driven and parallel tests where safe; avoid network and time flakiness (use fakes).

## Commit & Pull Request Guidelines
- Conventional Commits: `feat:`, `fix:`, `chore:`, `docs:`, `refactor:`, `test:`.
- Branches: `type/short-topic` (e.g., `feat/oidc-forwardauth`).
- PRs: clear summary, linked issues (`Closes #123`), test notes, and relevant manifest changes; CI must be green.

## Container & CI/CD
- Dockerfile: use multi-stage build; final image should be minimal Alpine with common troubleshooting tools (curl, bash, dig, nc), running as non-root.
- Tagging: push `ghcr.io/<owner>/<repo>:vX.Y.Z` and `:sha-<shortsha>` from CI (GitHub Actions).
- Provenance: embed version/commit via `-ldflags "-X main.version=$TAG -X main.commit=$SHA"`.

## Kubernetes/OpenShift Tips
- Manifests under `deploy/k8s/`; prefer `kustomize` overlays for environment differences.
- Set `readiness`/`liveness` probes (e.g., `/healthz`), resource requests/limits, and `securityContext` to run as non-root.
- Config via `ConfigMap` and `Secret`; never bake secrets into images. For private GHCR, configure `imagePullSecrets`.
- Add `PodDisruptionBudget` and `terminationGracePeriodSeconds` for graceful shutdown.

## Security & Configuration
- Do not log PII; prefer structured, leveled logs.
- Validate all external inputs and set HTTP client/server timeouts.
- Rotate credentials; store only in Secrets or a vault; keep `.env.example` up to date.
