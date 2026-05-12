# Gin + Ent 项目开发规范

## 1. 代码风格规范

### 1.1 命名规范

| 类型 | 规范 | 示例 |
|------|------|------|
| 包名 | 小写单词，单数形式，无下划线 | `package handler` |
| 文件名 | 小写字母，下划线分隔 | `user_handler.go` |
| 结构体 | 驼峰命名，名词形式 | `type UserService` |
| 变量名 | 驼峰命名，具有描述性 | `userCount`, `isValid` |
| 常量名 | 驼峰或全大写下划线 | `MaxRetryCount`, `HTTP_OK` |
| 接口名 | 名词/动词 + `er` 后缀 | `Reader`, `Writer` |
| 错误变量 | `Err` 前缀 | `ErrUserNotFound` |

### 1.2 代码格式

- 使用 `go fmt` 格式化代码
- 使用 `gofmt` 或 IDE 自动格式化
- 导入分组：标准库 → 第三方库 → 内部包
- 保持代码简洁，避免不必要的复杂性

```go
import (
    // 标准库
    "context"
    "fmt"
    "time"

    // 第三方库
    "github.com/gin-gonic/gin"
    "github.com/spf13/viper"

    // 内部包（按导入路径字母排序）
    "gin-demo/handlers"
    "gin-demo/internal/code"
)
```

### 1.3 注释规范

- 公共 API 必须添加注释
- 注释应清晰说明函数用途、参数和返回值
- 避免无意义的注释
- 使用中文注释，英文注释均可

```go
// Package config handles application configuration management.
package config

// Config holds all application configuration settings.
type Config struct {
    Server ServerConfig
}
```

## 2. 项目结构

```
gin-demo/
├── cmd/                    # 应用程序入口
│   └── main.go
├── config/                 # 配置管理
│   └── config.go
├── internal/               # 私有应用程序代码
│   ├── code/              # 错误码定义
│   │   ├── code.go        # 错误码基础定义
│   │   ├── registry.go    # 错误码注册表
│   │   ├── user_code.go   # 用户错误码
│   │   ├── product_code.go # 产品错误码
│   │   └── param_code.go  # 参数错误码
│   ├── config/            # 配置加载
│   ├── database/          # 数据库连接
│   ├── errors/            # 错误处理
│   │   ├── error.go       # AppError 定义
│   │   ├── handler.go     # 错误包装函数
│   │   ├── classifier.go  # 错误分类器
│   │   ├── helpers.go     # 错误辅助函数
│   │   └── logger.go      # 错误日志
│   ├── i18n/              # 国际化
│   ├── idgen/             # ID 生成器
│   ├── logger/            # 日志系统
│   │   ├── clickhouse.go  # ClickHouse 客户端
│   │   ├── models.go      # 日志模型
│   │   └── service.go     # 日志服务
│   └── response/          # 统一响应
├── dal/                    # 数据访问层
│   ├── user_dal.go
│   └── product_dal.go
├── handlers/               # HTTP 处理器
│   ├── user.go
│   ├── product.go
│   ├── codes.go
│   ├── log.go
│   └── health.go
├── middleware/             # 中间件
│   └── logger.go
├── router/                 # 路由配置
│   └── router.go
├── bootstrap/              # 应用初始化
│   └── bootstrap.go
├── ent/                    # Ent ORM
│   ├── schema/            # 实体定义
│   ├── client.go
│   └── generate.go
├── .devcontainer/          # 容器开发配置
├── docs/                   # 文档
├── Makefile               # 构建脚本
├── Taskfile.yml           # 任务管理
└── README.md              # 项目说明
```

### 2.1 目录职责

| 目录 | 职责 |
|------|------|
| `cmd/` | 应用程序入口 |
| `config/` | 配置管理 |
| `internal/` | 私有内部包 |
| `dal/` | 数据访问层（封装 Ent 查询） |
| `handlers/` | HTTP 请求处理 |
| `middleware/` | HTTP 中间件 |
| `router/` | 路由定义 |
| `bootstrap/` | 应用初始化 |
| `ent/` | Ent ORM 实体 |

## 3. 测试规范

### 3.1 测试要求

**每次代码修改后必须执行以下测试步骤：**

```bash
# 编译测试
go build -mod=vendor ./cmd

# 单元测试
go test -mod=vendor ./...

# 格式化
go fmt ./...
```

### 3.2 测试文件命名

- 测试文件命名：`*_test.go`
- 测试函数命名：`Test<被测函数名>`

```go
func TestHelloWorld(t *testing.T) {
    // 测试逻辑
}
```

## 4. 依赖管理规范

### 4.1 Vendor 模式

- **必须使用 vendor 目录管理依赖**
- 新增依赖后必须执行：`go mod vendor`
- 禁止直接修改 vendor 目录内容

### 4.2 依赖更新流程

1. 使用 `go get <package>` 添加新依赖
2. 执行 `go mod tidy` 整理依赖
3. 执行 `go mod vendor` 更新 vendor 目录
4. **单独提交** `go.mod`、`go.sum` 和 `vendor/` 目录

## 5. ID 生成规范

### 5.1 主键策略

- **默认使用 UUID v7**：基于时间戳的 UUID，支持分布式排序
- **特殊场景使用雪花算法**：适用于需要递增 ID 的场景

### 5.2 使用方式

```go
// 默认使用 UUID v7
id := idgen.NewUUID()

// 使用雪花算法（特殊场景）
snowflakeID := idgen.NewSnowflakeID()
```

## 6. 错误处理规范

### 6.1 错误架构

```
Error 创建（Handler/DAL 层）
    ↓
AppError 结构
    ├─ Code: 错误码
    ├─ Message: 错误信息
    ├─ HTTPStatus: HTTP 状态码
    ├─ Stack: 调用栈
    ├─ CausedBy: 原始错误
    └─ Fields: 扩展字段
```

### 6.2 错误码体系

| 范围 | 业务 | 说明 |
|------|------|------|
| 1001-1999 | User | 用户相关错误 |
| 2001-2999 | Product | 产品相关错误 |
| 3001-3999 | Order | 订单相关错误 |
| 5001-5999 | System | 通用错误 |

### 6.3 错误码定义

```go
// internal/code/user_code.go
package code

func init() {
    RegisterCode(UserNotFound, "User not found", "用户不存在", 404)
}

// internal/handlers/user.go
func GetUser(c *gin.Context) {
    user, err := dal.User().GetUserByID(ctx, id)
    if err != nil {
        if errors.IsNotFound(err) {
            throw.UserNotFoundError(c)
        }
        throw.UserQueryError(c, err)
    }
}
```

### 6.4 错误包装位置

**关键原则：错误由最上层（handlers）统一包装**

```go
// handlers/user.go - 错误在 Handler 层包装
func GetUser(c *gin.Context) {
    defer throw.Recover(c)

    id := c.Param("id")
    user, err := dal.User().Get(c.Request.Context(), id)
    if err != nil {
        if dal.IsNotFound(err) {
            throw.UserNotFoundError(c, "user_id", id)
        }
        throw.WrapUserQueryError(c, err)
    }

    throw.Ok(c, user)
}
```

**优势：**
- Handler 层清晰了解业务上下文
- 错误包装逻辑集中管理
- 避免 DAL 层过于臃肿

### 6.5 错误分类器

```go
// internal/errors/classifier.go
func IsNotFound(err error) bool
func IsDuplicateKey(err error) bool
func IsTimeout(err error) bool
func IsValidationError(err error) bool
func IsUnauthorized(err error) bool
func IsForbidden(err error) bool
```

### 6.6 预定义错误包装函数

```go
// internal/errors/handler.go
throw.UserNotFoundError(c, fields...)
throw.UserCreateError(c, err)
throw.UserQueryError(c, err)
throw.UserUpdateError(c, err)
throw.UserDeleteError(c, err)

throw.ProductNotFoundError(c, fields...)
throw.ProductCreateError(c, err)
// ...
```

## 7. 日志系统规范

### 7.1 日志架构

```
HTTP 请求
    ↓
Gin 中间件
    ├─ 1. 打印到 stdout (JSON)
    └─ 2. 异步写入 ClickHouse
            ↓
    ├─ http_logs      (所有HTTP请求)
    ├─ app_logs       (应用日志)
    └─ error_logs     (错误日志)
```

### 7.2 日志表结构

**http_logs** - HTTP 请求日志
- id, timestamp, level, method, path
- status_code, latency, client_ip, user_agent
- request_id, request_body, response_body
- error_message, user_id, error_code
- trace_id, span_id, service_name, environment

**error_logs** - 错误日志
- id, timestamp, error_code, error_message
- stack_trace, context, request_id
- trace_id, service_name

**app_logs** - 应用日志
- id, timestamp, level, message
- caller, stack_trace, fields
- service_name

### 7.3 日志配置

```yaml
log:
  enabled: true
  level: "info"
  service_name: "gin-app"
  environment: "development"
  async_buffer_size: 1000
  filtered_paths:
    - "/health"
  filtered_prefix:
    - "/api/v1/codes"
  clickhouse:
    host: "localhost"
    port: 9000
    user: "admin"
    password: "admin123"
    database: "gin_logs"
```

## 8. API 设计规范

### 8.1 URL 规范

- 使用 RESTful 风格
- URL 路径使用小写和连字符
- 版本控制：`/api/v1/`

### 8.2 HTTP 方法

| 方法 | 用途 | 示例 |
|------|------|------|
| GET | 查询 | `GET /api/v1/users/:id` |
| POST | 创建 | `POST /api/v1/users` |
| PUT | 更新 | `PUT /api/v1/users/:id` |
| DELETE | 删除 | `DELETE /api/v1/users/:id` |

### 8.3 响应格式

```json
{
    "code": 0,
    "message": "success",
    "data": {}
}
```

错误响应：
```json
{
    "code": 1001,
    "message": "用户不存在",
    "data": null,
    "stack": "..."
}
```

## 9. Swagger/OpenAPI 文档规范

### 9.1 工具依赖

项目使用以下工具生成和展示 API 文档：

| 工具 | 用途 | 安装方式 |
|------|------|----------|
| `swag` | 从注释生成 Swagger 文档 | `go install github.com/swaggo/swag/cmd/swag@latest` |
| `gin-swagger` | Gin 框架的 Swagger 中间件 | `go get github.com/swaggo/gin-swagger` |
| `swaggo/files` | Swagger UI 文件 | `go get github.com/swaggo/files` |

### 9.2 项目级注释

在 `cmd/main.go` 中添加项目级 Swagger 注释：

```go
// @title Gin Demo API
// @version 1.0
// @description 这是一个基于 Gin 框架的示例 API 项目
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /
// @schemes http
func main() {
    // ...
}
```

### 9.3 Handler 函数注释

每个 API Handler 函数必须添加完整的 Swagger 注释：

```go
// CreateUser godoc
// @Summary 创建新用户
// @Description 创建一个新的用户账号
// @Tags users
// @Accept json
// @Produce json
// @Param user body CreateUserRequest true "用户信息"
// @Success 201 {object} response.Response "创建成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/users [post]
func CreateUser(c *gin.Context) {
    // ...
}
```

### 9.4 注释标签说明

| 标签 | 说明 | 示例 |
|------|------|------|
| `@Summary` | API 简短描述 | `@Summary 创建新用户` |
| `@Description` | API 详细描述 | `@Description 创建一个新的用户账号` |
| `@Tags` | API 分组标签 | `@Tags users` |
| `@Accept` | 接受的请求类型 | `@Accept json` |
| `@Produce` | 响应类型 | `@Produce json` |
| `@Param` | 参数定义 | `@Param id path string true "用户ID"` |
| `@Success` | 成功响应 | `@Success 200 {object} response.Response` |
| `@Failure` | 失败响应 | `@Failure 400 {object} response.Response` |
| `@Router` | 路由定义 | `@Router /api/v1/users [post]` |

### 9.5 参数定义格式

`@Param` 格式：`@Param <参数名> <位置> <类型> <是否必填> <描述>`

**位置类型：**
- `path` - 路径参数：`/users/:id`
- `query` - 查询参数：`?page=1&size=10`
- `header` - 请求头参数
- `body` - 请求体参数
- `formData` - 表单数据

**示例：**

```go
// 路径参数
// @Param id path string true "用户ID"

// 查询参数
// @Param page query int false "页码"
// @Param size query int false "每页条数"

// 请求体参数
// @Param user body CreateUserRequest true "用户信息"
```

### 9.6 响应定义格式

`@Success` 和 `@Failure` 格式：`@<标签> <状态码> {<类型>} <数据类型> <描述>`

**示例：**

```go
// 成功响应
// @Success 200 {object} response.Response "成功"
// @Success 201 {object} response.Response "创建成功"

// 失败响应
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 404 {object} response.Response "资源不存在"
// @Failure 500 {object} response.Response "服务器内部错误"
```

### 9.7 文档生成

**生成 Swagger 文档：**

```bash
# 在项目根目录执行
swag init -g cmd/main.go -o docs
```

**参数说明：**
- `-g` - 指定主入口文件
- `-o` - 指定输出目录

**生成的文件：**
- `docs/docs.go` - Swagger 文档 Go 文件
- `docs/swagger.json` - Swagger JSON 格式
- `docs/swagger.yaml` - Swagger YAML 格式

### 9.8 路由配置

在 `router/router.go` 中添加 Swagger UI 路由：

```go
import (
    "github.com/gin-gonic/gin"
    swaggerFiles "github.com/swaggo/files"
    ginSwagger "github.com/swaggo/gin-swagger"
    
    _ "gin-demo/docs" // 必须导入生成的 docs 包
)

func SetupRouter(cfg *config.Config) *gin.Engine {
    r := gin.New()
    
    // ... 其他路由配置 ...
    
    // Swagger UI 路由
    r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
    
    return r
}
```

### 9.9 访问 Swagger UI

启动服务后，在浏览器中访问：

```
http://localhost:8080/swagger/index.html
```

### 9.10 文档更新流程

**每次修改 API 后必须：**

1. 更新 Handler 函数的 Swagger 注释
2. 重新生成文档：`swag init -g cmd/main.go -o docs`
3. 重启服务验证文档是否正确
4. 将 `docs/` 目录的变更提交到版本控制

### 9.11 最佳实践

- **所有公共 API 必须有 Swagger 注释**
- **注释使用中文**，与项目保持一致
- **参数和响应必须完整定义**，包括类型和描述
- **使用 tags 对 API 进行分组**（如 users、products、logs）
- **定期更新文档**，确保与代码同步
- **复杂的请求/响应结构体**应该有字段注释

## 10. 配置管理规范

### 10.1 配置文件

使用 YAML 配置文件 + Viper 管理：

```yaml
# config.yaml
server:
  address: ":8080"
  mode: "debug"

database:
  driver: "sqlite3"
  dsn: "file:ent?mode=memory&cache=shared&_fk=1"

log:
  # 日志配置
```

### 10.2 环境变量

- 服务地址：`SERVER_ADDRESS`（默认：`:8080`）
- 运行模式：`GIN_MODE`（可选：`debug`、`release`、`test`）

## 11. 容器开发规范

### 11.1 开发环境

使用 **Docker** + **VS Code Remote-Containers** 进行容器化开发。

### 11.2 配置文件

| 文件 | 说明 |
|------|------|
| `.devcontainer/docker-compose.yml` | Docker Compose 配置 |
| `.devcontainer/docker/base/Dockerfile` | 基础镜像 |
| `.devcontainer/docker/app/Dockerfile` | 应用镜像 |
| `.devcontainer/devcontainer.json` | Dev Container 配置 |
| `.devcontainer/docker/clickhouse/init.sql` | ClickHouse 初始化 |

### 11.3 快速开始

**方式一：VS Code Dev Containers（推荐）**

1. 安装 [Dev Containers 扩展](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers)
2. 打开项目，按 `F1` → `Dev Containers: Reopen in Container`
3. 等待容器启动后即可开始开发

**方式二：命令行**

```bash
# 启动基础服务
docker-compose up -d

# 进入开发容器
docker-compose exec app bash
```

## 12. Git 提交规范

### 12.1 提交信息格式

```
<type>(<scope>): <subject>

[Body]

[Footer]
```

### 12.2 Type 类型

| Type | 说明 |
|------|------|
| feat | 新功能 |
| fix | Bug 修复 |
| docs | 文档更新 |
| style | 代码格式（不影响功能） |
| refactor | 重构（不影响功能） |
| perf | 性能优化 |
| test | 测试相关 |
| build | 构建相关 |
| ci | CI/CD 相关 |
| chore | 其他维护工作 |
| revert | 回滚 |

### 12.3 Scope 范围

| Scope | 说明 |
|-------|------|
| api | API 接口 |
| config | 配置相关 |
| db | 数据库相关 |
| log | 日志相关 |
| error | 错误处理 |
| i18n | 国际化 |
| middleware | 中间件 |
| handler | 处理器 |
| dal | 数据访问层 |
| schema | Ent Schema |
| docker | Docker 相关 |
| swagger | Swagger 文档相关 |

### 12.4 提交示例

```bash
# ✅ 好示例
feat(api): 添加用户查询接口
fix(db): 修复连接池泄漏问题
docs: 更新 README 文档
refactor(log): 重构日志模块

# ❌ 坏示例
fix bug
update
WIP
```

## 13. 开发流程

### 13.1 分支管理

```
main (生产)
  └── develop (开发)
        ├── feature/xxx
        ├── fix/xxx
        └── docs/xxx
```

```bash
# 创建功能分支
git checkout develop
git pull origin develop
git checkout -b feature/user-api

# 提交代码
git add .
git commit -m "feat(api): add user query endpoint"

# 推送分支
git push origin feature/user-api

# 创建 Pull Request
```

### 13.2 代码审查

- 所有代码必须经过审查才能合并
- 审查要点：
  - 功能是否正确
  - 是否遵循代码规范
  - 是否有测试
  - 文档是否更新
  - Swagger 文档是否同步更新

### 13.3 发布流程

```bash
# 1. 更新版本号
git tag -a v1.0.0 -m "Release v1.0.0"

# 2. 推送标签
git push origin v1.0.0

# 3. GitHub Actions 自动构建和发布
```

### 13.4 环境配置

| 环境 | 配置 |
|------|------|
| 开发环境 | `GIN_MODE=debug` |
| 测试环境 | `GIN_MODE=test` |
| 生产环境 | `GIN_MODE=release` |

## 14. 任务管理

项目使用 Taskfile 管理日常开发任务。

### 14.1 安装 Taskfile

```bash
# macOS/Linux
brew install go-task/tap/go-task

# 或使用 Go 安装
go install github.com/go-task/task/v3/cmd/task@latest
```

### 14.2 常用任务

```bash
task build        # 构建项目
task run          # 启动开发服务器
task test         # 运行所有测试
task generate     # 生成 ent 代码
task swagger      # 生成 Swagger 文档
task fmt          # 格式化代码
task tidy         # 整理依赖并更新 vendor
task clean        # 清理构建产物
task docker:up    # 启动开发容器
task docker:down  # 停止容器
task docker:exec  # 进入容器终端
task all          # 完整构建流程
```

## 15. 代码质量检查

### 15.1 必须执行的检查

每次提交前必须执行：

```bash
# 编译检查
go build -mod=vendor ./cmd

# 测试检查
go test -mod=vendor ./...

# 代码格式化
go fmt ./...

# 静态分析
go vet ./...
```

### 15.2 golangci-lint 配置

项目使用 `.golangci.yml` 配置代码检查：

```bash
# 运行所有检查
make lint

# 或
golangci-lint run ./...
```

**启用的检查规则：**
- errcheck：检查未处理的错误
- gosimple：检查冗余代码
- govet：检查代码问题
- ineffassign：检查未使用的赋值
- staticcheck：静态分析
- gofmt：代码格式化
- goimports：导入排序
- misspell：拼写检查
- gocyclo：圈复杂度检查

## 16. 安全规范

### 16.1 敏感信息

- 禁止硬编码密钥、密码
- 使用环境变量或配置文件管理敏感信息
- 提交前检查代码是否包含敏感信息

### 16.2 输入验证

- 所有用户输入必须验证
- 防止 SQL 注入、XSS 等攻击
- 使用 Gin 的 binding 进行参数验证

## 17. 国际化规范

### 17.1 消息定义

```go
// internal/i18n/messages.go
var messages = map[i18n.Language]map[string]string{
    i18n.ZhCN: {
        "user_not_found": "用户不存在",
        "user_create_success": "用户创建成功",
    },
    i18n.EnUS: {
        "user_not_found": "User not found",
        "user_create_success": "User created successfully",
    },
}
```

### 17.2 使用方式

```go
// 使用错误码的默认消息
throw.UserNotFoundError(c)

// 使用 i18n 消息
i18n.Get("user_not_found", i18n.ZhCN)
```

## 18. 工具链

### 18.1 开发工具

| 工具 | 用途 |
|------|------|
| golangci-lint | 代码检查 |
| gofmt | 代码格式化 |
| staticcheck | 静态分析 |
| delve | 调试器 |
| gopls | Language Server |
| swag | Swagger 文档生成 |

### 18.2 常用命令

```bash
# 代码检查
make lint

# 格式化代码
make fmt

# 运行测试
make test

# 构建项目
make build

# 启动开发环境
make dev

# 生成 Swagger 文档
swag init -g cmd/main.go -o docs
```

## 19. 参考资料

- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Ent 官方文档](https://entgo.io/zh/docs/getting-started/)
- [Conventional Commits](https://www.conventionalcommits.org/)
- [golangci-lint](https://golangci-lint.run/)
- [Taskfile](https://taskfile.dev/)
- [swag 官方文档](https://github.com/swaggo/swag)
- [gin-swagger 官方文档](https://github.com/swaggo/gin-swagger)
- [OpenAPI 规范](https://swagger.io/specification/)

---

**⚠️ 重要提醒：**
- 每次代码修改后，**必须**运行编译和测试命令
- 确保 `go build` 和 `go test` 都通过后再提交
- 遵循以上规范，确保代码质量和项目稳定性
- **依赖包的添加必须单独提交**，不与业务代码混合
- **API 变更必须同步更新 Swagger 文档**，使用 `swag init` 重新生成
- **Swagger 文档变更**应与 API 代码变更一起提交
