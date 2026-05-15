#!/bin/bash

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "Generating Go gRPC code..."
cd "$SCRIPT_DIR/.."
mkdir -p proto/pb
protoc --go_out=. --go_opt=module=ai-chat \
       --go-grpc_out=. --go-grpc_opt=module=ai-chat \
       -Iproto proto/ai.proto

echo "Generating Python gRPC code..."
cd "$SCRIPT_DIR/../services/ai"
python -m grpc_tools.protoc -I../../proto --python_out=. --grpc_python_out=. ../../proto/ai.proto

echo "Done!"
