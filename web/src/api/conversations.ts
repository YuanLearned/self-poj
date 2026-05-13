import client from './client'
import type { ApiResponse, Conversation, Message, CreateConversationRequest, ChatRequest, ChatResponse, PaginatedData } from '../types'

export async function fetchConversations(userId?: string): Promise<ApiResponse<PaginatedData<Conversation>>> {
  const params = userId ? { user_id: userId } : {}
  const res = await client.get('/conversations', { params })
  return res.data
}

export async function fetchConversation(id: string): Promise<ApiResponse<Conversation>> {
  const res = await client.get(`/conversations/${id}`)
  return res.data
}

export async function createConversation(data: CreateConversationRequest): Promise<ApiResponse<Conversation>> {
  const res = await client.post('/conversations', data)
  return res.data
}

export async function updateConversation(id: string, data: Partial<Conversation>): Promise<ApiResponse<Conversation>> {
  const res = await client.put(`/conversations/${id}`, data)
  return res.data
}

export async function deleteConversation(id: string): Promise<ApiResponse<null>> {
  const res = await client.delete(`/conversations/${id}`)
  return res.data
}

export async function fetchMessages(conversationId: string): Promise<ApiResponse<Message[]>> {
  const res = await client.get(`/conversations/${conversationId}/messages`)
  return res.data
}

export async function sendMessage(conversationId: string, data: ChatRequest): Promise<ApiResponse<ChatResponse>> {
  const res = await client.post(`/conversations/${conversationId}/chat`, data)
  return res.data
}
