# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Development Commands

```bash
# Backend (cd backend)
go build -mod=vendor ./cmd/main.go       # Build
go run ./cmd/main.go                     # Run
go test -mod=vendor ./...                # All tests
go test -mod=vendor -run TestName ./...  # Single test
go fmt ./...                             # Format
go vet ./...                             # Static analysis
golangci-lint run                        # Full lint
swag init -g cmd/main.go -o docs         # Generate Swagger docs

# Frontend (cd web)
pnpm install                             # Install deps
pnpm dev                                 # Dev server (port 5173)
pnpm build                               # Production build
pnpm lint                                # ESLint

# AI Service (cd ai_service)
pip install -r requirements.txt
python ai_server.py                      # Start gRPC server (port 50051)

# Docker
docker-compose up -d                     # Dev environment (app + clickhouse + ai-service)
docker-compose --profile production up -d  # Production (backend + ai-service)

# Proto (from root)
make proto                               # Generate all gRPC code
```

## Architecture

Three-tier microservices application for AI chat:

```
React/Vite/TypeScript (web/)  --REST-->  Go/Gin/Ent (backend/)  --gRPC-->  Python (ai_service/)
```

**Go backend** (`backend/`, module `gin-demo`): Gin HTTP server on :8080. Uses Ent ORM with SQLite3 for persistence. Communicates with the Python AI service via gRPC for chat completions. ClickHouse is used asynchronously for structured HTTP/error/application logging.

**Python AI service** (`ai_service/`): gRPC server on :50051. Provides a unified interface (`AIService.Chat` and `AIService.ChatStream`) over OpenAI, Anthropic, and DeepSeek providers. Receives API keys per-request from the backend (keys are stored in the `apikeys` table).

**React frontend** (`web/`): SPA with Ant Design 6 + Tailwind CSS 4. Uses React Router 7 with a sidebar layout. API calls go through Axios with `/api/v1` base URL proxied to the Go backend. Dark theme by default.

## Key Patterns

### Error handling: code → errors → handlers chain

Errors flow through a layered system:

1. **`internal/code/`** — Define error codes with `RegisterCode(code, zhMsg, enMsg, httpStatus)`. Codes are grouped by range (1xxx=User, 2xxx=Product, 5xxx=System).
2. **`internal/errors/error.go`** — `AppError` struct with Code, Message, HTTPStatus, Stack, CausedBy, Fields. Builder pattern: `FromCode(code).WithField(k,v).WithStack()`.
3. **`internal/errors/handler.go`** — Pre-built `throw.*` functions that create the AppError, log it, and write JSON response via gin.Context. Examples: `throw.UserNotFoundError(c, fields...)`, `throw.WrapUserQueryError(c, err)`.
4. **`handlers/`** — Handlers call DAL, check errors, and delegate to `throw.*` functions. They do NOT construct response JSON directly — that's done by `internal/response/`.

**Key rule**: Errors are wrapped at the handler level, not in the DAL. The DAL returns raw `ent.NotFound` etc.; handlers classify and wrap them.

### Response format

All API responses use the same JSON envelope defined in `internal/response/response.go`:

```json
{"code": 200, "message": "success", "data": {...}}
{"code": 1001, "message": "用户不存在", "error": "...", "fields": {"user_id": "x"}, "stack": "..."}
```

Handler functions use `response.Created(c, data, msg)`, `response.Success(c, data)`, or delegate to `throw.*` for errors.

### DAL pattern

Data access layer (`dal/`) wraps Ent client calls. Each DAL file returns a struct with method chaining:

```go
user, err := dal.User().Get(ctx, id)
users, total, err := dal.User().List(ctx, page, pageSize)
```

DAL methods return raw Ent errors. Classification (`IsNotFound`, `IsDuplicateKey`) happens in `internal/errors/classifier.go`.

### Bootstrap initialization

`bootstrap/bootstrap.go` orchestrates startup: LoadConfig → InitI18n → InitDatabase → InitLogger → InitAIService. Each step appends cleanup functions. The bootstrap struct is passed to `router.SetupRouter(app.GetConfig())` which wires all routes.

### Logging

HTTP requests are logged by `middleware/logger.go` (Gin middleware). Logs are written to stdout as JSON AND asynchronously buffered and written to ClickHouse via `internal/logger/service.go`. Paths matching `filtered_paths` or `filtered_prefix` (config.yaml) are excluded. ClickHouse tables (`http_logs`, `app_logs`, `error_logs`) are created by `.devcontainer/docker/clickhouse/init.sql` with 30-day TTL (90-day for errors).

### ID generation

`internal/idgen/` provides UUID v7 (default, via `idgen.NewUUID()`) and Snowflake (requires `idgen.InitSnowflake(nodeID)` first). UUID v7 is time-sortable.

### API versioning

All REST endpoints under `/api/v1/`. Swagger UI at `/swagger/index.html` (generated from handler godoc comments via `swag init`).

## Vendor mode

Dependencies are vendored under `backend/vendor/`. Always build/test with `-mod=vendor`. After `go mod tidy`, run `go mod vendor` and commit vendor changes separately from feature changes.
