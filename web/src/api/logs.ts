import client from './client'
import type { ApiResponse, LogEntry, PaginatedData } from '../types'

export interface LogQuery {
  start_time?: string
  end_time?: string
  level?: string
  method?: string
  path?: string
  status_code?: number
  limit?: number
  offset?: number
}

export async function fetchLogs(params?: LogQuery): Promise<ApiResponse<PaginatedData<LogEntry>>> {
  const res = await client.get('/logs', { params })
  return res.data
}

export async function fetchRequestLog(requestId: string): Promise<ApiResponse<LogEntry>> {
  const res = await client.get(`/logs/request/${requestId}`)
  return res.data
}

export async function fetchTraceLogs(traceId: string): Promise<ApiResponse<LogEntry[]>> {
  const res = await client.get(`/logs/trace/${traceId}`)
  return res.data
}

export async function fetchErrorLogs(startTime?: string, endTime?: string): Promise<ApiResponse<LogEntry[]>> {
  const params: Record<string, string> = {}
  if (startTime) params.start_time = startTime
  if (endTime) params.end_time = endTime
  const res = await client.get('/logs/errors', { params })
  return res.data
}
