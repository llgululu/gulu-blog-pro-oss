import type { Directive } from 'vue'
import { prefersReducedMotion } from '@/utils/motion'

/**
 * v-reveal — fade/slide an element up when it first enters the viewport.
 * Optional binding value = transition delay in ms.
 * 系统开启“减少动态效果”时直接显示，不注册观察器。
 */
let observer: IntersectionObserver | null = null

function ensureObserver(): IntersectionObserver {
  if (observer) return observer
  observer = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        if (entry.isIntersecting) {
          const target = entry.target as HTMLElement
          target.classList.add('reveal-in')
          // 进场完成后清除交错延迟，避免影响元素后续的 hover 等交互动画
          const delay = Number.parseInt(target.style.transitionDelay, 10) || 0
          window.setTimeout(() => { target.style.transitionDelay = '' }, delay + 800)
          observer?.unobserve(target)
        }
      }
    },
    { threshold: 0.12 },
  )
  return observer
}

export const vReveal: Directive<HTMLElement, number | undefined> = {
  mounted(el, binding) {
    if (prefersReducedMotion()) return
    el.classList.add('reveal')
    if (binding.value) el.style.transitionDelay = `${binding.value}ms`
    ensureObserver().observe(el)
  },
  unmounted(el) {
    observer?.unobserve(el)
  },
}

/**
 * 对容器内匹配选择器的既有元素批量应用滚动进场（用于 v-html 渲染的
 * Markdown 内容），已应用过的元素通过 data-reveal 标记去重。
 */
export function revealChildren(container: HTMLElement, selector: string): void {
  if (prefersReducedMotion()) return
  container.querySelectorAll<HTMLElement>(selector).forEach((el) => {
    if (el.dataset.reveal) return
    el.dataset.reveal = '1'
    el.classList.add('reveal')
    ensureObserver().observe(el)
  })
}
