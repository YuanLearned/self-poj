.PHONY: all build build-backend build-web proto proto-go proto-python \
        run run-backend run-ai run-web dev dev-backend dev-ai dev-web \
        test test-backend lint lint-backend lint-web \
        docker-build docker-up docker-down \
        clean clean-backend clean-web help

# ============================================================
# Default target
# ============================================================

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# ============================================================
# Build targets
# ============================================================

all: build-backend ## Build everything

build: build-backend ## Build Go backend

build-backend: ## Build Go backend binary
	@echo "Building Go backend..."
	mkdir -p bin
	go build -mod=vendor -o bin/server ./cmd/main.go

build-web: ## Build web frontend
	@echo "Building web frontend..."
	cd web && pnpm install && pnpm build

# ============================================================
# Proto targets
# ============================================================

proto: proto-go proto-python ## Generate all gRPC/protobuf code

proto-go: ## Generate Go gRPC code
	@echo "Generating Go gRPC code..."
	mkdir -p proto/pb
	protoc --go_out=. --go_opt=module=ai-chat \
		   --go-grpc_out=. --go-grpc_opt=module=ai-chat \
		   -Iproto proto/ai.proto

proto-python: ## Generate Python gRPC code
	@echo "Generating Python gRPC code..."
	cd services/ai && \
		python -m grpc_tools.protoc -I../../proto --python_out=. --grpc_python_out=. ../../proto/ai.proto

# ============================================================
# Run targets
# ============================================================

run-backend: ## Start Go backend server
	go run ./cmd/main.go

run-ai: ## Start Python AI service
	cd services/ai && python ai_server.py

run-web: ## Start web dev server
	cd web && pnpm dev

# ============================================================
# Development targets (with hot reload)
# ============================================================

dev-backend: ## Start backend with hot reload (requires air)
	air

dev-ai: ## Start AI service
	cd services/ai && python ai_server.py

dev-web: ## Start web dev server with HMR
	cd web && pnpm dev

# ============================================================
# Test targets
# ============================================================

test: test-backend ## Run all tests

test-backend: ## Run Go tests
	go test -mod=vendor ./...

# ============================================================
# Lint targets
# ============================================================

lint: lint-backend ## Run all linters

lint-backend: ## Run Go linter
	golangci-lint run

lint-web: ## Run web linter
	cd web && pnpm lint

# ============================================================
# Docker targets
# ============================================================

docker-build: ## Build Docker images
	docker-compose -f deploy/docker-compose.yml build

docker-up: ## Start all Docker services
	docker-compose -f deploy/docker-compose.yml up -d

docker-down: ## Stop all Docker services
	docker-compose -f deploy/docker-compose.yml down

docker-logs: ## View Docker logs
	docker-compose -f deploy/docker-compose.yml logs -f

# ============================================================
# Cleanup targets
# ============================================================

clean: clean-backend clean-web ## Clean all build artifacts

clean-backend: ## Clean backend build artifacts
	rm -rf bin
	rm -f proto/pb/*.go
	rm -f data/app.db

clean-web: ## Clean web build artifacts
	rm -rf web/dist
	rm -rf web/node_modules/.vite

# ============================================================
# Utility targets
# ============================================================

tidy: ## Tidy Go dependencies and update vendor
	go mod tidy && go mod vendor

fmt: ## Format Go code
	go fmt ./...

vet: ## Run Go vet
	go vet ./...

swagger: ## Generate Swagger documentation
	swag init -g cmd/main.go -o docs

deps-backend: ## Download Go dependencies
	go mod download && go mod tidy && go mod vendor

deps-web: ## Install web dependencies
	cd web && pnpm install
