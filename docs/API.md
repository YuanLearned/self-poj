# API 文档

## 基础信息

- **基础URL**: `http://localhost:8080`
- **内容类型**: `application/json`
- **字符编码**: `UTF-8`

## 通用响应格式

### 成功响应
```json
{
    "code": 200,
    "message": "success",
    "data": {}
}
```

### 错误响应
```json
{
    "code": 1001,
    "message": "用户不存在",
    "error": "用户不存在",
    "fields": {
        "user_id": "abc123"
    },
    "stack": "..."
}
```

## 认证

部分接口可能需要认证（待实现）

## 接口列表

---

### 健康检查

#### GET /health

检查服务健康状态

**响应示例**
```json
{
    "code": 200,
    "message": "OK",
    "data": "pong"
}
```

---

### 用户管理

#### POST /api/v1/users

创建新用户

**请求体**
```json
{
    "name": "张三",
    "email": "zhangsan@example.com",
    "password": "password123",
    "age": 25
}
```

**响应示例 (201)**
```json
{
    "code": 201,
    "message": "创建成功",
    "data": {
        "id": "018d1c2e-7f00-8000-8000-000000000001",
        "name": "张三",
        "email": "zhangsan@example.com",
        "age": 25,
        "created_at": "2024-01-15T10:30:00Z",
        "updated_at": "2024-01-15T10:30:00Z"
    }
}
```

**错误响应 (400)**
```json
{
    "code": 5003,
    "message": "数据验证失败",
    "error": "Key: 'CreateUserRequest.Email' Error:Field validation for 'Email' failed on the 'email' tag"
}
```

---

#### GET /api/v1/users

获取用户列表

**查询参数**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | int | 否 | 页码 (默认: 1) |
| page_size | int | 否 | 每页数量 (默认: 10) |

**响应示例 (200)**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "items": [...],
        "total": 100,
        "page": 1,
        "page_size": 10
    }
}
```

---

#### GET /api/v1/users/:id

获取单个用户

**路径参数**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | string | 是 | 用户ID (UUID) |

**响应示例 (200)**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "id": "018d1c2e-7f00-8000-8000-000000000001",
        "name": "张三",
        "email": "zhangsan@example.com",
        "age": 25,
        "created_at": "2024-01-15T10:30:00Z",
        "updated_at": "2024-01-15T10:30:00Z"
    }
}
```

**错误响应 (404)**
```json
{
    "code": 1001,
    "message": "用户不存在",
    "fields": {
        "user_id": "invalid-id"
    }
}
```

---

#### PUT /api/v1/users/:id

更新用户

**路径参数**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | string | 是 | 用户ID (UUID) |

**请求体**
```json
{
    "name": "张三更新",
    "age": 26
}
```

**响应示例 (201)**
```json
{
    "code": 201,
    "message": "更新成功",
    "data": {
        "id": "018d1c2e-7f00-8000-8000-000000000001",
        "name": "张三更新",
        "email": "zhangsan@example.com",
        "age": 26,
        "created_at": "2024-01-15T10:30:00Z",
        "updated_at": "2024-01-15T11:00:00Z"
    }
}
```

---

#### DELETE /api/v1/users/:id

删除用户

**路径参数**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | string | 是 | 用户ID (UUID) |

**响应示例 (200)**
```json
{
    "code": 200,
    "message": "删除成功"
}
```

---

### 产品管理

#### POST /api/v1/products

创建产品

**请求体**
```json
{
    "name": "iPhone 15",
    "description": "苹果手机",
    "price": 6999.00,
    "stock": 100
}
```

**响应示例 (201)**
```json
{
    "code": 201,
    "message": "创建成功",
    "data": {
        "id": "018d1c2e-7f00-8000-8000-000000000002",
        "name": "iPhone 15",
        "description": "苹果手机",
        "price": 6999.00,
        "stock": 100,
        "created_at": "2024-01-15T10:30:00Z",
        "updated_at": "2024-01-15T10:30:00Z"
    }
}
```

---

#### GET /api/v1/products

获取产品列表

**响应示例 (200)**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "items": [...],
        "total": 50
    }
}
```

---

#### GET /api/v1/products/:id

获取单个产品

**响应示例 (200)**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "id": "018d1c2e-7f00-8000-8000-000000000002",
        "name": "iPhone 15",
        "description": "苹果手机",
        "price": 6999.00,
        "stock": 100
    }
}
```

---

#### PUT /api/v1/products/:id

更新产品

#### DELETE /api/v1/products/:id

删除产品

---

### 错误码

#### GET /api/v1/codes

获取所有错误码列表

**响应示例 (200)**
```json
{
    "code": 200,
    "message": "success",
    "data": [
        {
            "code": 1001,
            "message": "用户不存在",
            "http_status": 404
        },
        ...
    ]
}
```

---

#### GET /api/v1/codes/export

导出错误码 (支持格式: json, yaml)

**查询参数**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| format | string | 否 | 导出格式 (默认: json) |

**响应示例**
- `format=json`: 返回 JSON 文件
- `format=yaml`: 返回 YAML 文件

---

### 日志查询

#### GET /api/v1/logs

查询 HTTP 日志

**查询参数**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| start_time | string | 否 | 开始时间 (ISO8601) |
| end_time | string | 否 | 结束时间 (ISO8601) |
| level | string | 否 | 日志级别 (INFO/WARN/ERROR) |
| path | string | 否 | 请求路径 (模糊匹配) |
| status_code | int | 否 | HTTP 状态码 |
| method | string | 否 | HTTP 方法 |
| client_ip | string | 否 | 客户端IP |
| request_id | string | 否 | 请求ID |
| trace_id | string | 否 | 链路ID |
| error_code | int | 否 | 业务错误码 |
| keyword | string | 否 | 关键词 (模糊匹配) |
| limit | int | 否 | 返回数量 (默认: 100, 最大: 1000) |
| offset | int | 否 | 偏移量 (默认: 0) |

**响应示例 (200)**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "total": 1000,
        "limit": 10,
        "offset": 0,
        "items": [
            {
                "id": "log-uuid-123",
                "timestamp": "2024-01-15T10:30:00Z",
                "level": "INFO",
                "method": "GET",
                "path": "/api/v1/users",
                "status_code": 200,
                "latency": 0.025,
                "client_ip": "192.168.1.1",
                "request_id": "req-uuid-456"
            }
        ]
    }
}
```

---

#### GET /api/v1/logs/request/:request_id

按请求ID查询日志

**响应示例 (200)**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "total": 1,
        "limit": 1,
        "offset": 0,
        "items": [...]
    }
}
```

---

#### GET /api/v1/logs/trace/:trace_id

按链路ID查询日志

**响应示例 (200)**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "total": 5,
        "limit": 100,
        "offset": 0,
        "items": [...]
    }
}
```

---

#### GET /api/v1/logs/errors

查询错误日志

**响应示例 (200)**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "total": 100,
        "limit": 100,
        "offset": 0,
        "items": [
            {
                "id": "error-uuid-789",
                "timestamp": "2024-01-15T10:30:00Z",
                "error_code": 1001,
                "error_message": "用户不存在",
                "stack_trace": "...",
                "request_id": "req-uuid-456",
                "trace_id": "trace-uuid-101"
            }
        ]
    }
}
```

---

## HTTP 状态码

| 状态码 | 说明 |
|--------|------|
| 200 | 成功 |
| 201 | 创建成功 |
| 400 | 请求参数错误 |
| 404 | 资源不存在 |
| 409 | 资源冲突 (如重复) |
| 500 | 服务器内部错误 |
| 504 | 网关超时 |

## 错误码分类

| 范围 | 说明 |
|------|------|
| 1001-1999 | 用户相关错误 |
| 2001-2999 | 产品相关错误 |
| 4001-4999 | 参数相关错误 |
| 5001-5999 | 通用错误 |
