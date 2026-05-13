import client from './client'
import type { ApiResponse, AIModel, PaginatedData } from '../types'

export async function fetchModels(): Promise<ApiResponse<PaginatedData<AIModel>>> {
  const res = await client.get('/models')
  return res.data
}

export async function fetchModel(id: string): Promise<ApiResponse<AIModel>> {
  const res = await client.get(`/models/${id}`)
  return res.data
}

export async function createModel(data: Partial<AIModel>): Promise<ApiResponse<AIModel>> {
  const res = await client.post('/models', data)
  return res.data
}

export async function updateModel(id: string, data: Partial<AIModel>): Promise<ApiResponse<AIModel>> {
  const res = await client.put(`/models/${id}`, data)
  return res.data
}

export async function deleteModel(id: string): Promise<ApiResponse<null>> {
  const res = await client.delete(`/models/${id}`)
  return res.data
}
