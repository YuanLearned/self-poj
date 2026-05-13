import client from './client'
import type { ApiResponse, HealthStatus } from '../types'

export async function fetchHealth(): Promise<ApiResponse<HealthStatus>> {
  const res = await client.get('/health')
  return res.data
}
