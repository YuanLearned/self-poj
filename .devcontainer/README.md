# Development Container

基于 Docker Compose 的容器化开发环境，提供完整的 Go + Python + Node.js 开发工具链。

## 快速开始

### 方式一：VS Code Dev Containers（推荐）

1. 安装 [VS Code](https://code.visualstudio.com/) 和 [Dev Containers 扩展](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers)
2. 在 VS Code 中打开项目文件夹
3. 按 `F1` → 选择 `Dev Containers: Reopen in Container`
4. 等待容器构建和启动完成

### 方式二：命令行

```bash
# 构建基础镜像（首次使用）
docker-compose build base

# 启动开发环境
docker-compose up -d

# 进入开发容器
docker-compose exec app bash

# 查看日志
docker-compose logs -f app

# 停止环境
docker-compose down
```

## 包含的服务

| 服务 | 端口 | 说明 |
|------|------|------|
| app | 8080, 5173 | 开发容器（Go + Vite） |
| clickhouse | 8123, 9000 | ClickHouse 日志数据库 |
| ai-service | 50051 | Python AI gRPC 服务 |

## 预装工具

### Go 工具链
| 工具 | 用途 |
|------|------|
| go 1.26 | Go 编译器 |
| delve | 调试器 |
| gopls | Language Server |
| golangci-lint | 代码检查 |
| staticcheck | 静态分析 |
| swag | Swagger 文档生成 |
| ent | Ent ORM 代码生成 |
| task | Taskfile 任务管理 |

### Python 工具
| 工具 | 用途 |
|------|------|
| python 3.14 | Python 解释器 |
| grpcio + grpcio-tools | gRPC 框架 |
| openai | OpenAI SDK |
| anthropic | Anthropic SDK |

### 前端工具
| 工具 | 用途 |
|------|------|
| node 22 | JavaScript 运行时 |
| pnpm | 包管理器 |

## 端口转发

| 端口 | 服务 | 访问方式 |
|------|------|----------|
| 8080 | Gin Server | http://localhost:8080 |
| 5173 | Vite Dev Server | http://localhost:5173 |
| 8123 | ClickHouse HTTP | http://localhost:8123 |
| 9000 | ClickHouse TCP | localhost:9000 |

## 容器内开发

```bash
# Go 后端
cd /workspace/backend
go run ./cmd/main.go        # 启动服务
go test ./...               # 运行测试
task test                   # 运行测试（使用 Taskfile）

# 前端
cd /workspace/web
pnpm dev                    # 启动 Vite 开发服务器
pnpm build                  # 生产构建

# AI 服务
cd /workspace/ai_service
python ai_server.py         # 启动 AI 服务

# 代码生成
task swagger                # 生成 Swagger 文档
task generate               # 生成 Ent 代码
task proto                  # 生成 gRPC 代码
```

## 调试

VS Code 已预配置调试环境：

1. 在 Go 代码中设置断点
2. 按 `F5` 启动调试（Delve）
3. 使用调试面板进行单步调试

## VS Code 扩展

容器启动时自动安装的扩展：

- **Go**: Go 语言支持（golang.go）
- **Docker**: Docker 支持（ms-azuretools.vscode-docker）
- **YAML**: YAML 格式支持（redhat.vscode-yaml）
- **GitLens**: Git 增强（eamodio.gitlens）
- **Prettier**: 代码格式化（esbenp.prettier-vscode）
- **ESLint**: 代码检查（dbaeumer.vscode-eslint）
- **EditorConfig**: 编辑器配置（editorconfig.editorconfig）

## VS Code 设置

容器内预配置的开发环境：

- Go 环境路径: `/go`
- 格式化工具: `gofmt`
- 代码检查: `golangci-lint`
- 保存时自动格式化: 开启
- 保存时自动整理导入: 开启
- 文件自动保存（1秒延迟）
- DevContainer 关闭时自动停止 compose

## 故障排除

### 容器构建失败

```bash
# 查看构建日志
docker-compose build --no-cache app

# 重建所有服务
docker-compose down && docker-compose up -d --build
```

### vendor 目录缺失

```bash
docker-compose exec app bash -c "cd /workspace/backend && go mod tidy && go mod vendor"
```

### 端口冲突

修改 `docker-compose.yml` 中的端口映射：

```yaml
ports:
  - "18080:8080"   # 将 8080 改为 18080
  - "15173:5173"   # 将 5173 改为 15173
```

### ClickHouse 连接失败

```bash
# 检查 ClickHouse 是否健康
docker-compose exec clickhouse clickhouse-client -u admin --password admin123

# 查看 ClickHouse 日志
docker-compose logs clickhouse
```

## 更多信息

- [Dev Containers 文档](https://code.visualstudio.com/docs/devcontainers/containers)
- [Go 官方文档](https://go.dev/doc/)
- [Gin 框架文档](https://gin-gonic.com/)
- [Ent ORM 文档](https://entgo.io/)
