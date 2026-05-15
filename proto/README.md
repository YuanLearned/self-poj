# Protocol Buffers & gRPC

This directory contains the gRPC service definitions for the AI service communication between the Go backend and Python AI service.

## Service Definition

The `ai.proto` file defines:

```protobuf
service AIService {
    rpc Chat(ChatRequest) returns (ChatResponse);
    rpc ChatStream(ChatRequest) returns (stream ChatStreamResponse);
}
```

## Generate Code

### Go Backend

```bash
cd backend
mkdir -p proto/pb

protoc --go_out=. --go_opt=module=gin-demo \
       --go-grpc_out=. --go-grpc_opt=module=gin-demo \
       -I../proto ../proto/ai.proto
```

Generated files: `backend/proto/pb/ai.pb.go`, `backend/proto/pb/ai_grpc.pb.go`

### Python AI Service

```bash
cd ai_service
python -m grpc_tools.protoc -I../proto --python_out=. --grpc_python_out=. ../proto/ai.proto
```

Generated files: `ai_service/ai_pb2.py`, `ai_service/ai_pb2_grpc.py`

### Using Makefile

```bash
# Generate all gRPC code
make proto

# Or individually
make proto-go       # Go only
make proto-python   # Python only
```

### Using Taskfile

```bash
task proto          # Generate all
task proto-go       # Go only
task proto-python   # Python only
```

### Using Scripts

**Linux/macOS:**
```bash
./proto/generate.sh
```

**Windows:**
```cmd
proto\generate.bat
```

## Prerequisites

| Tool | Install |
|------|---------|
| protoc | `apt install protobuf-compiler` or [GitHub releases](https://github.com/protocolbuffers/protobuf/releases) |
| protoc-gen-go | `go install google.golang.org/protobuf/cmd/protoc-gen-go@latest` |
| protoc-gen-go-grpc | `go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest` |
| grpcio-tools | `pip install grpcio-tools` |

## Messages

### ChatRequest
Sends a chat completion request to the AI service.

| Field | Type | Description |
|-------|------|-------------|
| model | string | Model name (e.g., gpt-4o, claude-sonnet-4-6) |
| provider | string | Provider: "openai", "anthropic", "deepseek" |
| api_key | string | Provider API key |
| base_url | string | Optional custom base URL |
| messages | Message[] | Conversation messages |
| parameters | map<string,string> | Additional model parameters |

### ChatResponse
Returns a complete chat completion.

| Field | Type | Description |
|-------|------|-------------|
| id | string | Response ID |
| object | string | Object type |
| created | int64 | Timestamp |
| model | string | Model used |
| choices | Choice[] | Generated choices |
| usage | Usage | Token usage |

### ChatStreamResponse
Streaming chunk for real-time responses.

| Field | Type | Description |
|-------|------|-------------|
| id | string | Chunk ID |
| done | bool | Whether this is the final chunk |

## After Updating ai.proto

1. Regenerate both Go and Python code: `make proto`
2. Verify builds: `make build` (backend), check Python imports
3. Update handler/service code if message fields changed
4. Commit the generated files
