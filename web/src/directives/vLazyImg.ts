import type { Directive } from 'vue'

/**
 * v-lazy-img="'https://...'"  — lazy-load an <img> when it scrolls into view.
 * Shows a shimmer placeholder class until loaded; falls back on error.
 */
const PLACEHOLDER = 'lazy-img-loading'

let observer: IntersectionObserver | null = null
const map = new WeakMap<Element, string>()

function ensureObserver(): IntersectionObserver {
  if (observer) return observer
  observer = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        if (!entry.isIntersecting) continue
        const el = entry.target as HTMLImageElement
        const src = map.get(el)
        if (src) {
          el.src = src
          el.addEventListener(
            'load',
            () => el.classList.remove(PLACEHOLDER),
            { once: true },
          )
          el.addEventListener(
            'error',
            () => el.classList.remove(PLACEHOLDER),
            { once: true },
          )
        }
        observer?.unobserve(el)
        map.delete(el)
      }
    },
    { rootMargin: '200px' },
  )
  return observer
}

export const vLazyImg: Directive<HTMLImageElement, string> = {
  mounted(el, binding) {
    if (!binding.value) return
    el.classList.add(PLACEHOLDER)
    map.set(el, binding.value)
    ensureObserver().observe(el)
  },
  updated(el, binding) {
    if (binding.value && binding.value !== binding.oldValue) {
      map.set(el, binding.value)
      ensureObserver().observe(el)
    }
  },
  unmounted(el) {
    observer?.unobserve(el)
    map.delete(el)
  },
}
