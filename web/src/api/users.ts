import client from './client'
import type { ApiResponse, User, PaginatedData } from '../types'

export async function fetchUsers(page = 1, pageSize = 20): Promise<ApiResponse<PaginatedData<User>>> {
  const res = await client.get('/users', { params: { page, page_size: pageSize } })
  return res.data
}

export async function fetchUser(id: string): Promise<ApiResponse<User>> {
  const res = await client.get(`/users/${id}`)
  return res.data
}

export async function createUser(data: Partial<User>): Promise<ApiResponse<User>> {
  const res = await client.post('/users', data)
  return res.data
}

export async function updateUser(id: string, data: Partial<User>): Promise<ApiResponse<User>> {
  const res = await client.put(`/users/${id}`, data)
  return res.data
}

export async function deleteUser(id: string): Promise<ApiResponse<null>> {
  const res = await client.delete(`/users/${id}`)
  return res.data
}
