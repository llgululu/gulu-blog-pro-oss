import type { CustomizationConfig, CustomizationLanguage } from '@/types/customization'

export const CUSTOMIZATION_MAX_BYTES = 128 * 1024
export const CUSTOMIZATION_LANGUAGES: CustomizationLanguage[] = ['html', 'css', 'js']

export function defaultCustomization(): CustomizationConfig {
  return { enabled: true, html: '', css: '', js: '' }
}

export function codeByteLength(code: string): number {
  return new TextEncoder().encode(code).byteLength
}

export function encodeCustomization(config: CustomizationConfig): string {
  for (const language of CUSTOMIZATION_LANGUAGES) {
    if (codeByteLength(config[language]) > CUSTOMIZATION_MAX_BYTES) {
      throw new Error(`${language.toUpperCase()} 不能超过 128 KiB，请缩短代码后保存`)
    }
  }
  return JSON.stringify(config)
}

export function decodeCustomization(raw: unknown): {
  config: CustomizationConfig
  error: string | null
} {
  if (raw === undefined) return { config: defaultCustomization(), error: null }
  try {
    if (typeof raw !== 'string') throw new Error('定制化配置必须是 JSON 字符串')
    const value: unknown = JSON.parse(raw)
    if (!value || typeof value !== 'object' || Array.isArray(value)) {
      throw new Error('定制化配置必须是 JSON 对象')
    }
    const config = value as Record<string, unknown>
    if (Object.keys(config).length !== 4 || typeof config.enabled !== 'boolean'
      || CUSTOMIZATION_LANGUAGES.some((language) => typeof config[language] !== 'string')) {
      throw new Error('定制化配置字段不完整或类型错误')
    }
    const parsed: CustomizationConfig = {
      enabled: config.enabled,
      html: config.html as string,
      css: config.css as string,
      js: config.js as string,
    }
    encodeCustomization(parsed)
    return { config: parsed, error: null }
  } catch (error) {
    return {
      config: { ...defaultCustomization(), enabled: false },
      error: (error as Error).message,
    }
  }
}

export function customizationRecoveryUrl(): string {
  const url = new URL('/', window.location.origin)
  url.searchParams.set('customization', 'off')
  return url.href
}
