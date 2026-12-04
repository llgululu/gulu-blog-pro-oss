import type { ExternalLink } from '@/types/site-config'

export function isSafeExternalURL(value: string): boolean {
  if (value.trim() !== value || /\s/.test(value)) return false
  try {
    const url = new URL(value)
    if (/^https?:\/\//i.test(value)) return !!url.hostname
    return /^mailto:[^@?\s]+@[^@?\s]+(?:\?.*)?$/i.test(value)
  } catch {
    return false
  }
}

function isSafeIcon(icon: string): boolean {
  return !icon || /^[a-zA-Z0-9_-]+$/.test(icon) || /^si:[a-zA-Z0-9_-]+$/.test(icon) ||
    (icon.startsWith('/') && !icon.startsWith('//')) ||
    (/^https?:\/\//i.test(icon) && isSafeExternalURL(icon))
}

export function parseExternalLinks(raw: unknown): ExternalLink[] {
  const value: unknown = typeof raw === 'string' ? JSON.parse(raw) : raw
  if (!Array.isArray(value)) throw new Error('外链配置必须是列表')
  const ids = new Set<string>()
  return value.map((item: unknown) => {
    if (!item || typeof item !== 'object') throw new Error('外链配置格式不正确')
    const link = item as Record<string, unknown>
    if (typeof link.id !== 'string' || !link.id.trim() || ids.has(link.id) ||
      typeof link.title !== 'string' || !link.title.trim() ||
      typeof link.url !== 'string' || !isSafeExternalURL(link.url) ||
      (link.icon !== undefined && (typeof link.icon !== 'string' || !isSafeIcon(link.icon)))) {
      throw new Error('外链标题、地址或图标无效，且 ID 必须唯一')
    }
    ids.add(link.id)
    return { id: link.id, title: link.title, url: link.url, icon: (link.icon as string | undefined) ?? '' }
  })
}

/** New lists take precedence, including []; malformed public data falls back safely. */
export function resolveExternalLinks(config?: { external_links?: unknown; social_links?: unknown } | null): ExternalLink[] {
  if (config?.external_links !== undefined && config.external_links !== null && config.external_links !== '') {
    try { return parseExternalLinks(config.external_links) } catch { /* preserve legacy public links */ }
  }
  let legacy = config?.social_links
  try { if (typeof legacy === 'string') legacy = JSON.parse(legacy) } catch { return [] }
  if (!legacy || typeof legacy !== 'object' || Array.isArray(legacy)) return []
  const titles: Record<string, string> = { github: 'GitHub', email: 'Email', twitter: 'Twitter' }
  const icons: Record<string, string> = { github: 'github', email: 'mail', twitter: 'message' }
  return Object.entries(legacy).flatMap(([key, value]) => {
    if (typeof value !== 'string' || !value.trim()) return []
    const name = key.toLowerCase()
    const url = name === 'email' && !/^mailto:/i.test(value) ? `mailto:${value.trim()}` : value.trim()
    return isSafeExternalURL(url) ? [{ id: `legacy-${key}`, title: titles[name] ?? key, url, icon: icons[name] ?? 'link' }] : []
  })
}
