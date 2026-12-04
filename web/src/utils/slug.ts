const allowedSlug = /^[A-Za-z0-9_-]+$/

export const SLUG_CHARACTERS_HINT = '仅支持英文字母、数字、- 和 _'

export function isValidSlug(value: string): boolean {
  return !value.trim() || allowedSlug.test(value)
}

export function filterSlugInput(value: string): string {
  return value.replace(/[^A-Za-z0-9_-]/g, '')
}

/** A stable UUID for a pending create, including browsers without crypto.randomUUID. */
export function createRandomSlug(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(16))
  bytes[6] = (bytes[6]! & 0x0f) | 0x40
  bytes[8] = (bytes[8]! & 0x3f) | 0x80
  const hex = Array.from(bytes, byte => byte.toString(16).padStart(2, '0')).join('')
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`
}
