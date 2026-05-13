import client from './client'
import type { ApiResponse, APIKey, PaginatedData } from '../types'

export async function fetchAPIKeys(): Promise<ApiResponse<PaginatedData<APIKey>>> {
  const res = await client.get('/apikeys')
  return res.data
}

export async function fetchAPIKey(id: string): Promise<ApiResponse<APIKey>> {
  const res = await client.get(`/apikeys/${id}`)
  return res.data
}

export async function createAPIKey(data: Partial<APIKey>): Promise<ApiResponse<APIKey>> {
  const res = await client.post('/apikeys', data)
  return res.data
}

export async function updateAPIKey(id: string, data: Partial<APIKey>): Promise<ApiResponse<APIKey>> {
  const res = await client.put(`/apikeys/${id}`, data)
  return res.data
}

export async function deleteAPIKey(id: string): Promise<ApiResponse<null>> {
  const res = await client.delete(`/apikeys/${id}`)
  return res.data
}
