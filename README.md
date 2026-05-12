# Gin + Ent 项目模板

基于 Go + Gin + Ent 的现代化 Web 项目模板，支持容器化开发。

## 技术栈

- **Web 框架**: Gin v1.9+
- **ORM**: Ent v0.12+
- **数据库**: SQLite (开发) / 支持 MySQL/PostgreSQL
- **日志存储**: ClickHouse
- **配置管理**: Viper
- **容器化**: Docker + Docker Compose
- **主键生成**: UUID v7

## 项目结构

```
gin-demo/
├── cmd/                    # 应用入口
│   └── main.go
├── config/                 # 配置相关
│   └── config.go
├── internal/               # 内部包
│   ├── code/              # 错误码管理
│   ├── database/          # 数据库连接
│   ├── errors/            # 自定义错误
│   ├── i18n/              # 国际化
│   ├── logger/            # 日志系统
│   └── response/           # 统一响应
├── dal/                    # 数据访问层
├── ent/                    # Ent ORM
│   ├── schema/            # 实体定义
│   └── *.go               # 生成代码
├── handlers/               # HTTP 处理器
├── middleware/             # 中间件
├── router/                 # 路由配置
├── bootstrap/              # 初始化引导
├── .devcontainer/          # 容器化开发环境
│   ├── docker/            # Docker 配置
│   │   ├── base/          # 基础镜像
│   │   │   └── Dockerfile
│   │   ├── app/           # 应用镜像
│   │   │   ├── Dockerfile
│   │   │   └── .dockerignore
│   │   └── clickhouse/    # ClickHouse 配置
│   │       └── init.sql
│   ├── devcontainer.json   # VS Code 容器配置
│   └── README.md          # 开发环境说明
├── docs/                   # 文档
│   └── API.md
├── config.yaml             # 配置文件
├── docker-compose.yml      # Docker Compose 配置
└── README.md               # 项目文档
```

## 快速开始

### 前置条件

- Docker & Docker Compose
- VS Code (可选，提供了 devcontainer 支持)

### 方式一：VS Code Dev Containers

1. 安装 [Dev Containers 扩展](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers)
2. 打开项目，按 `F1` → `Dev Containers: Reopen in Container`
3. 等待容器启动后即可开始开发

### 方式二：命令行

```bash
# 启动基础服务
docker-compose up -d

# 进入开发容器
docker-compose exec app bash

# 运行应用
cd /workspace && go run cmd/main.go

# 访问应用
curl http://localhost:8080/health
```

## 开发指南

### 使用 Ent

```bash
# 生成 Ent 代码
cd /workspace/ent
go generate ./schema
```

### 添加新的实体

1. 创建 schema 文件
```bash
# 在 ent/schema/ 下创建新文件
```

2. 定义实体
```go
// ent/schema/article.go
package schema

import (
    "entgo.io/ent"
    "entgo.io/ent/schema/field"
)

type Article struct {
    ent.Schema
}

func (Article) Fields() []ent.Field {
    return []ent.Field{
        field.String("title"),
        field.String("content"),
    }
}
```

3. 生成代码
```bash
cd /workspace/ent
go generate ./schema
```

4. 创建 DAL
```go
// dal/article_dal.go
package dal

type ArticleDAL struct {
    client *ent.Client
}
```

5. 创建 Handler
```go
// handlers/article.go
package handlers

func GetArticle(c *gin.Context) {
    // ...
}
```

### 添加新的错误码

在 `internal/code/code.go` 中添加：

```go
const (
    // 在对应范围内添加
    UserNewError = 1009
)

var errorMessages = map[int]ErrorMessage{
    UserNewError: {
        ZH:         "新错误描述",
        EN:         "New error description",
        HTTPStatus: 400,
    },
}
```

## 配置说明

配置文件: `config.yaml`

```yaml
server:
  address: ":8080"
  mode: "debug"

database:
  driver: "sqlite3"
  dsn: "file:ent?mode=memory&cache=shared&_fk=1"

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

## API 接口

详细接口文档请查看 [docs/API.md](docs/API.md)

### 健康检查
```
GET /health
```

### 用户管理
```
POST   /api/v1/users          # 创建用户
GET    /api/v1/users          # 获取用户列表
GET    /api/v1/users/:id      # 获取单个用户
PUT    /api/v1/users/:id      # 更新用户
DELETE /api/v1/users/:id      # 删除用户
```

### 产品管理
```
POST   /api/v1/products        # 创建产品
GET    /api/v1/products        # 获取产品列表
GET    /api/v1/products/:id    # 获取单个产品
PUT    /api/v1/products/:id    # 更新产品
DELETE /api/v1/products/:id    # 删除产品
```

### 错误码
```
GET /api/v1/codes              # 获取所有错误码
GET /api/v1/codes/export       # 导出错误码
```

### 日志查询
```
GET /api/v1/logs                    # 查询日志
GET /api/v1/logs/request/:id        # 按请求ID查询
GET /api/v1/logs/trace/:id         # 按链路ID查询
GET /api/v1/logs/errors            # 查询错误日志
```

## 错误码体系

### User 错误码 (1001-1999)
| 错误码 | 英文 | 中文 | HTTP状态 |
|--------|------|------|----------|
| 1001 | User not found | 用户不存在 | 404 |
| 1002 | Failed to create user | 创建用户失败 | 500 |
| 1003 | Failed to update user | 更新用户失败 | 500 |
| 1004 | Failed to delete user | 删除用户失败 | 500 |
| 1005 | Email already exists | 邮箱已被注册 | 409 |
| 1006 | User validation failed | 用户数据验证失败 | 400 |
| 1007 | Failed to query user | 查询用户失败 | 500 |
| 1008 | User query timeout | 查询用户超时 | 504 |

### Product 错误码 (2001-2999)
| 错误码 | 英文 | 中文 | HTTP状态 |
|--------|------|------|----------|
| 2001 | Product not found | 产品不存在 | 404 |
| 2002 | Failed to create product | 创建产品失败 | 500 |
| 2003 | Failed to update product | 更新产品失败 | 500 |
| 2004 | Failed to delete product | 删除产品失败 | 500 |
| 2005 | Insufficient stock | 库存不足 | 400 |

### 通用错误码 (5001-5999)
| 错误码 | 英文 | 中文 | HTTP状态 |
|--------|------|------|----------|
| 5001 | Internal server error | 内部服务器错误 | 500 |
| 5002 | Database error | 数据库错误 | 500 |
| 5003 | Validation error | 数据验证失败 | 400 |
| 5004 | Invalid parameter | 参数无效 | 400 |

## 日志系统

### 架构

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

### 日志表结构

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

## Docker 开发

详细配置请查看 [.devcontainer/README.md](.devcontainer/README.md)

### 构建镜像

```bash
# 构建基础镜像
docker-compose build base

# 构建应用镜像
docker-compose build app
```

### 查看日志

```bash
# 应用日志
docker-compose logs app

# ClickHouse 日志
docker-compose logs clickhouse

# 实时跟踪
docker-compose logs -f app
```

## 测试

```bash
# 在容器内运行测试
docker-compose exec app bash -c "cd /workspace && go test -mod=vendor ./..."

# 运行带覆盖率
docker-compose exec app bash -c "cd /workspace && go test -mod=vendor -cover ./..."
```

## VS Code Dev Containers

详细配置请查看 [.devcontainer/README.md](.devcontainer/README.md)

### 自动安装的扩展

- Go 语言支持
- Docker 支持
- Git 增强 (GitLens)
- 代码格式化 (Prettier)
- YAML 支持

### 调试

1. 在代码中设置断点
2. 按 `F5` 启动调试
3. 使用调试面板进行调试

## License

MIT License
