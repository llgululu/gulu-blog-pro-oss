import { http } from '@/utils/request'
import type { AIConfig, AIModelConfig, AIModelsView } from '@/types/ai'
export const getAIConfig = () => http.get<AIConfig>('/admin/ai/config')
export const saveAIConfig = (input: AIConfig) => http.put<AIConfig>('/admin/ai/config', { ...input, models: input.models.map(({ has_api_key, api_key_mask, ...model }) => model) })
export const getAIModels = () => http.get<AIModelsView>('/admin/ai/models')
export const testAIModel = ({ has_api_key, api_key_mask, ...input }: AIModelConfig) => http.post('/admin/ai/test', input, { timeout: 35000 })
