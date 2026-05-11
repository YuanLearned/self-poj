# Gin + Ent 项目开发规范

## 1. 代码风格规范

### 1.1 命名规范
- **包名**：使用简洁的小写单词，避免下划线
- **变量名**：使用驼峰命名法，变量名应具有描述性
- **常量名**：使用驼峰命名法，常量超过一个单词使用下划线分隔
- **函数名**：使用驼峰命名法，导出函数首字母大写

### 1.2 代码格式
- 使用 `go fmt` 格式化代码
- 使用 `gofmt` 或 IDE 自动格式化
- 保持代码简洁，避免不必要的复杂性

### 1.3 注释规范
- 公共 API 必须添加注释
- 注释应清晰说明函数用途、参数和返回值
- 避免无意义的注释

## 2. 项目结构规范

```
gin-ent-demo/
├── cmd/                    # 程序入口
│   └── main.go
├── config/                 # 配置管理
│   └── config.go
├── dal/                    # 数据访问层 (Data Access Layer)
│   ├── user_dal.go
│   └── product_dal.go
├── ent/                    # Ent ORM 实体
│   ├── schema/             # 实体 Schema 定义
│   │   ├── user.go
│   │   └── product.go
│   ├── client.go           # Ent 客户端
│   ├── user.go             # User 实体方法
│   └── product.go          # Product 实体方法
├── handlers/               # HTTP 处理函数
│   ├── user.go
│   ├── product.go
│   ├── health.go
│   ├── hello.go
│   └── *test.go            # 测试文件
├── internal/               # 内部包
│   ├── database/           # 数据库初始化
│   │   └── database.go
│   └── idgen/              # ID 生成器
│       └── idgen.go
├── router/                 # 路由设置
│   └── router.go
├── vendor/                 # 依赖管理（必须）
├── go.mod                  # Go 模块定义
├── go.sum                  # 依赖校验
└── PROJECT_STANDARDS.md    # 项目规范文档
```

### 2.1 目录职责说明

| 目录 | 职责 | 说明 |
|------|------|------|
| `cmd/` | 程序入口 | 包含 main 函数，初始化服务 |
| `config/` | 配置管理 | 加载环境变量和配置文件 |
| `dal/` | 数据访问层 | 封装 Ent 查询逻辑，提供业务接口 |
| `ent/` | ORM 实体 | Ent 框架生成的实体代码和 Schema |
| `handlers/` | HTTP 处理器 | 处理 HTTP 请求，调用 DAL |
| `internal/database/` | 数据库连接 | 初始化数据库连接和迁移 |
| `internal/idgen/` | ID 生成 | UUID v7 和雪花算法支持 |
| `router/` | 路由注册 | 注册所有 API 路由 |
| `vendor/` | 依赖包 | Go modules vendor 目录 |

## 3. 测试规范 ⭐【重要】

### 3.1 测试要求
**每次代码修改后必须执行以下测试步骤：**

1. **编译测试**
   ```bash
   go build -mod=vendor -o <output> ./cmd
   ```
   - 验证代码无编译错误
   - 确认所有依赖正确引入

2. **单元测试**
   ```bash
   go test -mod=vendor ./...
   ```
   - 运行所有测试用例
   - 确保测试覆盖率符合要求

3. **测试覆盖**
   - Handlers 必须包含单元测试
   - DAL 层必须包含单元测试
   - 核心业务逻辑必须编写测试
   - 测试用例应覆盖正常和异常情况

### 3.2 测试文件命名
- 测试文件命名：`*_test.go`
- 测试函数命名：`Test<被测函数名>`
- Benchmark 测试：`Benchmark<被测函数名>`

### 3.3 测试示例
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

### 4.3 构建命令
```bash
# 开发环境构建
go build -mod=vendor -o <output> ./cmd

# 生产环境构建
GOOS=linux GOARCH=amd64 go build -mod=vendor -o <output> ./cmd
```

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

### 5.3 依赖包
- `github.com/google/uuid`：UUID v7 生成
- `github.com/bwmarrin/snowflake`：雪花算法

## 6. Ent ORM 规范

### 6.1 Schema 定义
- 实体 Schema 放在 `ent/schema/` 目录
- 主键类型使用 `field.String()`（UUID v7）
- 使用 `DefaultFunc` 配置默认值生成函数
- 使用 `Annotations` 配置实体属性

### 6.2 代码生成

**生成命令：**
```bash
# 方式一：使用 go generate
go generate ./ent

# 方式二：直接运行 entc
go run -mod=vendor entgo.io/ent/cmd/ent generate ./ent/schema
```

**配置文件：**
- `ent/generate.go` - go generate 入口文件
- `ent/entc.go` - 自定义代码生成配置（可选）

**生成的文件结构：**
```
ent/
├── client.go       # Ent 客户端
├── user.go         # User 实体方法
├── product.go      # Product 实体方法
├── schema/         # Schema 定义（手动编写）
│   ├── user.go
│   └── product.go
├── generate.go     # 代码生成入口
└── entc.go         # 自定义生成配置
```

**注意事项：**
- 修改 Schema 后必须重新生成代码
- 生成的代码不应手动修改
- 如需自定义生成行为，修改 `entc.go`

### 6.3 DAL 层封装
- DAL 层封装 Ent 查询逻辑
- 提供简洁的业务接口
- 统一错误处理

### 6.4 官方文档
参考 ent 官方文档：[https://entgo.io/zh/docs/getting-started/](https://entgo.io/zh/docs/getting-started/)

## 7. 错误处理规范

### 7.1 错误返回
- 使用 Go 的错误处理机制
- 错误信息应包含上下文信息
- 避免忽略错误（使用 `_` 忽略错误需有充分理由）

### 7.2 HTTP 错误响应
```go
c.JSON(http.StatusBadRequest, gin.H{
    "error": "错误信息",
})
```

## 8. 配置管理规范

### 8.1 环境变量
- 服务地址：`SERVER_ADDRESS`（默认：`:8080`）
- 运行模式：`GIN_MODE`（可选：`debug`、`release`、`test`）

### 8.2 配置加载
- 使用 `config.LoadConfig()` 加载配置
- 配置项应有默认值
- 敏感信息不得硬编码

## 8.3 任务管理（Taskfile）

项目使用 [Taskfile](https://taskfile.dev/) 管理日常开发任务。

**安装 Taskfile：**
```bash
# macOS/Linux
brew install go-task/tap/go-task

# 或使用 Go 安装
go install github.com/go-task/task/v3/cmd/task@latest
```

**可用任务：**

| 任务 | 描述 |
|------|------|
| `task` | 显示可用任务列表 |
| `task build` | 构建项目 |
| `task run` | 启动开发服务器 |
| `task test` | 运行所有测试 |
| `task generate` | 生成 ent 代码 |
| `task fmt` | 格式化代码 |
| `task vet` | 静态分析 |
| `task tidy` | 整理依赖并更新 vendor |
| `task clean` | 清理构建产物 |
| `task docker:build-base` | 构建容器基础镜像 |
| `task docker:up` | 启动开发容器 |
| `task docker:down` | 停止容器 |
| `task docker:exec` | 进入容器终端 |
| `task docker:logs` | 查看容器日志 |
| `task docker:rebuild` | 重新构建容器 |
| `task docker:clean` | 清理容器和镜像 |
| `task all` | 完整构建流程（tidy -> generate -> fmt -> vet -> test -> build） |

**使用示例：**
```bash
# 运行测试
task test

# 启动开发服务器
task run

# 完整构建流程
task all

# 启动容器
task docker:up
```

## 9. Git 提交规范

### 9.1 提交信息格式
```
<类型>: <描述>

[可选的详细说明]
```

### 9.2 提交类型
- `feat`: 新功能
- `fix`: 修复 bug
- `docs`: 文档更新
- `test`: 测试相关
- `refactor`: 重构
- `chore`: 构建或辅助工具更新（如依赖包更新）

### 9.3 提交规范
- **包的添加必须单独提交**，不与业务代码混合
- 每个提交只包含相关的代码变更
- 提交信息清晰描述变更内容

## 10. 质量检查

### 10.1 必须执行的检查
每次提交前必须执行：
1. ✅ 编译检查：`go build -mod=vendor ./cmd`
2. ✅ 测试检查：`go test -mod=vendor ./...`
3. ✅ 代码格式化：`go fmt ./...`

### 10.2 可选的代码质量工具
- `go vet`: 静态分析
- `golangci-lint`: 综合代码检查（可选）

## 11. API 设计规范

### 11.1 URL 规范
- 使用 RESTful 风格
- URL 路径使用小写和连字符
- 版本控制：`/api/v1/`

### 11.2 HTTP 方法
- `GET`: 查询
- `POST`: 创建
- `PUT`: 更新
- `DELETE`: 删除

### 11.3 响应格式
```json
{
    "status": "success",
    "data": {},
    "error": null
}
```

## 12. 安全规范

### 12.1 敏感信息
- 禁止硬编码密钥、密码
- 使用环境变量或配置文件管理敏感信息
- 提交前检查代码是否包含敏感信息

### 12.2 输入验证
- 所有用户输入必须验证
- 防止 SQL 注入、XSS 等攻击
- 使用 Gin 的 binding 进行参数验证

## 13. 容器开发规范

### 13.1 开发环境要求
本项目使用 **Docker** + **VS Code Remote-Containers** 进行容器化开发，确保开发环境一致性。

### 13.2 配置文件
项目已配置容器开发相关文件：

| 文件 | 说明 |
|------|------|
| `.devcontainer/docker-compose.yml` | Docker Compose 配置，定义服务和容器网络 |
| `.devcontainer/Dockerfile.Base` | 基础镜像构建文件，预装 Go 工具链和开发工具 |
| `.devcontainer/Dockerfile` | Dev Container 镜像构建文件，基于 Dockerfile.Base |
| `.devcontainer/devcontainer.json` | Dev Container 配置，定义容器环境和 VS Code 设置 |
| `.devcontainer/.dockerignore` | Docker 构建忽略文件 |
| `.devcontainer/Dockerfile.Base.dockerignore` | 基础镜像构建忽略文件 |

### 13.3 容器环境特性
- **基础镜像**: `golang:1.26-bookworm`
- **构建方式**: 基础镜像 + 开发容器分离构建
- **网络模式**: 主机网络模式（`network_mode: host`），共享主机网络
- **Go 版本**: 1.26
- **环境变量**:
  - `GOPATH=/go`
  - `GIN_MODE=debug`
  - `SERVER_ADDRESS=0.0.0.0:8080`
- **预安装开发工具**（基础镜像中安装）:
  - **dlv**: Delve 调试器
  - **staticcheck**: 静态分析工具
  - **gopls**: Go 语言服务器
  - **gotests**: 测试代码生成器
  - **gomodifytags**: Go 标签修改工具
  - **impl**: 接口实现生成器
  - **goplay**: Go Playground 工具
  - **golangci-lint**: 代码质量检查工具

### 13.3.1 分层构建优势
- **Dockerfile.Base**: 预装 Go 工具链和开发工具，可独立构建和更新
- **Dockerfile**: 仅包含工作目录配置，基于 Base 镜像
- **构建缓存**: 修改业务代码不会触发基础工具重新安装
- **网络共享**: 使用主机网络模式，容器与主机网络完全互通

### 13.4 开始容器开发

**前置条件：**
1. 安装 [Docker Desktop](https://www.docker.com/products/docker-desktop/)
2. 安装 VS Code [Remote - Containers](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers) 扩展

**方式一：VS Code Remote-Containers（推荐）**
1. 打开 VS Code，打开项目目录
2. 按 `Ctrl+Shift+P` 打开命令面板
3. 选择 **"Remote-Containers: Reopen in Container"**
4. 等待容器构建完成（首次构建可能需要几分钟）

**方式二：Docker Compose 命令行（需先构建基础镜像）**
```bash
# 1. 先构建基础镜像（首次或更新基础工具时执行）
docker-compose -f .devcontainer/docker-compose.yml build base

# 2. 启动开发容器
docker-compose -f .devcontainer/docker-compose.yml up -d

# 3. 进入容器
docker-compose -f .devcontainer/docker-compose.yml exec app bash

# 4. 停止容器
docker-compose -f .devcontainer/docker-compose.yml down
```

### 13.5 容器内开发命令

```bash
# 编译项目
go build -mod=vendor -o app ./cmd

# 运行测试
go test -mod=vendor ./...

# 启动开发服务器
go run -mod=vendor ./cmd

# 安装依赖
go mod tidy && go mod vendor

# 代码格式化
go fmt ./...

# 静态分析
staticcheck ./...

# 启动调试（VS Code F5）
# 调试配置已在容器中自动配置
```

### 13.6 容器中的 Git 管理

#### 13.6.1 Git 配置
容器已预装 Git，可在容器中可以直接使用 git 命令进行版本控制。

**Git 命令示例：
```bash
# 查看当前状态
git status

# 提交变更
git add .
git commit -m "feat: 新增功能"

# 查看历史记录
git log --oneline

# 拉取更新
git pull

# 推送到远程仓库
git push
```

#### 13.6.2 Git 配置说明
- **Git 配置自动继承**：容器中可以继承主机的 Git 配置（用户名、邮箱等）
- **Git 凭据继承**：容器中使用宿主机的 SSH 密钥和 Git 凭据
- **安全目录配置**：容器启动时自动配置 `/workspace` 为安全目录

#### 13.6.3 VS Code Git 扩展
容器中已预装以下 Git 相关扩展：

| 扩展 | 功能 |
|------|------|
| `eamodio.gitlens` | GitLens - 增强 Git 体验 |
| `donjayamanne.githistory` | Git History - 查看 Git 历史 |
| `mhutchie.git-graph` | Git Graph - Git 图形化查看 |
| `github.vscode-pull-request-github` | GitHub Pull Requests - GitHub PR 管理 |

#### 13.6.4 容器中的 Git 工作流

**推荐工作流：**
1. 在本地或容器中进行代码修改
2. 代码修改会自动同步到容器内
3. 在容器内使用 `git` 命令或 VS Code Git 界面提交变更
4. 在容器或本地提交后，变更也会同步到主机
5. 可以在容器内使用 `git push` 推送到远程仓库

**在容器内使用 git：
```bash
# 在容器内查看 git 状态
docker compose -f .devcontainer/docker-compose.yml exec app git status

# 在容器内提交变更
docker compose -f .devcontainer/docker-compose.yml exec app git add .
docker compose -f .devcontainer/docker-compose.yml exec app git commit -m "提交信息"

# 在容器内查看日志
docker compose -f .devcontainer/docker-compose.yml exec app git log --oneline
```

### 13.7 容器开发注意事项
- ✅ 代码修改会自动同步到容器内
- ✅ 容器内安装的工具不会影响本地环境
- ✅ Git 操作在容器和主机完全同步
- ⚠️ 首次构建容器可能需要较长时间下载依赖
- ⚠️ 确保 Docker Desktop 已启动
- ⚠️ `.git/`、`vendor/` 目录不会被复制到容器镜像中

---

**⚠️ 重要提醒：**
- 每次代码修改后，**必须**运行编译和测试命令
- 确保 `go build` 和 `go test` 都通过后再提交
- 遵循以上规范，确保代码质量和项目稳定性
- **依赖包的添加必须单独提交**，不与业务代码混合
- **推荐使用容器环境进行开发**，确保环境一致性