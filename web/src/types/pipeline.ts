export interface Pipeline {
  id: string
  name: string
  description: string
  trigger: string
  code: string
  enabled: boolean
  timeout: number
  sort_order: number
  created_at: string
  updated_at: string
}

export interface PipelineInput {
  name: string
  description?: string
  trigger: string
  code: string
  enabled?: boolean
  timeout?: number
  sort_order?: number
}

export interface PipelineLog {
  id: string
  pipeline_id: string
  pipeline_name: string
  event: string
  status: string
  input_data: string
  output_data: string
  error: string
  duration: number
  console_log: string
  created_at: string
}

export interface TestRunResult {
  status: string
  output_data: Record<string, unknown> | null
  error: string
  duration: number
  console_log: string
}
