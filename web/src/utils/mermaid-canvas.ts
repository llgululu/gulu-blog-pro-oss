/** Pan/zoom belongs to the inline diagram; gallery navigation stays with ViewerJS. */
export function bindMermaidCanvas(wrapper: HTMLElement): () => void {
  const viewport = wrapper.querySelector<HTMLElement>('.mermaid-viewport')!
  const content = wrapper.querySelector<HTMLElement>('.mermaid-preview')!
  const output = wrapper.querySelector<HTMLOutputElement>('.mermaid-scale')!
  const width = Number(content.dataset.width), height = Number(content.dataset.height)
  const events = new AbortController()
  const pointers = new Map<number, { x: number; y: number }>()
  let scale = 1, x = 0, y = 0, fitted = true
  const fitScale = () => Math.min(1, Math.max(1, viewport.clientWidth - 32) / width, Math.max(1, viewport.clientHeight - 32) / height)
  const minimum = () => fitScale() / 4

  function paint() {
    const w = viewport.clientWidth, h = viewport.clientHeight
    // Keep a diagram within reach, even after a large pan or container resize.
    // Fitted and small diagrams must remain draggable too; only fit() centers.
    x = Math.max(32 - width * scale, Math.min(w - 32, x))
    y = Math.max(32 - height * scale, Math.min(h - 32, y))
    content.style.transform = `translate(${x}px, ${y}px) scale(${scale})`
    output.textContent = `${Math.round(scale * 100)}%`
    wrapper.querySelector<HTMLButtonElement>('[data-canvas-action="in"]')!.disabled = scale >= 8
    wrapper.querySelector<HTMLButtonElement>('[data-canvas-action="out"]')!.disabled = scale <= minimum()
  }
  function fit() {
    fitted = true
    scale = fitScale()
    x = (viewport.clientWidth - width * scale) / 2
    y = (viewport.clientHeight - height * scale) / 2
    paint()
  }
  function zoom(next: number, cx = viewport.clientWidth / 2, cy = viewport.clientHeight / 2) {
    fitted = false
    next = Math.max(minimum(), Math.min(8, next))
    x = cx - (cx - x) * next / scale
    y = cy - (cy - y) * next / scale
    scale = next
    paint()
  }
  function point(event: PointerEvent) {
    const rect = viewport.getBoundingClientRect()
    return { x: event.clientX - rect.left, y: event.clientY - rect.top }
  }
  function gesture() {
    const [a, b] = Array.from(pointers.values())
    if (!a) return null
    return b ? { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2, distance: Math.hypot(b.x - a.x, b.y - a.y) } : { ...a, distance: 0 }
  }
  viewport.addEventListener('pointerdown', event => {
    if (event.button !== 0 || (event.target as Element).closest('a')) return
    event.preventDefault()
    viewport.focus({ preventScroll: true })
    pointers.set(event.pointerId, point(event))
    if (event.isTrusted) viewport.setPointerCapture(event.pointerId)
    viewport.classList.add('is-dragging')
  }, { signal: events.signal })
  viewport.addEventListener('pointermove', event => {
    if (!pointers.has(event.pointerId)) return
    const before = gesture()!
    pointers.set(event.pointerId, point(event))
    const after = gesture()!
    if (before.distance > 0 && after.distance > 0) zoom(scale * after.distance / before.distance, before.x, before.y)
    fitted = false
    x += after.x - before.x
    y += after.y - before.y
    paint()
  }, { signal: events.signal })
  function end(event: PointerEvent) {
    pointers.delete(event.pointerId)
    if (viewport.hasPointerCapture(event.pointerId)) viewport.releasePointerCapture(event.pointerId)
    if (!pointers.size) viewport.classList.remove('is-dragging')
  }
  for (const name of ['pointerup', 'pointercancel', 'lostpointercapture'] as const) viewport.addEventListener(name, end, { signal: events.signal })
  viewport.addEventListener('dblclick', event => {
    if ((event.target as Element).closest('a')) return
    event.preventDefault()
    fit()
  }, { signal: events.signal })
  viewport.addEventListener('wheel', event => {
    if (!event.ctrlKey && !event.metaKey) return
    event.preventDefault()
    const rect = viewport.getBoundingClientRect()
    const delta = event.deltaY * (event.deltaMode === 1 ? 16 : event.deltaMode === 2 ? viewport.clientHeight : 1)
    zoom(scale * Math.exp(-Math.max(-100, Math.min(100, delta)) * .01), event.clientX - rect.left, event.clientY - rect.top)
  }, { passive: false, signal: events.signal })
  viewport.addEventListener('keydown', event => {
    if (event.target !== viewport || event.ctrlKey || event.metaKey || event.altKey) return
    if (event.key === '+' || event.key === '=') zoom(scale * 1.25)
    else if (event.key === '-') zoom(scale / 1.25)
    else if (event.key === '0' || event.key === 'Home') fit()
    else if (event.key === '1') zoom(1)
    else if (event.key.startsWith('Arrow')) {
      const step = event.shiftKey ? 100 : 40
      if (event.key === 'ArrowLeft') x -= step
      if (event.key === 'ArrowRight') x += step
      if (event.key === 'ArrowUp') y -= step
      if (event.key === 'ArrowDown') y += step
      fitted = false
      paint()
    } else return
    event.preventDefault()
  }, { signal: events.signal })
  wrapper.addEventListener('click', event => {
    const action = (event.target as Element).closest<HTMLButtonElement>('[data-canvas-action]')?.dataset.canvasAction
    if (action === 'in') zoom(scale * 1.25)
    if (action === 'out') zoom(scale / 1.25)
    if (action === 'actual') zoom(1)
    if (action === 'fit') fit()
  }, { signal: events.signal })
  const observer = new ResizeObserver(() => { if (fitted) fit(); else paint() })
  observer.observe(viewport)
  fit()
  return () => {
    observer.disconnect()
    events.abort()
    for (const id of pointers.keys()) if (viewport.hasPointerCapture(id)) viewport.releasePointerCapture(id)
    pointers.clear()
    viewport.classList.remove('is-dragging')
  }
}
