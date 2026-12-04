const KEY = 'blog-fp'

/** Stable per-browser fingerprint used for like toggling. */
export function getFingerprint(): string {
  let fp = localStorage.getItem(KEY)
  if (!fp) {
    const seed = `${navigator.userAgent}|${screen.width}x${screen.height}|${Intl.DateTimeFormat().resolvedOptions().timeZone}|${Math.random()}`
    let hash = 0
    for (let i = 0; i < seed.length; i++) {
      hash = (hash << 5) - hash + seed.charCodeAt(i)
      hash |= 0
    }
    fp = Math.abs(hash).toString(36) + Date.now().toString(36)
    localStorage.setItem(KEY, fp)
  }
  return fp
}
