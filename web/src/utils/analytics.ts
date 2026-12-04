// 第三方统计脚本加载器（百度统计）。
// 脚本地址是厂商固定 URL，站点 token 来自管理员维护的公开站点配置；
// 注入一次 per 文档，SPA 路由切换时向百度统计补发 _trackPageview。

declare global {
  interface Window {
    _hmt?: unknown[][]
  }
}

let documentTracked = false

export function hasAnalyticsRun(): boolean {
  return documentTracked
}

export interface AnalyticsHandle {
  notifyRouteChange(path: string): void
}

const BAIDU_TOKEN_PATTERN = /^[A-Za-z0-9_-]+$/

export function initAnalytics(config: Record<string, string> | null | undefined): AnalyticsHandle | null {
  if (documentTracked || !config) return null
  const raw = config as Record<string, unknown>
  const enabled = (key: string) => raw[key] === 'true' || raw[key] === true
  const baiduToken = enabled('baidu_tongji_enabled') ? String(raw.baidu_tongji_token ?? '').trim() : ''
  // 无效格式的 token 直接跳过注入，绝不拼进脚本 URL
  const baiduOk = BAIDU_TOKEN_PATTERN.test(baiduToken)
  if (!baiduOk) return null
  documentTracked = true

  window._hmt = window._hmt || []
  const script = document.createElement('script')
  script.async = true
  script.src = `https://hm.baidu.com/hm.js?${baiduToken}`
  document.head.appendChild(script)

  return {
    // 首次进入的页面浏览由脚本加载时自动上报，这里只处理 SPA 内的后续切换
    notifyRouteChange(path: string) {
      window._hmt?.push(['_trackPageview', path])
    },
  }
}
