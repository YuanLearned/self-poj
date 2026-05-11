# Gin 项目开发规范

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
gin-demo/
├── cmd/                    # 程序入口
│   └── main.go
├── config/                 # 配置管理
│   └── config.go
├── handlers/               # HTTP 处理函数
│   ├── health.go
│   └── hello.go
├── router/                 # 路由设置
│   └── router.go
├── internal/               # 内部包（可选扩展）
├── vendor/                 # 依赖管理（必须）
├── go.mod                  # Go 模块定义
└── go.sum                  # 依赖校验
```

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
4. 提交 `go.mod`、`go.sum` 和 `vendor/` 目录

### 4.3 构建命令
```bash
# 开发环境构建
go build -mod=vendor -o <output> ./cmd

# 生产环境构建
GOOS=linux GOARCH=amd64 go build -mod=vendor -o <output> ./cmd
```

## 5. 错误处理规范

### 5.1 错误返回
- 使用 Go 的错误处理机制
- 错误信息应包含上下文信息
- 避免忽略错误（使用 `_` 忽略错误需有充分理由）

### 5.2 HTTP 错误响应
```go
c.JSON(http.StatusBadRequest, gin.H{
    "error": "错误信息",
})
```

## 6. 配置管理规范

### 6.1 环境变量
- 服务地址：`SERVER_ADDRESS`（默认：`:8080`）
- 运行模式：`GIN_MODE`（可选：`debug`、`release`、`test`）

### 6.2 配置加载
- 使用 `config.LoadConfig()` 加载配置
- 配置项应有默认值
- 敏感信息不得硬编码

## 7. Git 提交规范

### 7.1 提交信息格式
```
<类型>: <描述>

[可选的详细说明]
```

### 7.2 提交类型
- `feat`: 新功能
- `fix`: 修复 bug
- `docs`: 文档更新
- `test`: 测试相关
- `refactor`: 重构
- `chore`: 构建或辅助工具更新

## 8. 质量检查

### 8.1 必须执行的检查
每次提交前必须执行：
1. ✅ 编译检查：`go build -mod=vendor ./cmd`
2. ✅ 测试检查：`go test -mod=vendor ./...`
3. ✅ 代码格式化：`go fmt ./...`

### 8.2 可选的代码质量工具
- `go vet`: 静态分析
- `golangci-lint`: 综合代码检查（可选）

## 9. API 设计规范

### 9.1 URL 规范
- 使用 RESTful 风格
- URL 路径使用小写和连字符
- 版本控制：`/api/v1/`

### 9.2 HTTP 方法
- `GET`: 查询
- `POST`: 创建
- `PUT`: 更新
- `DELETE`: 删除

### 9.3 响应格式
```json
{
    "status": "success",
    "data": {},
    "error": null
}
```

## 10. 安全规范

### 10.1 敏感信息
- 禁止硬编码密钥、密码
- 使用环境变量或配置文件管理敏感信息
- 提交前检查代码是否包含敏感信息

### 10.2 输入验证
- 所有用户输入必须验证
- 防止 SQL 注入、XSS 等攻击
- 使用 Gin 的 binding 进行参数验证

---

**⚠️ 重要提醒：**
- 每次代码修改后，**必须**运行编译和测试命令
- 确保 `go build` 和 `go test` 都通过后再提交
- 遵循以上规范，确保代码质量和项目稳定性
