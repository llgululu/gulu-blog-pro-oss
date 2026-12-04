// 前台页面浏览埋点：匿名访客 ID + 页面路径上报。
// PV/UV 与来源统计以此为准（后端 pageviews 集合），与 API 请求日志分离。

const VISITOR_ID_KEY = 'gulu_vid'

function getVisitorId(): string {
  try {
    let vid = localStorage.getItem(VISITOR_ID_KEY)
    if (!vid) {
      vid = crypto.randomUUID?.() ?? `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`
      localStorage.setItem(VISITOR_ID_KEY, vid)
    }
    return vid
  } catch {
    return 'anon' // localStorage 不可用（隐私模式等）时退化为 IP 粒度
  }
}

interface PageviewOptions {
  // 首次落地页携带 document.referrer（站内来源不携带）；SPA 切页标记为站内浏览
  initial?: boolean
}

export function sendPageview(path: string, options: PageviewOptions = {}): void {
  try {
    const payload: { path: string; vid: string; referer: string; internal: boolean } = {
      path,
      vid: getVisitorId(),
      referer: '',
      internal: !options.initial,
    }
    if (options.initial && document.referrer && !document.referrer.startsWith(location.origin)) {
      payload.referer = document.referrer
    }
    void fetch('/api/stats/pageview', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
      keepalive: true,
    }).catch(() => { /* 埋点失败静默，不影响页面 */ })
  } catch {
    /* ignore */
  }
}
