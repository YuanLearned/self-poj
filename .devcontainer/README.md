# Development Container

基于 Docker Compose 的开发环境配置

## 使用方式

### 方式一：VS Code Dev Containers

1. 确保已安装 [VS Code](https://code.visualstudio.com/) 和 [Dev Containers 扩展](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers)

2. 在 VS Code 中打开项目文件夹

3. 按 `F1` 或 `Ctrl+Shift+P`，输入并选择 `Dev Containers: Reopen in Container`

4. 等待容器启动完成

### 方式二：命令行

```bash
# 启动开发环境
docker-compose up -d

# 进入容器
docker-compose exec app bash

# 查看日志
docker-compose logs -f app

# 停止环境
docker-compose down
```

## 包含的服务

| 服务 | 端口 | 说明 |
|------|------|------|
| app | 8080 | Gin 应用 |
| clickhouse | 8123, 9000 | ClickHouse 数据库 |

## VS Code 配置

### 自动安装的扩展

- **Go**: Go 语言支持
- **Docker**: Docker 支持
- **YAML**: YAML 格式支持
- **GitLens**: Git 增强
- **Prettier**: 代码格式化
- **ESLint**: 代码检查

### 配置的设置

- Go 环境: `/go`
- Go 版本: `1.26`
- 格式化工具: `gofmt`
- 代码检查: `golangci-lint`
- 调试器: `Delve`

## 常用命令

```bash
# 在容器内运行应用
cd /workspace && go run cmd/main.go

# 运行测试
cd /workspace && go test -mod=vendor ./...

# 生成 Ent 代码
cd /workspace/ent && go generate ./schema

# 构建项目
cd /workspace && go build -o bin/app cmd/main.go
```

## 调试

VS Code 已配置好调试功能：

1. 在代码中设置断点
2. 按 `F5` 启动调试
3. 使用调试面板进行调试

## 端口转发

| 端口 | 服务 | 访问方式 |
|------|------|----------|
| 8080 | Gin Server | http://localhost:8080 |
| 8123 | ClickHouse HTTP | http://localhost:8123 |
| 9000 | ClickHouse TCP | localhost:9000 |

## 故障排除

### 问题：容器启动失败

```bash
# 查看详细日志
docker-compose logs app

# 重建容器
docker-compose build --no-cache app
docker-compose up -d
```

### 问题：端口已被占用

修改 `docker-compose.yml` 中的端口映射，或停止占用端口的服务。

### 问题：vendor 目录缺失

```bash
docker-compose exec app bash -c "go mod tidy && go mod vendor"
```

## 更多信息

- [Dev Containers 文档](https://code.visualstudio.com/docs/devcontainers/containers)
- [Go 官方文档](https://go.dev/doc/)
- [Gin 框架文档](https://gin-gonic.com/)
