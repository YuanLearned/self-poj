# Protocol Buffers

This directory contains gRPC service definitions for the AI service.

## Generate Go Code

```bash
cd backend
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       ../proto/ai.proto
```

## Generate Python Code

```bash
pip install grpcio-tools

cd ai_service
python -m grpc_tools.protoc -I../proto --python_out=. --grpc_python_out=. ../proto/ai.proto
```
