import type {
  CustomizationConfig,
  CustomizationLifecycle,
  CustomizationRouteChange,
} from '@/types/customization'

const SCRIPT_TIMEOUT = 15000
const STYLE_ID = 'blog-custom-style'

// This remains true after cleanup: arbitrary third-party globals need a fresh
// document when entering the admin area, even if their DOM nodes were removed.
let documentCustomized = false
const recoveryDisabled = new URLSearchParams(window.location.search).get('customization') === 'off'

export function hasCustomizationRun(): boolean {
  return documentCustomized
}

export interface CustomizationRuntime {
  start(config: CustomizationConfig): Promise<void>
  notifyRouteChange(change: CustomizationRouteChange): void
  dispose(): void
}

export function createCustomizationRuntime(container: HTMLElement): CustomizationRuntime {
  const routeCallbacks = new Set<(change: CustomizationRouteChange) => void>()
  const cleanupCallbacks = new Set<() => void>()
  const nodes = new Set<HTMLElement>()
  const pendingLoads = new Set<() => void>()
  let disposed = false
  let started = false
  let ready = false
  let pendingRoute: CustomizationRouteChange | null = null

  function safely(callback: () => void) {
    try {
      callback()
    } catch (error) {
      console.error('[博客定制化] 回调执行失败', error)
    }
  }

  const lifecycle: CustomizationLifecycle = {
    onRouteChange(callback) {
      if (!disposed) routeCallbacks.add(callback)
      return () => routeCallbacks.delete(callback)
    },
    onCleanup(callback) {
      if (!disposed) cleanupCallbacks.add(callback)
      return () => cleanupCallbacks.delete(callback)
    },
  }

  function notifyRouteChange(change: CustomizationRouteChange) {
    if (disposed || !started) return
    if (!ready) {
      pendingRoute = { from: pendingRoute?.from ?? change.from, to: change.to }
      return
    }
    for (const callback of [...routeCallbacks]) safely(() => callback(change))
  }

  async function activateScript(original: HTMLScriptElement) {
    if (disposed) return
    const type = original.getAttribute('type')?.trim().toLowerCase() ?? ''
    if (type && type !== 'module' && !/^(?:text|application)\/(?:java|ecma)script(?:\s*;.*)?$/.test(type)) {
      return // JSON-LD and other data scripts stay inert.
    }

    const script = document.createElement('script')
    // Dynamic classic scripts default to async. Explicitly preserve source order
    // unless the author opted into async or module loading.
    script.async = original.hasAttribute('async')
    for (const attribute of original.attributes) script.setAttribute(attribute.name, attribute.value)
    script.textContent = original.textContent
    nodes.add(script)

    const waitForLoad = !!script.src && !script.async && type !== 'module'
    if (!waitForLoad) {
      script.addEventListener('error', () => {
        if (!disposed) console.error('[博客定制化] 脚本加载失败', script.src || '内联脚本')
      }, { once: true })
      original.replaceWith(script)
      return
    }

    await new Promise<void>((resolve) => {
      let settled = false
      let timeout = 0
      const finish = () => {
        if (settled) return
        settled = true
        window.clearTimeout(timeout)
        script.removeEventListener('load', finish)
        script.removeEventListener('error', fail)
        pendingLoads.delete(finish)
        resolve()
      }
      const fail = () => {
        if (!disposed) console.error('[博客定制化] 脚本加载失败', script.src)
        finish()
      }
      pendingLoads.add(finish)
      script.addEventListener('load', finish, { once: true })
      script.addEventListener('error', fail, { once: true })
      timeout = window.setTimeout(() => {
        if (!disposed) console.error('[博客定制化] 脚本加载超时', script.src)
        script.remove()
        finish()
      }, SCRIPT_TIMEOUT)
      original.replaceWith(script)
    })
  }

  async function start(config: CustomizationConfig) {
    if (started || disposed || recoveryDisabled || !config.enabled) return
    started = true
    if (!config.html && !config.css && !config.js) return
    documentCustomized = true
    window.guluCustomization = lifecycle

    if (config.css) {
      const style = document.createElement('style')
      style.id = STYLE_ID
      style.textContent = config.css
      document.head.appendChild(style)
      nodes.add(style)
    }

    // Only administrator-authored site configuration reaches this container.
    // Unlike v-html, script recreation below also executes embedded scripts.
    container.innerHTML = config.html
    for (const script of [...container.querySelectorAll<HTMLScriptElement>('script')]) {
      await activateScript(script)
      if (disposed) return
    }

    if (config.js && !disposed) {
      const script = document.createElement('script')
      script.textContent = `${config.js}\n//# sourceURL=gulu-customization.js`
      container.appendChild(script)
      nodes.add(script)
    }
    if (disposed) return
    ready = true
    if (pendingRoute) {
      const change = pendingRoute
      pendingRoute = null
      notifyRouteChange(change)
    }
  }

  function dispose() {
    if (disposed) return
    disposed = true
    for (const finish of [...pendingLoads]) finish()
    for (const callback of [...cleanupCallbacks]) safely(callback)
    cleanupCallbacks.clear()
    routeCallbacks.clear()
    for (const node of nodes) node.remove()
    nodes.clear()
    container.replaceChildren()
    if (window.guluCustomization === lifecycle) delete window.guluCustomization
  }

  return { start, notifyRouteChange, dispose }
}
