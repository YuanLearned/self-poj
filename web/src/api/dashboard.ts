import type { ApiResponse, DashboardStats } from '../types'

const BASE_URL = '/api/v1'

export async function fetchDashboardStats(): Promise<ApiResponse<DashboardStats>> {
  const res = await fetch(`${BASE_URL}/dashboard/stats`)
  if (!res.ok) {
    throw new Error(`HTTP ${res.status}`)
  }
  return res.json()
}
