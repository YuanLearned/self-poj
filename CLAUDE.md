# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Development Commands

```bash
# Backend (from root)
go build -mod=vendor -o bin/server ./cmd/main.go  # Build
go run ./cmd/main.go                     # Run (port 18080)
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

# AI Service (cd services/ai)
pip install -r requirements.txt
python3 ai_server.py                     # Start gRPC server (port 50051)

# ClickHouse (Docker)
docker compose -f deploy/docker-compose.yml up -d clickhouse

# Proto (from root)
make proto                               # Generate all gRPC code

# Tests (cd tests)
python3 -m pytest                        # All tests (57)
python3 -m pytest api                    # REST API tests only (35)
python3 -m pytest e2e                    # Frontend E2E tests only (12)
python3 -m pytest grpc                   # gRPC service tests only (10)
```

## Architecture

Three-tier microservices application for AI chat:

```
React/Vite/TypeScript (web/)  --REST-->  Go/Gin/Ent (root)  --gRPC-->  Python (services/ai/)
                                              │
                                              │ SQL (async)
                                              ▼
                                    ClickHouse (Docker, :9000)
```

**Go backend** (root level, module `ai-chat`): Gin HTTP server on :18080. Uses Ent ORM with SQLite3 (`data/app.db`). Communicates with Python AI service via gRPC on :50051. HTTP logs written async to ClickHouse in Docker.

**Python AI service** (`services/ai/`): gRPC server on :50051 (native, not Docker). Provides unified interface (`AIService.Chat` / `ChatStream`) over OpenAI, Anthropic, DeepSeek. API keys stored in DB, passed per-request.

**React frontend** (`web/`): SPA with Ant Design 6 + Tailwind CSS 4, React Router 7. Vite proxy forwards `/api/v1` and `/health` to backend :18080. Dark theme.

**ClickHouse** (Docker): Columnar DB for structured logging. Tables: `http_logs`, `app_logs`, `error_logs`. Init SQL at `deploy/docker/clickhouse-init.sql`. 30-day TTL (90-day for errors).

## Deployment

| Service | Method | Port |
|---------|--------|------|
| ClickHouse | Docker | 9000, 8123 |
| AI Service | Native Python | 50051 |
| Backend | Native Go | 18080 |
| Frontend | Native Vite | 5173 |

## Key Patterns

### Error handling: code → errors → handlers chain

1. **`internal/code/`** — Define error codes via `RegisterCode(code, zhMsg, enMsg, httpStatus)`. Ranges: 1xxx=User, 2xxx=Product, 5xxx=System.
2. **`internal/errors/error.go`** — `AppError` struct: Code, Message, HTTPStatus, Stack, CausedBy, Fields. Builder: `FromCode(code).WithField(k,v).WithStack()`.
3. **`internal/errors/handler.go`** — Pre-built `throw.*` functions. Example: `throw.UserNotFoundError(c, fields...)`.
4. **`handlers/`** — Call DAL, check errors, delegate to `throw.*`. Never construct response JSON directly.

**Key rule**: Errors wrapped at handler level, not DAL. DAL returns raw `ent.NotFound` etc.

### Soft delete

All 6 Ent models use GORM-style soft delete via `deleted_at` field:
- `field.Time("deleted_at").Optional().Nillable()` — NULL = active
- Queries: `Where(x.DeletedAtIsNil())`
- Delete: `UpdateOneID(id).SetDeletedAt(time.Now()).Exec(ctx)`
- Unique fields (email, name) use partial index `WHERE deleted_at IS NULL`

### Response format

```json
{"code": 200, "message": "success", "data": {...}}
{"code": 1001, "message": "用户不存在", "error": "...", "fields": {...}, "stack": "..."}
```

### DAL pattern

```go
user, err := dal.User().Get(ctx, id)
users, total, err := dal.User().List(ctx, page, pageSize)
```

DAL returns raw Ent errors. Classification (`IsNotFound` etc.) in `internal/errors/classifier.go`.

### Vendor mode

Always build/test with `-mod=vendor`. After `go mod tidy`, run `go mod vendor` and commit separately.

## Test Structure

```
tests/
├── api/            # Backend REST API (pytest + requests) — 35 tests
│   ├── conftest.py # APIClient with auto-cleanup
│   ├── test_users.py / test_products.py / test_apikeys.py
│   ├── test_models.py / test_conversations.py
├── e2e/            # Frontend E2E (Playwright) — 12 tests
│   ├── conftest.py # browser + page fixtures
│   └── test_frontend.py
├── grpc/           # gRPC AI service direct — 10 tests
│   ├── conftest.py # grpc_stub + pb_modules
│   └── test_ai_service.py
└── conftest.py     # shared: backend_url, frontend_url, grpc_addr
```
