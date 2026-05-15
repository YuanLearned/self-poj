# AI Chat Application - 项目开发规范

## 1. 项目概述

本项目是一个基于微服务架构的 AI 聊天应用，包含 Go Gin 后端、Python AI gRPC 服务和 React/TypeScript 前端。

### 1.1 技术栈

| 层级 | 技术 | 说明 |
|------|------|------|
| 后端框架 | Go + Gin | REST API 服务 |
| ORM | Ent | Facebook 开源 Go ORM |
| 数据库 | SQLite3 | 轻量级嵌入式数据库 |
| 日志存储 | ClickHouse | 列式数据库，用于日志分析 |
| AI 服务 | Python + gRPC | 支持 OpenAI/Anthropic/DeepSeek |
| 前端框架 | React 19 + TypeScript 6 | 现代化前端框架 |
| 构建工具 | Vite 8 | 前端快速构建工具 |
| UI 组件 | Ant Design 6 + Tailwind CSS 4 | UI 组件库和原子化 CSS |
| CSS 方案 | Tailwind CSS 4 | 原子化 CSS 框架 |
| 前端路由 | React Router 7 | SPA 路由管理 |
| HTTP 客户端 | Axios | 前端 HTTP 请求 |
| Markdown | react-markdown | Markdown 渲染 |
| 容器化 | Docker + Docker Compose | 容器化部署 |
| 开发环境 | VS Code Dev Containers | 容器化开发环境 |
| 协议 | Protocol Buffers + gRPC | 服务间通信 |

### 1.2 服务架构

```
┌──────────────────┐     HTTP/REST      ┌──────────────────┐
│  React/TypeScript │ ────────────────> │   Go Gin Backend │
│   Web Frontend    │                   │   (REST API)     │
│   (Vite + Antd)   │                   │   Port: 8080     │
└──────────────────┘                    └────────┬─────────┘
                                                 │ gRPC
                                                 ▼
                                        ┌──────────────────┐
                                        │  Python AI       │
                                        │  Service         │
                                        │  Port: 50051     │
                                        └──────────────────┘
```

## 2. 目录结构

```
owner_poj/
├── backend/                    # Go 后端服务
│   ├── cmd/                    # 应用程序入口
│   │   └── main.go
│   ├── config/                 # 配置管理
│   │   └── config.go
│   ├── bootstrap/              # 应用初始化
│   │   └── bootstrap.go
│   ├── router/                 # 路由配置
│   │   └── router.go
│   ├── handlers/               # HTTP 处理器
│   │   ├── user.go             # 用户管理
│   │   ├── product.go          # 产品管理
│   │   ├── apikey.go           # API Key 管理
│   │   ├── model.go            # AI 模型管理
│   │   ├── conversation.go     # 对话管理
│   │   ├── dashboard.go        # 仪表盘统计
│   │   ├── log.go              # 日志查询
│   │   ├── codes.go            # 错误码查询
│   │   ├── codes_export.go     # 错误码导出
│   │   ├── health.go           # 健康检查
│   │   └── hello.go            # 示例接口
│   ├── dal/                    # 数据访问层
│   │   ├── user_dal.go
│   │   ├── product_dal.go
│   │   ├── apikey_dal.go
│   │   ├── model_dal.go
│   │   ├── conversation_dal.go
│   │   └── message_dal.go
│   ├── service/                # 业务逻辑层
│   │   ├── ai.go               # AI 服务接口
│   │   └── grpc_ai.go          # gRPC AI 客户端
│   ├── internal/               # 私有内部包
│   │   ├── code/               # 错误码定义
│   │   │   ├── code.go         # 错误码基础定义
│   │   │   ├── registry.go     # 错误码注册表
│   │   │   ├── user_code.go    # 用户错误码
│   │   │   ├── product_code.go # 产品错误码
│   │   │   └── param_code.go   # 参数错误码
│   │   ├── config/             # 配置加载
│   │   ├── database/           # 数据库连接
│   │   ├── errors/             # 错误处理
│   │   │   ├── error.go        # AppError 定义
│   │   │   ├── handler.go      # 错误包装函数
│   │   │   ├── classifier.go   # 错误分类器
│   │   │   ├── helpers.go      # 错误辅助函数
│   │   │   └── logger.go       # 错误日志
│   │   ├── i18n/               # 国际化
│   │   │   ├── i18n.go
│   │   │   ├── messages.go
│   │   │   └── setup.go
│   │   ├── idgen/              # ID 生成器
│   │   │   └── idgen.go
│   │   ├── logger/             # 日志系统
│   │   │   ├── clickhouse.go   # ClickHouse 客户端
│   │   │   ├── models.go       # 日志模型
│   │   │   └── service.go      # 日志服务
│   │   └── response/           # 统一响应
│   │       └── response.go
│   ├── middleware/             # 中间件
│   │   └── logger.go
│   ├── ent/                    # Ent ORM 代码生成
│   │   ├── schema/             # 实体定义
│   │   ├── client.go
│   │   └── generate.go
│   ├── docs/                   # Swagger 文档
│   ├── Dockerfile
│   ├── go.mod
│   └── go.sum
├── ai_service/                 # Python AI 服务
│   ├── ai_server.py            # gRPC 服务端
│   ├── ai_pb2.py               # Protobuf 生成
│   ├── ai_pb2_grpc.py          # gRPC 生成
│   ├── requirements.txt        # Python 依赖
│   └── Dockerfile
├── web/                        # React 前端
│   ├── src/
│   │   ├── api/                # API 客户端
│   │   │   ├── client.ts       # Axios 实例
│   │   │   ├── users.ts
│   │   │   ├── products.ts
│   │   │   ├── apikeys.ts
│   │   │   ├── models.ts
│   │   │   ├── conversations.ts
│   │   │   ├── dashboard.ts
│   │   │   ├── logs.ts
│   │   │   └── health.ts
│   │   ├── components/         # 组件
│   │   │   ├── Layout/         # 布局组件
│   │   │   ├── ChatBox/        # 聊天组件
│   │   │   └── ui/             # 基础 UI 组件
│   │   ├── pages/              # 页面
│   │   │   ├── Dashboard/
│   │   │   ├── Users/
│   │   │   ├── Products/
│   │   │   ├── APIKeys/
│   │   │   ├── Models/
│   │   │   ├── Conversations/
│   │   │   └── Logs/
│   │   ├── context/            # React Context
│   │   ├── types/              # TypeScript 类型
│   │   └── lib/                # 工具函数
│   ├── public/                 # 静态资源
│   ├── dist/                   # 构建产物
│   ├── package.json
│   ├── vite.config.ts
│   ├── tsconfig.json
│   └── eslint.config.js
├── proto/                      # Protobuf 定义
│   ├── ai.proto
│   ├── generate.sh
│   └── generate.bat
├── .devcontainer/              # VS Code 容器开发
│   ├── devcontainer.json
│   └── docker/
├── config.yaml                 # 应用配置
├── config.example.yaml         # 配置示例
├── docker-compose.yml          # 生产容器编排
├── Makefile                    # 构建任务
├── Taskfile.yml                # 开发任务
├── .editorconfig               # 编辑器配置
├── .golangci.yml               # Go 代码检查
├── .gitignore                  # Git 忽略规则
├── .gitmessage                 # Git 提交模板
├── README.md                   # 项目说明
└── PROJECT_STANDARDS.md        # 开发规范（本文件）
```

## 3. 代码风格规范

### 3.1 Go 命名规范

| 类型 | 规范 | 示例 |
|------|------|------|
| 包名 | 小写单词，单数形式，无下划线 | `package handler` |
| 文件名 | 小写字母，下划线分隔 | `user_handler.go` |
| 结构体 | 驼峰命名，名词形式 | `type UserService` |
| 变量名 | 驼峰命名，具有描述性 | `userCount`, `isValid` |
| 常量名 | 驼峰或全大写下划线 | `MaxRetryCount`, `HTTP_OK` |
| 接口名 | 名词/动词 + `er` 后缀 | `Reader`, `Writer` |
| 错误变量 | `Err` 前缀 | `ErrUserNotFound` |

### 3.2 Go 代码格式

- 使用 `go fmt` 格式化代码
- 导入分组：标准库 → 第三方库 → 内部包

```go
import (
    // 标准库
    "context"
    "fmt"
    "time"

    // 第三方库
    "github.com/gin-gonic/gin"
    "github.com/spf13/viper"

    // 内部包
    "gin-demo/handlers"
    "gin-demo/internal/code"
)
```

### 3.3 Go 注释规范

- 公共 API 必须添加注释
- 注释应清晰说明函数用途、参数和返回值
- 避免无意义的注释
- 中英文注释均可

```go
// Package config handles application configuration management.
package config

// Config holds all application configuration settings.
type Config struct {
    Server ServerConfig
}
```

### 3.4 TypeScript 命名规范

| 类型 | 规范 | 示例 |
|------|------|------|
| 文件名 | PascalCase（组件）或 camelCase（工具） | `UserManagement.tsx`, `client.ts` |
| 组件名 | PascalCase | `UserManagement` |
| 接口/类型 | PascalCase | `interface User`, `type ApiResponse<T>` |
| 变量/函数 | camelCase | `userList`, `fetchUsers` |
| 常量 | UPPER_SNAKE_CASE | `API_BASE_URL` |

### 3.5 前端代码格式

- 使用 ESLint + Prettier 格式化代码
- 导入分组：React → 第三方库 → 项目内部 → 样式

```typescript
// React 核心
import { useState, useEffect } from 'react';

// 第三方库
import { Button, Table } from 'antd';
import axios from 'axios';

// 项目内部
import { fetchUsers } from '@/api/users';
import type { User } from '@/types';
```

## 4. 后端开发规范

### 4.1 依赖管理

- **必须使用 vendor 目录管理依赖**
- 新增依赖后必须执行：`go mod vendor`
- 禁止直接修改 vendor 目录内容

依赖更新流程：

1. 使用 `go get <package>` 添加新依赖
2. 执行 `go mod tidy` 整理依赖
3. 执行 `go mod vendor` 更新 vendor 目录
4. **单独提交** `go.mod`、`go.sum` 和 `vendor/` 目录

### 4.2 ID 生成策略

- **默认使用 UUID v7**：基于时间戳的 UUID，支持分布式排序
- **特殊场景使用雪花算法**：适用于需要递增 ID 的场景

```go
// 默认使用 UUID v7
id := idgen.NewUUID()

// 使用雪花算法（特殊场景）
snowflakeID := idgen.NewSnowflakeID()
```

## 5. 错误处理规范

### 5.1 错误架构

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

### 5.2 错误码体系

| 范围 | 业务 | 说明 |
|------|------|------|
| 1001-1999 | User | 用户相关错误 |
| 2001-2999 | Product | 产品相关错误 |
| 3001-3999 | Order | 订单相关错误 |
| 5001-5999 | System | 通用错误 |

### 5.3 错误包装原则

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

### 5.4 错误分类器

```go
// internal/errors/classifier.go
func IsNotFound(err error) bool
func IsDuplicateKey(err error) bool
func IsTimeout(err error) bool
func IsValidationError(err error) bool
func IsUnauthorized(err error) bool
func IsForbidden(err error) bool
```

## 6. 日志系统规范

### 6.1 日志架构

```
HTTP 请求
    ↓
Gin 中间件
    ├─ 1. 打印到 stdout (JSON)
    └─ 2. 异步写入 ClickHouse
            ↓
    ├── http_logs      (所有HTTP请求)
    ├── app_logs       (应用日志)
    └── error_logs     (错误日志)
```

### 6.2 日志表结构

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

### 6.3 日志配置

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

## 7. API 设计规范

### 7.1 URL 规范

- 使用 RESTful 风格
- URL 路径使用小写和连字符
- 版本控制：`/api/v1/`

### 7.2 HTTP 方法

| 方法 | 用途 | 示例 |
|------|------|------|
| GET | 查询 | `GET /api/v1/users/:id` |
| POST | 创建 | `POST /api/v1/users` |
| PUT | 更新 | `PUT /api/v1/users/:id` |
| DELETE | 删除 | `DELETE /api/v1/users/:id` |

### 7.3 统一响应格式

成功响应：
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

### 7.4 API 路由表

#### 仪表盘
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/dashboard/stats` | 获取仪表盘统计 |

#### 用户管理
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/users` | 创建用户 |
| GET | `/api/v1/users` | 用户列表 |
| GET | `/api/v1/users/:id` | 获取用户 |
| PUT | `/api/v1/users/:id` | 更新用户 |
| DELETE | `/api/v1/users/:id` | 删除用户 |

#### 产品管理
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/products` | 创建产品 |
| GET | `/api/v1/products` | 产品列表 |
| GET | `/api/v1/products/:id` | 获取产品 |
| PUT | `/api/v1/products/:id` | 更新产品 |
| DELETE | `/api/v1/products/:id` | 删除产品 |

#### API Key 管理
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/apikeys` | 创建 API Key |
| GET | `/api/v1/apikeys` | API Key 列表 |
| GET | `/api/v1/apikeys/:id` | 获取 API Key |
| PUT | `/api/v1/apikeys/:id` | 更新 API Key |
| DELETE | `/api/v1/apikeys/:id` | 删除 API Key |

#### AI 模型管理
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/models` | 创建模型配置 |
| GET | `/api/v1/models` | 模型列表 |
| GET | `/api/v1/models/:id` | 获取模型 |
| PUT | `/api/v1/models/:id` | 更新模型 |
| DELETE | `/api/v1/models/:id` | 删除模型 |

#### 对话管理
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/conversations` | 创建对话 |
| GET | `/api/v1/conversations` | 对话列表 |
| GET | `/api/v1/conversations/:id` | 获取对话 |
| PUT | `/api/v1/conversations/:id` | 更新对话 |
| DELETE | `/api/v1/conversations/:id` | 删除对话 |
| GET | `/api/v1/conversations/:id/messages` | 获取消息 |
| POST | `/api/v1/conversations/:id/chat` | 发送消息 |

#### 日志查询
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/logs` | 查询日志 |
| GET | `/api/v1/logs/request/:request_id` | 按请求ID查询 |
| GET | `/api/v1/logs/trace/:trace_id` | 按追踪ID查询 |
| GET | `/api/v1/logs/errors` | 错误日志 |

#### 系统
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/health` | 健康检查 |
| GET | `/api/v1/hello` | 示例接口 |
| GET | `/api/v1/codes` | 错误码列表 |
| GET | `/api/v1/codes/export` | 导出错误码 |

## 8. Swagger/OpenAPI 文档规范

### 8.1 工具依赖

| 工具 | 用途 | 安装方式 |
|------|------|----------|
| `swag` | 从注释生成 Swagger 文档 | `go install github.com/swaggo/swag/cmd/swag@latest` |
| `gin-swagger` | Gin 框架的 Swagger 中间件 | `go get github.com/swaggo/gin-swagger` |
| `swaggo/files` | Swagger UI 文件 | `go get github.com/swaggo/files` |

### 8.2 项目级注释

在 `cmd/main.go` 中添加项目级 Swagger 注释：

```go
// @title Gin Demo API
// @version 1.0
// @description 这是一个基于Gin框架的示例API项目，包含用户管理、产品管理和日志查询功能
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

### 8.3 Handler 函数注释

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

### 8.4 文档生成

```bash
swag init -g cmd/main.go -o docs
```

访问地址：`http://localhost:8080/swagger/index.html`

## 9. 配置管理规范

### 9.1 配置文件结构

```yaml
# config.yaml
server:
  address: ":8080"          # 监听地址
  mode: "debug"             # debug | release | test
  read_timeout: 30          # 读取超时（秒）
  write_timeout: 30         # 写入超时（秒）
  idle_timeout: 60          # 空闲超时（秒）

database:
  driver: "sqlite3"         # 数据库驱动
  dsn: "file:ent?mode=memory&cache=shared&_fk=1"  # 数据源

grpc:
  address: "localhost:50051" # AI 服务 gRPC 地址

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
    debug: false
```

### 9.2 环境变量

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `SERVER_ADDRESS` | 服务监听地址 | `:8080` |
| `GIN_MODE` | Gin 运行模式 | `debug` |
| `DATABASE_URL` | SQLite 数据库路径 | `./data/app.db` |
| `GRPC_ADDRESS` | AI 服务 gRPC 地址 | `localhost:50051` |
| `CLICKHOUSE_HOST` | ClickHouse 主机 | `localhost` |
| `CLICKHOUSE_PORT` | ClickHouse 端口 | `9000` |
| `CLICKHOUSE_USER` | ClickHouse 用户 | `admin` |
| `CLICKHOUSE_PASSWORD` | ClickHouse 密码 | `admin123` |
| `CLICKHOUSE_DATABASE` | ClickHouse 数据库 | `gin_logs` |

## 10. 前端开发规范

### 10.1 页面结构

每个页面模块遵循统一结构：

```
src/pages/ModuleName/
├── ModuleName.tsx           # 主页面组件
```

公共组件放在 `src/components/`：

```
src/components/
├── Layout/                  # 布局组件
│   ├── Layout.tsx           # 主布局
│   ├── Header.tsx           # 顶栏
│   └── Sidebar.tsx          # 侧栏
├── ChatBox/                 # 聊天组件
│   ├── ChatBox.tsx          # 聊天容器
│   ├── MessageList.tsx      # 消息列表
│   └── MessageInput.tsx     # 消息输入
└── ui/                      # 基础 UI 组件
    ├── card.tsx
    ├── dialog.tsx
    ├── label.tsx
    ├── sheet.tsx
    └── table.tsx
```

### 10.2 API 客户端规范

API 调用统一通过 `src/api/` 目录管理：

```typescript
// src/api/client.ts - 统一 Axios 实例
import axios from 'axios';

const apiClient = axios.create({
    baseURL: '/api/v1',
    timeout: 10000,
});

export default apiClient;

// src/api/users.ts - 用户 API
import apiClient from './client';
import type { User } from '@/types';

export async function fetchUsers(): Promise<User[]> {
    const { data } = await apiClient.get('/users');
    return data.data;
}
```

### 10.3 TypeScript 类型规范

类型定义统一放在 `src/types/index.ts`：

```typescript
// API 响应类型
export interface ApiResponse<T> {
    code: number;
    message: string;
    data: T;
}

// 业务实体类型
export interface User {
    id: string;
    name: string;
    email: string;
    created_at: string;
}
```

### 10.4 前端构建

```bash
cd web

# 开发模式
pnpm dev

# 生产构建
pnpm build

# 代码检查
pnpm lint
```

## 11. AI 服务规范

### 11.1 支持的提供商

| 提供商 | 说明 |
|--------|------|
| OpenAI | OpenAI GPT 系列模型 |
| Anthropic | Claude 系列模型 |
| DeepSeek | DeepSeek 系列模型 |

### 11.2 gRPC 协议

协议定义文件：`proto/ai.proto`

```protobuf
service AIService {
    rpc Chat(ChatRequest) returns (ChatResponse);
    rpc ChatStream(ChatRequest) returns (stream ChatStreamResponse);
}
```

### 11.3 生成 gRPC 代码

```bash
# Go 后端
cd backend
protoc --go_out=. --go_opt=module=gin-demo \
       --go-grpc_out=. --go-grpc_opt=module=gin-demo \
       -I../proto ../proto/ai.proto

# Python AI 服务
cd ai_service
python -m grpc_tools.protoc -I../proto --python_out=. --grpc_python_out=. ../proto/ai.proto
```

## 12. 容器化开发规范

### 12.1 Docker Compose 服务

| 服务 | 端口 | 说明 |
|------|------|------|
| backend | 8080 | Go Gin 后端服务 |
| ai-service | 50051 | Python AI gRPC 服务 |
| clickhouse | 8123, 9000 | ClickHouse 数据库 |

### 12.2 VS Code Dev Containers

1. 安装 Dev Containers 扩展
2. 打开项目，按 `F1` → `Dev Containers: Reopen in Container`
3. 等待容器启动后即可开发

### 12.3 容器内端口

| 端口 | 服务 |
|------|------|
| 8080 | Gin Server |
| 5173 | Vite Dev Server |
| 8123 | ClickHouse HTTP |
| 9000 | ClickHouse TCP |

## 13. Git 提交规范

### 13.1 提交信息格式

```
<type>(<scope>): <subject>

[Body]

[Footer]
```

### 13.2 Type 类型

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

### 13.3 Scope 范围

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
| swagger | Swagger 文档 |
| web | 前端相关 |
| ai | AI 服务相关 |

### 13.4 提交示例

```bash
# 正确示例
feat(api): 添加用户查询接口
fix(db): 修复连接池泄漏问题
docs: 更新 README 文档
refactor(log): 重构日志模块
feat(web): 添加对话管理页面
fix(ai): 修复 Anthropic 流式响应

# 错误示例
fix bug
update
WIP
```

## 14. 开发流程

### 14.1 分支管理

```
main (生产)
  └── develop (开发)
        ├── feature/xxx
        ├── fix/xxx
        └── docs/xxx
```

### 14.2 代码审查

- 所有代码必须经过审查才能合并
- 审查要点：
  - 功能是否正确
  - 是否遵循代码规范
  - 是否有测试
  - 文档是否更新
  - Swagger 文档是否同步更新

### 14.3 发布流程

```bash
# 1. 更新版本号
git tag -a v1.0.0 -m "Release v1.0.0"

# 2. 推送标签
git push origin v1.0.0

# 3. CI/CD 自动构建和发布
```

### 14.4 环境配置

| 环境 | GIN_MODE | 说明 |
|------|----------|------|
| 开发 | debug | 热重载，详细日志 |
| 测试 | test | 测试专用配置 |
| 生产 | release | 性能优化，减少日志 |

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

### 15.2 golangci-lint

```bash
# 运行所有检查
make lint

# 或直接使用
golangci-lint run ./...
```

### 15.3 前端代码检查

```bash
cd web

# TypeScript 类型检查
npx tsc -b

# ESLint
pnpm lint
```

## 16. 安全规范

### 16.1 敏感信息

- 禁止硬编码密钥、密码、API Key
- 使用环境变量或配置文件管理敏感信息
- `config.yaml` 已加入 `.gitignore`，不应提交
- 提交前检查代码是否包含敏感信息

### 16.2 输入验证

- 所有用户输入必须验证
- 使用 Gin 的 binding 进行参数验证
- 前端也需要进行表单验证
- 防止 SQL 注入、XSS 等攻击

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

## 18. 任务管理

项目使用 Taskfile 管理日常开发任务。

### 18.1 常用任务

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

## 19. 工具链

### 19.1 开发工具

| 工具 | 用途 |
|------|------|
| golangci-lint | Go 代码检查 |
| gofmt | Go 代码格式化 |
| staticcheck | 静态分析 |
| delve | Go 调试器 |
| gopls | Go Language Server |
| swag | Swagger 文档生成 |
| pnpm | 前端包管理 |
| TypeScript | 前端类型检查 |
| ESLint | 前端代码检查 |
| Vite | 前端构建工具 |
| Docker | 容器化 |
| protoc | Protobuf 编译 |

### 19.2 常用命令

```bash
# Go 后端
make build          # 构建
make test           # 测试
make lint           # 代码检查
make dev-backend    # 开发模式

# 前端
cd web && pnpm dev       # 启动开发服务器
cd web && pnpm build     # 构建
cd web && pnpm lint      # 代码检查

# Docker
make up             # 启动所有服务
make down           # 停止所有服务

# Proto
make proto          # 生成所有 gRPC 代码
```

## 20. 参考资料

- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Ent 官方文档](https://entgo.io/zh/docs/getting-started/)
- [Gin 框架文档](https://gin-gonic.com/zh-cn/docs/)
- [Conventional Commits](https://www.conventionalcommits.org/)
- [golangci-lint](https://golangci-lint.run/)
- [Taskfile](https://taskfile.dev/)
- [swag 官方文档](https://github.com/swaggo/swag)
- [React 官方文档](https://react.dev/)
- [Ant Design 官方文档](https://ant.design/)
- [Tailwind CSS 文档](https://tailwindcss.com/docs)
- [Vite 官方文档](https://vitejs.dev/)
- [Protocol Buffers](https://protobuf.dev/)

---

**重要提醒：**
- 每次代码修改后，必须运行编译和测试命令
- 确保 `go build` 和 `go test` 都通过后再提交
- 遵循以上规范，确保代码质量和项目稳定性
- 依赖包的添加必须单独提交，不与业务代码混合
- API 变更必须同步更新 Swagger 文档
- 前端 API 变更需要同步更新 `src/api/` 中的客户端代码
- 配置文件的变更需同步更新 `config.example.yaml`
