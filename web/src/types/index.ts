export interface ApiResponse<T> {
  code: number
  message: string
  data: T
}

export interface PaginatedData<T> {
  items: T[]
  total: number
  page?: number
  page_size?: number
}

export interface User {
  id: string
  name: string
  email: string
  password?: string
  age?: number
  created_at: string
  updated_at: string
}

export interface Product {
  id: string
  name: string
  description: string
  price: number
  stock: number
  created_at: string
  updated_at: string
}

export interface APIKey {
  id: string
  name: string
  api_key: string
  provider: string
  base_url: string
  enabled: boolean
  created_at: string
  updated_at: string
}

export interface AIModel {
  id: string
  name: string
  display_name: string
  provider: string
  model_type: string
  price_input: number
  price_output: number
  enabled: boolean
  api_key_id?: string
  edges?: {
    api_key?: APIKey
  }
  created_at: string
  updated_at: string
}

export interface Conversation {
  id: string
  title: string
  user_id: string
  system_prompt?: string
  params?: Record<string, unknown>
  model_id?: string
  edges?: {
    model?: AIModel
  }
  message_count: number
  input_tokens: number
  output_tokens: number
  total_cost: number
  status: string
  last_message_at?: string
  created_at: string
  updated_at: string
}

export interface Message {
  id: string
  conversation_id: string
  role: string
  content: string
  content_type: string
  meta?: Record<string, unknown>
  sequence: number
  input_tokens: number
  output_tokens: number
  cost: number
  created_at: string
}

export interface LogEntry {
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

export interface ChatRequest {
  content: string
}

export interface ChatResponse {
  user_message: Message
  assistant_message: Message
}

export interface CreateConversationRequest {
  title: string
  user_id: string
  system_prompt?: string
  params?: Record<string, unknown>
  model_id?: string
}

export interface CreateAPIKeyRequest {
  name: string
  provider: string
  api_key: string
  base_url?: string
  enabled?: boolean
}

export interface CreateModelRequest {
  name: string
  display_name: string
  provider: string
  model_type: string
  price_input?: number
  price_output?: number
  api_key_id?: string
}

export interface DashboardStats {
  conversations: number
  models: number
  api_keys: number
  users: number
  recent_chats: RecentChatItem[]
}

export interface RecentChatItem {
  id: string
  title: string
  model_name: string
  updated_at: string
  cost: number
}

export interface HealthStatus {
  status: string
  uptime: string
  version: string
}
