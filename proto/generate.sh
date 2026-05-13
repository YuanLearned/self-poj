#!/bin/bash

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "Generating Go gRPC code..."
cd "$SCRIPT_DIR/../backend"
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
mkdir -p proto/pb
protoc --go_out=. --go_opt=module=gin-demo \
       --go-grpc_out=. --go-grpc_opt=module=gin-demo \
       -I../proto ../proto/ai.proto

echo "Generating Python gRPC code..."
cd "$SCRIPT_DIR/../ai_service"
python -m grpc_tools.protoc -I../proto --python_out=. --grpc_python_out=. ../proto/ai.proto

echo "Done!"
