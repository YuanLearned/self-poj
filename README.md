# AI Chat Application

A microservices-based AI chat application with Go backend and Python AI service.

## Architecture

```
┌─────────────┐     gRPC      ┌─────────────────┐
│   Go Gin    │ ───────────> │  Python AI      │
│   Backend   │              │  Service        │
│  (REST API) │              │ (OpenAI/Claude) │
└─────────────┘              └─────────────────┘
```

## Directory Structure

```
.
├── backend/              # Go backend service
│   ├── cmd/             # Application entry point
│   ├── handlers/        # HTTP handlers
│   ├── dal/             # Data access layer
│   ├── service/         # Business logic
│   ├── ent/             # Database models
│   ├── proto/           # gRPC protobuf files
│   └── ...
├── ai_service/          # Python AI service
│   ├── ai_server.py    # gRPC server implementation
│   └── requirements.txt
├── proto/               # Shared protobuf definitions
└── docker-compose.yml   # Container orchestration
```

## Quick Start

### Prerequisites

- Go 1.21+
- Python 3.10+
- Protocol Buffers compiler (protoc)

### Setup

1. **Generate gRPC code**

```bash
# Go backend
cd backend
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       ../proto/ai.proto

# Python AI service
cd ../ai_service
pip install -r requirements.txt
python -m grpc_tools.protoc -I../proto --python_out=. --grpc_python_out=. ../proto/ai.proto
```

2. **Start services**

```bash
# Terminal 1: Start AI service
cd ai_service
python ai_server.py

# Terminal 2: Start backend
cd backend
go run ./cmd/main.go
```

3. **Using Docker**

```bash
docker-compose up -d
```

## API Endpoints

### API Keys
- `POST /api/v1/apikeys` - Create API key
- `GET /api/v1/apikeys` - List API keys
- `GET /api/v1/apikeys/:id` - Get API key
- `PUT /api/v1/apikeys/:id` - Update API key
- `DELETE /api/v1/apikeys/:id` - Delete API key

### Models
- `POST /api/v1/models` - Create model
- `GET /api/v1/models` - List models
- `GET /api/v1/models/:id` - Get model
- `PUT /api/v1/models/:id` - Update model
- `DELETE /api/v1/models/:id` - Delete model

### Conversations
- `POST /api/v1/conversations` - Create conversation
- `GET /api/v1/conversations` - List conversations
- `GET /api/v1/conversations/:id` - Get conversation
- `PUT /api/v1/conversations/:id` - Update conversation
- `DELETE /api/v1/conversations/:id` - Delete conversation
- `GET /api/v1/conversations/:id/messages` - Get messages
- `POST /api/v1/conversations/:id/chat` - Send message

## Development

### Generate Code

```bash
make proto
```

### Run Tests

```bash
make test
```

### Run Linter

```bash
make lint
```

## Configuration

Environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| GRPC_ADDRESS | AI service gRPC address | localhost:50051 |
| SERVER_PORT | Backend HTTP port | 8080 |
| DATABASE_URL | SQLite database path | ./data/app.db |

## License

MIT
