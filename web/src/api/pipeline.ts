import { http } from '@/utils/request'
import { trimTextFields } from '@/utils/form-text'
import { emptyPage } from '@/utils/page'
import type { PaginatedData, PageQuery } from '@/types/api'
import type { Pipeline, PipelineInput, PipelineLog, TestRunResult } from '@/types/pipeline'

export function getAdminPipelines(params: PageQuery = {}) {
  return http
    .get<PaginatedData<Pipeline> | null>('/admin/pipelines', { params: trimTextFields(params, ['keyword']) })
    .then((d) => d ?? emptyPage<Pipeline>())
}

export function getAdminPipeline(id: string) {
  return http.get<Pipeline>(`/admin/pipelines/${id}`)
}

export function createPipeline(data: PipelineInput) {
  return http.post<Pipeline>('/admin/pipelines', trimTextFields(data, ['name', 'description']))
}

export function updatePipeline(id: string, data: Partial<PipelineInput>) {
  return http.put<Pipeline>(`/admin/pipelines/${id}`, trimTextFields(data, ['name', 'description']))
}

export function deletePipeline(id: string) {
  return http.delete<null>(`/admin/pipelines/${id}`)
}

export function togglePipeline(id: string) {
  return http.put<Pipeline>(`/admin/pipelines/${id}/toggle`)
}

export function getPipelineLogs(id: string, params: PageQuery = {}) {
  return http
    .get<PaginatedData<PipelineLog> | null>(`/admin/pipelines/${id}/logs`, { params: trimTextFields(params, ['keyword']) })
    .then((d) => d ?? emptyPage<PipelineLog>())
}

export function getAllPipelineLogs(params: PageQuery & { pipeline_id?: string; status?: string } = {}) {
  return http
    .get<PaginatedData<PipelineLog> | null>('/admin/pipeline-logs', { params: trimTextFields(params, ['keyword']) })
    .then((d) => d ?? emptyPage<PipelineLog>())
}

export function triggerPipeline(id: string, params?: Record<string, unknown>) {
  return http.post<null>(`/admin/pipelines/${id}/trigger`, { params })
}

export function testRunPipeline(data: { code: string; trigger?: string; test_data?: Record<string, unknown>; mock_data?: Record<string, unknown>; timeout?: number }) {
  return http.post<TestRunResult>('/admin/pipelines/test', data, { timeout: 65000 })
}

export function clearAllPipelineLogs() {
  return http.delete<null>('/admin/pipeline-logs')
}
