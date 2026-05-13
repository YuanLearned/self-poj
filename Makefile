.PHONY: all proto go python docker build up down clean test lint

all: proto go python

proto: proto-go proto-python

proto-go:
	@echo "Generating Go gRPC code..."
	cd backend && \
		mkdir -p proto/pb && \
		protoc --go_out=. --go_opt=module=gin-demo \
			   --go-grpc_out=. --go-grpc_opt=module=gin-demo \
			   -I../proto ../proto/ai.proto

proto-python:
	@echo "Generating Python gRPC code..."
	cd ai_service && \
		python -m grpc_tools.protoc -I../proto --python_out=. --grpc_python_out=. ../proto/ai.proto

go:
	@echo "Building Go backend..."
	cd backend && go build -o bin/server ./cmd/main.go

docker:
	@echo "Building Docker images..."
	docker-compose build

up:
	docker-compose up -d

down:
	docker-compose down

build:
	mkdir -p backend/bin
	cd backend && go build -o bin/server ./cmd/main.go

run-backend:
	cd backend && go run ./cmd/main.go

run-ai:
	cd ai_service && python ai_server.py

test:
	cd backend && go test ./...

lint:
	cd backend && golangci-lint run

clean:
	rm -rf backend/bin
	rm -f backend/proto/pb/*.go
	rm -f ai_service/*.pyc
	find ai_service -name "ai_pb2*.py" -delete

dev-backend:
	cd backend && air

dev-ai:
	cd ai_service && python ai_server.py
