.PHONY: help build run test lint fmt tidy vendor clean docker-build docker-up docker-down docker-logs

PROJECT_NAME := gin-demo

GOCMD := go
GOBUILD := $(GOCMD) build
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod
GOFMT := gofmt
GOLINT := golangci-lint run

BINARY_DIR := bin
MAIN_PATH := cmd/main.go
BUILD_TARGET := $(BINARY_DIR)/$(PROJECT_NAME)

DOCKER_APP := gin-dev
DOCKER_BASE := gin-base:latest

help:
	@echo "Gin Demo 项目 Makefile"
	@echo ""
	@echo "Usage:"
	@echo "  make build          编译项目"
	@echo "  make run           运行项目"
	@echo "  make test          运行测试"
	@echo "  make test-coverage 运行测试并生成覆盖率报告"
	@echo "  make lint          代码检查"
	@echo "  make fmt           格式化代码"
	@echo "  make tidy          整理依赖"
	@echo "  make vendor        下载依赖到 vendor"
	@echo "  make clean         清理构建产物"
	@echo ""
	@echo "Docker:"
	@echo "  make docker-build  构建 Docker 镜像"
	@echo "  make docker-up     启动 Docker 服务"
	@echo "  make docker-down   停止 Docker 服务"
	@echo "  make docker-logs   查看 Docker 日志"
	@echo ""
	@echo "Ent:"
	@echo "  make ent-generate  生成 Ent 代码"
	@echo "  make ent-migrate   运行 Ent 迁移"

build:
	@echo "Building..."
	@mkdir -p $(BINARY_DIR)
	@$(GOBUILD) -mod=vendor -o $(BUILD_TARGET) $(MAIN_PATH)
	@echo "Build complete: $(BUILD_TARGET)"

run: build
	@echo "Running..."
	@./$(BUILD_TARGET)

test:
	@echo "Running tests..."
	@$(GOTEST) -mod=vendor ./...

test-coverage:
	@echo "Running tests with coverage..."
	@$(GOTEST) -mod=vendor -coverprofile=coverage.out ./...
	@$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

lint:
	@echo "Linting..."
	@$(GOLINT) ./...

fmt:
	@echo "Formatting code..."
	@$(GOFMT) -s -w .
	@echo "Format complete"

tidy:
	@echo "Tidying modules..."
	@$(GOMOD) tidy
	@$(GOMOD) vendor
	@echo "Tidy complete"

vendor:
	@echo "Downloading dependencies..."
	@$(GOMOD) download
	@$(GOMOD) vendor
	@echo "Vendor complete"

clean:
	@echo "Cleaning..."
	@rm -rf $(BINARY_DIR)
	@rm -f coverage.out coverage.html
	@echo "Clean complete"

ent-generate:
	@echo "Generating Ent code..."
	@cd ent && go generate ./...

ent-migrate:
	@echo "Running Ent migration..."
	@$(GOCMD) run entgo.io/ent/cmd/ent migrate diff ./ent/schema
	@$(GOCMD) run entgo.io/ent/cmd/ent migrate apply ./ent

docker-build:
	@echo "Building Docker images..."
	@docker-compose build

docker-build-base:
	@echo "Building base image..."
	@docker-compose build base

docker-build-app:
	@echo "Building app image..."
	@docker-compose build app

docker-up:
	@echo "Starting services..."
	@docker-compose up -d
	@echo "Services started"

docker-down:
	@echo "Stopping services..."
	@docker-compose down
	@echo "Services stopped"

docker-logs:
	@echo "Showing logs..."
	@docker-compose logs -f

docker-logs-app:
	@echo "Showing app logs..."
	@docker-compose logs -f app

docker-logs-clickhouse:
	@echo "Showing ClickHouse logs..."
	@docker-compose logs -f clickhouse

docker-exec:
	@docker-compose exec app bash

dev: docker-up
	@echo "Starting development environment..."
	@sleep 5
	@docker-compose exec app bash

docker-clean:
	@echo "Cleaning Docker..."
	@docker-compose down -v --rmi local
	@echo "Docker cleaned"
