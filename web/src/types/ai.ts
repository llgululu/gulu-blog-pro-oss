export interface AIModelOption { id: string; name: string; model: string }
export interface AIModelConfig extends AIModelOption { protocol: string; base_url: string; enabled: boolean; max_output_tokens?: number; has_api_key?: boolean; api_key_mask?: string; api_key?: string; clear_api_key?: boolean }
export interface AIConfig { revision: number; enabled: boolean; default_model_id: string; models: AIModelConfig[] }
export interface AIModelsView { enabled: boolean; default_model_id: string; models: AIModelOption[] }
