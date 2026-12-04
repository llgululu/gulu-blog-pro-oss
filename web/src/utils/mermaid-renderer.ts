// Mermaid has global configuration. Serialize theme selection and rendering, and
// keep its measurement DOM out of document flow even when parsing fails.
let queue: Promise<unknown> = Promise.resolve()
let counter = 0
export function renderMermaidDiagram(code: string, dark: boolean, width: number, isCurrent: () => boolean): Promise<string | null> {
  const job = queue.then(async () => {
    const mermaid = (await import('mermaid')).default
    if (!isCurrent()) return null
    const sandbox = document.createElement('div')
    sandbox.setAttribute('aria-hidden', 'true')
    Object.assign(sandbox.style, { position: 'fixed', left: '-100000px', top: '0', width: `${Math.max(240, Math.min(width || 640, 1280))}px`, visibility: 'hidden', pointerEvents: 'none', contain: 'layout style paint', overflow: 'hidden' })
    document.body.append(sandbox)
    try {
      mermaid.initialize({ startOnLoad: false, theme: dark ? 'dark' : 'default', securityLevel: 'strict', suppressErrorRendering: true })
      const result = await mermaid.render(`blog-mermaid-${++counter}`, code, sandbox)
      return result.svg
    } finally { sandbox.remove() }
  })
  queue = job.catch(() => undefined)
  return job
}
