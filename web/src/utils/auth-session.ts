let refreshing: Promise<void> | null = null
let onAuthLost: (() => void) | null = null

export function setAuthLostHandler(fn: () => void) { onAuthLost = fn }
export function notifyAuthLost() { onAuthLost?.() }

async function performRefresh(): Promise<void> {
  const controller = new AbortController()
  const timer = window.setTimeout(() => controller.abort(), 15000)
  try {
    const response = await fetch('/api/auth/refresh', {
      method: 'POST', credentials: 'include', signal: controller.signal,
    })
    const body = await response.json()
    if (!response.ok || body.code !== 0) throw new Error('登录已失效，请重新登录')
  } finally { window.clearTimeout(timer) }
}

export function refreshSession(): Promise<void> {
  if (!refreshing) refreshing = performRefresh()
    .catch(error => { notifyAuthLost(); throw error })
    .finally(() => { refreshing = null })
  return refreshing
}
