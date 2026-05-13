import client from './client'
import type { ApiResponse, Product, PaginatedData } from '../types'

export async function fetchProducts(): Promise<ApiResponse<PaginatedData<Product>>> {
  const res = await client.get('/products')
  return res.data
}

export async function fetchProduct(id: string): Promise<ApiResponse<Product>> {
  const res = await client.get(`/products/${id}`)
  return res.data
}

export async function createProduct(data: Partial<Product>): Promise<ApiResponse<Product>> {
  const res = await client.post('/products', data)
  return res.data
}

export async function updateProduct(id: string, data: Partial<Product>): Promise<ApiResponse<Product>> {
  const res = await client.put(`/products/${id}`, data)
  return res.data
}

export async function deleteProduct(id: string): Promise<ApiResponse<null>> {
  const res = await client.delete(`/products/${id}`)
  return res.data
}
