SHELL := /bin/bash

COMPOSE_FILE := deploy/docker/docker-compose.yml

.PHONY: help
help:
	@echo "Available targets:"
	@echo "  bootstrap      Initialize local development dependencies"
	@echo "  infra-up       Start PostgreSQL, Redis, MinIO"
	@echo "  infra-down     Stop local infrastructure"
	@echo "  infra-logs     Show infrastructure logs"
	@echo "  fmt            Format Go code"
	@echo "  vet            Run go vet"
	@echo "  test           Run all Go tests"
	@echo "  tidy           Tidy Go modules"
	@echo "  run-gateway    Run api-gateway"
	@echo "  run-ingest     Run ingest-service"
	@echo "  run-record     Run record-service"
	@echo "  run-file       Run file-service"
	@echo "  run-audit      Run audit-service"

.PHONY: bootstrap
bootstrap:
	go work sync
	go mod tidy ./...

.PHONY: infra-up
infra-up:
	docker compose -f $(COMPOSE_FILE) up -d

.PHONY: infra-down
infra-down:
	docker compose -f $(COMPOSE_FILE) down

.PHONY: infra-logs
infra-logs:
	docker compose -f $(COMPOSE_FILE) logs -f

.PHONY: fmt
fmt:
	gofmt -w $$(find . -type f -name '*.go' -not -path './vendor/*')

.PHONY: vet
vet:
	go vet ./...

.PHONY: test
test:
	go test ./...

.PHONY: tidy
tidy:
	go mod tidy ./...

.PHONY: run-gateway
run-gateway:
	go run ./cmd/api-gateway

.PHONY: run-ingest
run-ingest:
	go run ./cmd/ingest-service

.PHONY: run-record
run-record:
	go run ./cmd/record-service

.PHONY: run-file
run-file:
	go run ./cmd/file-service

.PHONY: run-audit
run-audit:
	go run ./cmd/audit-service
