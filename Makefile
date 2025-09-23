SHELL := /bin/bash

PKGS := ./...
AUTH := ./apps/auth
BACK := ./apps/backend

export GOPROXY := https://goproxy.cn,direct

.PHONY: setup build test lint fmt docker-build docker-push dev

setup:
	@echo "Installing tools..."
	@which golangci-lint >/dev/null 2>&1 || go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.58.2

build:
	@echo "Building auth and backend"
	@cd $(AUTH) && go build ./...
	@cd $(BACK) && go build ./...

test:
	@echo "Running tests with race and coverage"
	@cd $(AUTH) && go test ./internal/... -race -covermode=atomic -coverprofile=coverage.out
	@go tool cover -func=$(AUTH)/coverage.out | tail -n1

lint:
	@golangci-lint run ./...

fmt:
	@go fmt ./...
	@go mod tidy -e

docker-build:
	docker build -t ghcr.io/alibo/envoy-forwardauth-auth:$(TAG) apps/auth
	docker build -t ghcr.io/alibo/envoy-forwardauth-backend:$(TAG) apps/backend

docker-push:
	docker push ghcr.io/alibo/envoy-forwardauth-auth:$(TAG)
	docker push ghcr.io/alibo/envoy-forwardauth-backend:$(TAG)

dev:
	docker compose up --build
