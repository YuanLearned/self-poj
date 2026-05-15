# AI Chat Application

A full-stack microservices-based AI chat application with Go backend, Python AI service, and React/TypeScript frontend.

## Architecture

```
┌──────────────────┐     HTTP/REST      ┌──────────────────┐     gRPC      ┌──────────────────┐
│  React/TypeScript │ ────────────────> │   Go Gin Backend │ ───────────> │  Python AI       │
│   Web Frontend    │                   │   (REST API)     │              │  Service         │
│   (Vite + Antd)   │                   │   Port: 8080     │              │  Port: 50051     │
└──────────────────┘                    └────────┬─────────┘              └──────────────────┘
                                                 │
                                                 │ SQL
                                                 ▼
                                        ┌──────────────────┐
                                        │    SQLite3       │
                                        │   (Ent ORM)      │
                                        └──────────────────┘
                                                 │
                                                 │ Async
                                                 ▼
                                        ┌──────────────────┐
                                        │   ClickHouse     │
                                        │   (Logging)      │
                                        └──────────────────┘
```

## Tech Stack

| Layer | Technology |
|-------|-----------|
| **Backend** | Go 1.26 + Gin + Ent ORM |
| **Database** | SQLite3 (primary), ClickHouse (logging) |
| **AI Service** | Python 3.10+ gRPC (OpenAI / Anthropic / DeepSeek) |
| **Frontend** | React 19 + TypeScript 6 + Vite 8 |
| **UI** | Ant Design 6 + Tailwind CSS 4 |
| **API Docs** | Swagger / OpenAPI |
| **Logging** | ClickHouse (Docker) |
| **Testing** | pytest + requests + Playwright |
| **Dev Tools** | Docker, VS Code Dev Containers, Taskfile |

## Directory Structure

```
.
├── cmd/                 # Application entry point
├── config/              # Configuration management
├── bootstrap/           # Application initialization
├── router/              # Route definitions
├── handlers/            # HTTP handlers
├── dal/                 # Data access layer
├── service/             # Business logic (gRPC AI client)
├── internal/            # Private packages
│   ├── code/            # Error code definitions
│   ├── database/        # Database connection
│   ├── errors/          # Error handling
│   ├── i18n/            # Internationalization
│   ├── idgen/           # ID generator (UUID v7, Snowflake)
│   ├── logger/          # Logging (ClickHouse)
│   └── response/        # Unified response
├── middleware/           # HTTP middleware
├── ent/                 # Ent ORM generated code
├── docs/                # Swagger documentation
├── proto/               # Shared protobuf definitions
│   └── pb/              # Generated Go gRPC code
├── services/            # Other services
│   └── ai/              # Python AI gRPC service
│       ├── ai_server.py
│       └── requirements.txt
├── web/                 # React frontend
│   ├── src/
│   │   ├── api/         # API client modules
│   │   ├── components/  # Reusable components
│   │   ├── pages/       # Page components
│   │   ├── types/       # TypeScript type definitions
│   │   └── context/     # React context
│   └── package.json
├── deploy/              # Deployment configuration
│   ├── docker/          # Dockerfiles
│   └── docker-compose.yml
├── .devcontainer/       # VS Code Dev Container config
├── vendor/              # Go vendored dependencies
├── go.mod / go.sum      # Go module files
├── config.yaml          # Application configuration
├── Makefile             # Build tasks
├── Taskfile.yml         # Development tasks
└── PROJECT_STANDARDS.md # Development standards
```

## Quick Start

### Prerequisites

- Go 1.26+
- Python 3.10+
- Node.js 20+ / pnpm
- Protocol Buffers compiler (protoc)
- Docker & Docker Compose (optional)

### Setup

**1. Clone and configure**

```bash
git clone <repo-url>
cd owner_poj
cp config.example.yaml config.yaml
# Edit config.yaml with your settings
```

**2. Generate gRPC code**

```bash
make proto
```

**3. Start services**

```bash
# Terminal 1: AI Service
cd services/ai
pip install -r requirements.txt
python ai_server.py

# Terminal 2: Go Backend
go run ./cmd/main.go

# Terminal 3: Web Frontend
cd web
pnpm install
pnpm dev
```

**4. Start ClickHouse (Docker)**

```bash
docker compose -f deploy/docker-compose.yml up -d clickhouse
```

### Access

- Frontend: http://localhost:5173
- Backend API: http://localhost:18080
- Swagger UI: http://localhost:18080/swagger/index.html
- ClickHouse HTTP: http://localhost:8123

## API Endpoints

### Dashboard
| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/dashboard/stats` | Dashboard statistics |

### Users
| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/users` | Create user |
| GET | `/api/v1/users` | List users |
| GET | `/api/v1/users/:id` | Get user |
| PUT | `/api/v1/users/:id` | Update user |
| DELETE | `/api/v1/users/:id` | Delete user |

### Products
| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/products` | Create product |
| GET | `/api/v1/products` | List products |
| GET | `/api/v1/products/:id` | Get product |
| PUT | `/api/v1/products/:id` | Update product |
| DELETE | `/api/v1/products/:id` | Delete product |

### API Keys
| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/apikeys` | Create API key |
| GET | `/api/v1/apikeys` | List API keys |
| GET | `/api/v1/apikeys/:id` | Get API key |
| PUT | `/api/v1/apikeys/:id` | Update API key |
| DELETE | `/api/v1/apikeys/:id` | Delete API key |

### AI Models
| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/models` | Create model config |
| GET | `/api/v1/models` | List models |
| GET | `/api/v1/models/:id` | Get model |
| PUT | `/api/v1/models/:id` | Update model |
| DELETE | `/api/v1/models/:id` | Delete model |

### Conversations
| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/conversations` | Create conversation |
| GET | `/api/v1/conversations` | List conversations |
| GET | `/api/v1/conversations/:id` | Get conversation |
| PUT | `/api/v1/conversations/:id` | Update conversation |
| DELETE | `/api/v1/conversations/:id` | Delete conversation |
| GET | `/api/v1/conversations/:id/messages` | Get messages |
| POST | `/api/v1/conversations/:id/chat` | Send message |

### Logs
| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/logs` | Query logs |
| GET | `/api/v1/logs/request/:request_id` | Logs by request ID |
| GET | `/api/v1/logs/trace/:trace_id` | Logs by trace ID |
| GET | `/api/v1/logs/errors` | Error logs |

### System
| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| GET | `/api/v1/hello` | Hello world |
| GET | `/api/v1/codes` | Error codes |
| GET | `/api/v1/codes/export` | Export error codes |
| GET | `/swagger/*any` | Swagger UI |

## AI Providers

The AI service supports the following providers:

| Provider | Models |
|----------|--------|
| **OpenAI** | GPT-4o, GPT-4, GPT-3.5 |
| **Anthropic** | Claude Opus, Claude Sonnet, Claude Haiku |
| **DeepSeek** | DeepSeek-V3, DeepSeek-R1 |

Configure provider and model via the `/api/v1/models` and `/api/v1/apikeys` endpoints.

## Configuration

Copy `config.example.yaml` to `config.yaml` and adjust:

```yaml
server:
  address: ":8080"
  mode: "debug"           # debug | release | test
  read_timeout: 30
  write_timeout: 30
  idle_timeout: 60

database:
  driver: "sqlite3"
  dsn: "file:ent?mode=memory&cache=shared&_fk=1"

grpc:
  address: "localhost:50051"

log:
  enabled: true
  level: "info"
  clickhouse:
    host: "localhost"
    port: 9000
    user: "admin"
    password: "admin123"
    database: "gin_logs"
```

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `GRPC_ADDRESS` | AI service gRPC address | `localhost:50051` |
| `SERVER_ADDRESS` | Backend HTTP port | `:8080` |
| `GIN_MODE` | Gin run mode | `debug` |
| `DATABASE_URL` | SQLite database path | `./data/app.db` |
| `CLICKHOUSE_HOST` | ClickHouse host | `localhost` |
| `CLICKHOUSE_PORT` | ClickHouse port | `9000` |
| `CLICKHOUSE_USER` | ClickHouse user | `admin` |
| `CLICKHOUSE_PASSWORD` | ClickHouse password | `admin123` |
| `CLICKHOUSE_DATABASE` | ClickHouse database | `gin_logs` |

## Development

### VS Code Dev Containers (recommended)

1. Install the [Dev Containers](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers) extension
2. Open the project in VS Code
3. Press `F1` → `Dev Containers: Reopen in Container`

### Taskfile

```bash
task build           # Build all
task run             # Start dev server
task test            # Run tests
task swagger         # Generate Swagger docs
task fmt             # Format code
task tidy            # Tidy dependencies + vendor
task docker:up       # Start Docker services
task docker:down     # Stop Docker services
task all             # Full build cycle
```

### Makefile

```bash
make proto           # Generate gRPC code
make build           # Build Go backend
make test            # Run tests
make lint            # Run linter
make dev-backend     # Backend with hot reload
make up              # Start all Docker services
make down            # Stop all Docker services
make clean           # Clean build artifacts
```

### Manual

```bash
# Go Backend
go run ./cmd/main.go                    # Run
go build -o bin/server ./cmd/main.go    # Build
go test ./...                           # Test

# Python AI Service
cd services/ai
pip install -r requirements.txt
python ai_server.py

# Web Frontend
cd web
pnpm install
pnpm dev             # Dev server (port 5173)
pnpm build           # Production build
pnpm lint            # Lint

# Proto
protoc --go_out=. --go_opt=module=ai-chat \
       --go-grpc_out=. --go-grpc_opt=module=ai-chat \
       -I../proto ../proto/ai.proto
```

## Deployment Architecture

| Service | Method | Port |
|---------|--------|------|
| ClickHouse | Docker | 9000 (TCP), 8123 (HTTP) |
| Python AI | Native | 50051 (gRPC) |
| Go Backend | Native | 18080 (HTTP) |
| React Frontend | Native Vite | 5173 |

```bash
# Start ClickHouse
docker compose -f deploy/docker-compose.yml up -d clickhouse

# Start AI Service
cd services/ai && python3 ai_server.py

# Start Backend
go run ./cmd/main.go

# Start Frontend
cd web && pnpm dev
```

## Testing

```bash
cd tests
python3 -m pytest          # All 57 tests
python3 -m pytest api      # REST API (35)
python3 -m pytest e2e      # Frontend E2E (12)
python3 -m pytest grpc     # gRPC service (10)
```

# View logs
docker compose -f deploy/docker-compose.yml logs -f clickhouse

# Stop
docker compose -f deploy/docker-compose.yml down
```

### Services

| Service | Port | Description |
|---------|------|-------------|
| clickhouse | 9000, 8123 | ClickHouse DB (Docker) |
| ai-server | 50051 | Python AI gRPC (native) |
| backend | 18080 | Go Gin REST API (native) |
| frontend | 5173 | Vite dev server (native) |

## Documentation

- API Docs (Swagger UI): `http://localhost:8080/swagger/index.html`
- Development Standards: [PROJECT_STANDARDS.md](PROJECT_STANDARDS.md)

## License

MIT
