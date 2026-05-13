## 1. 架构设计

```mermaid
graph TB
    subgraph Frontend["前端 React App (端口 5173)"]
        Router["React Router v7"]
        Pages["页面组件"]
        Components["通用组件库"]
        API["API 客户端层"]
        Store["React Context 状态管理"]
    end
    
    subgraph Backend["Go 后端 (Gin, 端口 8080)"]
        REST["RESTful API"]
        WS["WebSocket"]
    end
    
    subgraph AIService["Python AI 服务 (gRPC, 端口 50051)"]
        GRPC["gRPC Server"]
    end
    
    Frontend -->|"HTTP/JSON"| Backend
    Backend -->|"gRPC"| AIService
```

## 2. 技术选型

- **前端框架**：React@19 + TypeScript@5
- **构建工具**：Vite@6
- **样式方案**：Tailwind CSS v4
- **路由**：React Router v7
- **HTTP 客户端**：Axios
- **状态管理**：React Context + useReducer
- **UI 组件库**：自定义组件 + Radix UI 原语
- **图标库**：Lucide React
- **Markdown 渲染**：React Markdown + rehype-highlight
- **代码质量**：ESLint + Prettier

## 3. 路由定义

| 路由 | 页面名称 | 功能 |
|------|----------|------|
| `/` | 控制台 | 系统概览和健康状态 |
| `/conversations` | 对话列表 | 查看所有对话 |
| `/conversations/:id` | 聊天界面 | 与 AI 对话 |
| `/models` | 模型管理 | AI 模型 CRUD |
| `/apikeys` | API 密钥管理 | 第三方密钥管理 |
| `/users` | 用户管理 | 用户 CRUD |
| `/products` | 产品管理 | 产品 CRUD |
| `/logs` | 日志查看 | 请求日志查询 |
| `/logs/errors` | 错误日志 | 错误日志追踪 |

## 4. API 定义

### 4.1 通用类型定义

```typescript
// 通用响应格式
interface ApiResponse<T> {
  code: number
  message: string
  data: T
}

// 分页响应
interface PaginatedData<T> {
  items: T[]
  total: number
  page?: number
  page_size?: number
}

// 用户
interface User {
  id: string
  name: string
  email: string
  password?: string
  age?: number
  created_at: string
  updated_at: string
}

// 产品
interface Product {
  id: string
  name: string
  description: string
  price: number
  stock: number
  created_at: string
  updated_at: string
}

// API 密钥
interface APIKey {
  id: string
  name: string
  api_key: string
  provider: string
  base_url: string
  created_at: string
  updated_at: string
}

// AI 模型
interface AIModel {
  id: string
  name: string
  provider: string
  price_input: number
  price_output: number
  created_at: string
  updated_at: string
}

// 对话
interface Conversation {
  id: string
  title: string
  user_id: string
  system_prompt?: string
  params?: Record<string, any>
  message_count: number
  input_tokens: number
  output_tokens: number
  total_cost: number
  status: string
  last_message_at?: string
  created_at: string
  updated_at: string
}

// 消息
interface Message {
  id: string
  conversation_id: string
  role: string
  content: string
  msg_type: string
  metadata?: Record<string, any>
  sequence: number
  input_tokens: number
  output_tokens: number
  cost: number
  created_at: string
}

// 日志
interface LogEntry {
  id: string
  timestamp: string
  level: string
  method: string
  path: string
  status_code: number
  latency: number
  client_ip: string
  request_id: string
  trace_id?: string
  error_code?: number
  error_message?: string
}

// 聊天请求/响应
interface ChatRequest {
  content: string
}

interface ChatResponse {
  user_message: Message
  assistant_message: Message
}

// 创建对话请求
interface CreateConversationRequest {
  title: string
  user_id: string
  system_prompt?: string
  params?: Record<string, any>
  model_id?: string
}
```

### 4.2 API 端点

| 方法 | 路径 | 说明 | 请求体/参数 |
|------|------|------|-------------|
| GET | `/health` | 健康检查 | - |
| POST | `/api/v1/users` | 创建用户 | `CreateUserRequest` |
| GET | `/api/v1/users` | 用户列表 | `?page=&page_size=` |
| GET | `/api/v1/users/:id` | 用户详情 | - |
| PUT | `/api/v1/users/:id` | 更新用户 | `UpdateUserRequest` |
| DELETE | `/api/v1/users/:id` | 删除用户 | - |
| POST | `/api/v1/products` | 创建产品 | `CreateProductRequest` |
| GET | `/api/v1/products` | 产品列表 | - |
| GET | `/api/v1/products/:id` | 产品详情 | - |
| PUT | `/api/v1/products/:id` | 更新产品 | `UpdateProductRequest` |
| DELETE | `/api/v1/products/:id` | 删除产品 | - |
| POST | `/api/v1/apikeys` | 创建 API 密钥 | `CreateAPIKeyRequest` |
| GET | `/api/v1/apikeys` | 密钥列表 | - |
| GET | `/api/v1/apikeys/:id` | 密钥详情 | - |
| PUT | `/api/v1/apikeys/:id` | 更新密钥 | `UpdateAPIKeyRequest` |
| DELETE | `/api/v1/apikeys/:id` | 删除密钥 | - |
| POST | `/api/v1/models` | 创建模型 | `CreateModelRequest` |
| GET | `/api/v1/models` | 模型列表 | - |
| GET | `/api/v1/models/:id` | 模型详情 | - |
| PUT | `/api/v1/models/:id` | 更新模型 | `UpdateModelRequest` |
| DELETE | `/api/v1/models/:id` | 删除模型 | - |
| POST | `/api/v1/conversations` | 创建对话 | `CreateConversationRequest` |
| GET | `/api/v1/conversations` | 对话列表 | `?user_id=` |
| GET | `/api/v1/conversations/:id` | 对话详情 | - |
| PUT | `/api/v1/conversations/:id` | 更新对话 | `UpdateConversationRequest` |
| DELETE | `/api/v1/conversations/:id` | 删除对话 | - |
| GET | `/api/v1/conversations/:id/messages` | 消息列表 | - |
| POST | `/api/v1/conversations/:id/chat` | 发送消息 | `{ "content": "..." }` |
| GET | `/api/v1/logs` | 日志查询 | `?start_time=&level=&path=&...` |
| GET | `/api/v1/logs/request/:request_id` | 请求日志 | - |
| GET | `/api/v1/logs/trace/:trace_id` | 链路日志 | - |
| GET | `/api/v1/logs/errors` | 错误日志 | `?start_time=&end_time=` |
| GET | `/api/v1/codes` | 错误码列表 | - |

## 5. 组件树结构

```
src/
├── App.tsx                    # 应用根组件
├── main.tsx                   # 入口文件
├── index.css                  # 全局样式 (Tailwind)
├── api/                       # API 客户端
│   ├── client.ts              # Axios 实例配置
│   ├── users.ts               # 用户 API
│   ├── products.ts            # 产品 API
│   ├── conversations.ts       # 对话 API
│   ├── models.ts              # 模型 API
│   ├── apikeys.ts             # API 密钥 API
│   └── logs.ts                # 日志 API
├── types/                     # TypeScript 类型
│   └── index.ts               # 通用类型定义
├── context/                   # 状态管理
│   └── AppContext.tsx          # 全局上下文
├── components/                # 通用组件
│   ├── Layout/                # 布局组件
│   │   ├── Sidebar.tsx        # 侧边导航栏
│   │   ├── Header.tsx         # 顶部栏
│   │   └── Layout.tsx         # 主布局容器
│   ├── DataTable/             # 数据表格
│   │   └── DataTable.tsx
│   ├── Drawer/                # 滑出面板
│   │   └── Drawer.tsx
│   ├── Modal/                 # 模态框
│   │   └── Modal.tsx
│   ├── StatCard/              # 统计卡片
│   │   └── StatCard.tsx
│   ├── FormField/             # 表单控件
│   │   └── FormField.tsx
│   └── ChatBox/               # 聊天组件
│       ├── MessageList.tsx
│       ├── MessageInput.tsx
│       └── ChatBox.tsx
└── pages/                     # 页面组件
    ├── Dashboard/
    │   └── Dashboard.tsx
    ├── Conversations/
    │   ├── ConversationList.tsx
    │   └── ConversationChat.tsx
    ├── Models/
    │   └── ModelManagement.tsx
    ├── APIKeys/
    │   └── APIKeyManagement.tsx
    ├── Users/
    │   └── UserManagement.tsx
    ├── Products/
    │   └── ProductManagement.tsx
    └── Logs/
        └── LogViewer.tsx
```
