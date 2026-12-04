<script setup lang="ts">
import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { renderMarkdown } from '@/utils/markdown'
import { renderIconSvg } from '@/utils/icons'
import { useImagePreview } from '@/composables/useImagePreview'
import { renderMermaidDiagram } from '@/utils/mermaid-renderer'
import { createMermaidImage } from '@/utils/mermaid-image'
import { bindMermaidCanvas } from '@/utils/mermaid-canvas'
import { revealChildren } from '@/directives/vReveal'
import { useThemeStore } from '@/stores/theme'

const props = withDefaults(defineProps<{ content: string; streaming?: boolean; animate?: boolean }>(), { streaming: false, animate: true })
const emit = defineEmits<{ 'layout-change': [] }>()

const theme = useThemeStore()

const root = ref<HTMLElement | null>(null)
const html = ref('')
const { open, close } = useImagePreview()

const diagramCache = new Map<string, string>()
const diagramFailures = new Set<string>()
const canvasBindings = new Map<HTMLElement, { viewport: HTMLElement; cleanup: () => void }>()
function releaseCanvas(wrapper: HTMLElement) {
  canvasBindings.get(wrapper)?.cleanup()
  canvasBindings.delete(wrapper)
}
function clearCanvases() {
  for (const wrapper of canvasBindings.keys()) releaseCanvas(wrapper)
}
function bindCanvases(el: HTMLElement) {
  el.querySelectorAll<HTMLElement>('.mermaid-diagram:not(.mermaid-pending)').forEach(wrapper => {
    const viewport = wrapper.querySelector<HTMLElement>('.mermaid-viewport')
    if (!viewport || canvasBindings.get(wrapper)?.viewport === viewport) return
    releaseCanvas(wrapper)
    canvasBindings.set(wrapper, { viewport, cleanup: bindMermaidCanvas(wrapper) })
  })
}
let disposed = false
function diagramKey(index: number, code: string) { return `${theme.isDark}:${index}:${code}` }
let renderVersion = 0
let renderTimer = 0
// A Mermaid label may contain its own HTML images. Only its gallery adapter
// represents the diagram; embedded label assets are not separate article images.
const previewImageSelector = 'img:not(.mermaid-preview img)'

function displayDiagram(wrapper: HTMLElement, svg: string, index: number) {
  const background = getComputedStyle(root.value ?? document.documentElement).getPropertyValue('--bg-secondary').trim()
  const image = createMermaidImage(svg, background, `图表 ${index + 1}`)
  // Keep the original SVG in the article, including its text and linked assets.
  // The hidden image is the adapter used by the shared image gallery only.
  image.hidden = true
  const viewport = document.createElement('div')
  viewport.className = 'mermaid-viewport'
  viewport.tabIndex = 0
  viewport.setAttribute('role', 'region')
  viewport.setAttribute('aria-label', `${image.alt}画布：拖动平移，方向键移动，加减键缩放，0 键适配`)
  viewport.style.setProperty('--diagram-height', `${Math.max(192, Math.min(480, image.height + 32))}px`)
  const preview = document.createElement('div')
  preview.className = 'mermaid-preview'
  preview.dataset.width = String(image.width)
  preview.dataset.height = String(image.height)
  preview.innerHTML = svg
  const diagram = preview.querySelector('svg')!
  diagram.style.maxWidth = 'none'
  diagram.style.width = `${image.width}px`
  diagram.style.height = `${image.height}px`
  viewport.append(preview, image)
  const toolbar = document.createElement('div')
  toolbar.className = 'mermaid-toolbar'
  toolbar.setAttribute('role', 'group')
  toolbar.setAttribute('aria-label', `${image.alt}操作`)
  const scale = document.createElement('output')
  scale.className = 'mermaid-scale'
  scale.hidden = true
  scale.setAttribute('aria-live', 'off')
  const controls = [
    ['in', '放大', 'zoom-in'],
    ['out', '缩小', 'zoom-out'],
    ['view', '查看大图', 'expand'],
  ] as const
  for (const [action, label, icon] of controls) {
    const control = document.createElement('button')
    control.type = 'button'
    control.className = 'mermaid-expand'
    if (action !== 'view') control.dataset.canvasAction = action
    control.setAttribute('aria-label', `${label}：${image.alt}`)
    control.innerHTML = renderIconSvg(icon, 18)
    toolbar.append(control)
  }
  // A reused v-html wrapper may already own a canvas from the previous theme.
  releaseCanvas(wrapper)
  wrapper.replaceChildren(viewport, toolbar, scale)
  wrapper.classList.remove('mermaid-pending')
}

function bindImagePreviews(el: HTMLElement) {
  el.querySelectorAll<HTMLImageElement>(previewImageSelector).forEach((img) => {
    if (img.dataset.bound) return
    img.dataset.bound = '1'
    if (!img.hidden) {
      img.classList.add('cursor-zoom-in')
      img.loading = 'lazy'
      img.tabIndex = 0
      img.setAttribute('role', 'button')
      img.setAttribute('aria-label', img.alt ? `预览图片：${img.alt}` : '预览图片')
    }
    const preview = (event: Event) => {
      event.preventDefault()
      // Mermaid images arrive asynchronously. Read the current document order
      // when opening, including images that were added after this listener.
      const images = Array.from(el.querySelectorAll<HTMLImageElement>(previewImageSelector))
      open(images.map((image) => ({ src: image.currentSrc || image.src, alt: image.alt })), images.indexOf(img))
    }
    img.addEventListener('click', preview)
    img.addEventListener('keydown', (event) => {
      if (event.key === 'Enter' || event.key === ' ') preview(event)
    })
  })
  el.querySelectorAll<HTMLButtonElement>('.mermaid-expand:not([data-canvas-action])').forEach((button) => {
    if (button.dataset.bound) return
    button.dataset.bound = '1'
    button.addEventListener('click', () => {
      button.closest('.mermaid-diagram')?.querySelector<HTMLImageElement>('.mermaid-image')?.click()
    })
  })
}

function render() {
  window.clearTimeout(renderTimer); renderTimer = 0
  if (disposed) return
  close()
  clearCanvases()
  const version = ++renderVersion
  const template = document.createElement('template')
  template.innerHTML = renderMarkdown(props.content)
  template.content.querySelectorAll<HTMLElement>('pre.mermaid-src').forEach((block, index) => {
    const code = block.querySelector('code')?.textContent || ''
    const key = diagramKey(index, code)
    const wrapper = document.createElement('div')
    wrapper.className = 'mermaid-diagram'
    const cached = diagramCache.get(key)
    if (cached) displayDiagram(wrapper, cached, index)
    else {
      wrapper.classList.add('mermaid-pending')
      wrapper.textContent = props.streaming ? '图表正在生成，完成后显示' : diagramFailures.has(key) ? '图表语法未完整，请检查 Mermaid 源码' : '正在绘制图表…'
    }
    block.insertAdjacentElement('afterend', wrapper)
  })
  html.value = template.innerHTML
  nextTick(() => enhance(version))
}

/** Wire up copy buttons + image lightbox + mermaid rendering. */
async function enhance(version: number) {
  // Skip stale renders (user typed more while we were awaiting)
  if (disposed || version !== renderVersion) return

  const el = root.value
  if (!el) return

  el.querySelectorAll<HTMLButtonElement>('.md-code-copy').forEach((btn) => {
    if (btn.dataset.bound) return
    btn.dataset.bound = '1'
    btn.addEventListener('click', () => {
      const code = btn.closest('.md-code')?.querySelector('code')?.textContent ?? ''
      navigator.clipboard?.writeText(code).then(() => {
        btn.innerHTML = `${renderIconSvg('check', 14)} 已复制`
        setTimeout(() => (btn.innerHTML = `${renderIconSvg('copy', 14)} 复制`), 1500)
      })
    })
  })

  bindImagePreviews(el)
  bindCanvases(el)

  // 正文大块元素（图片/代码块/引用/表格）滚动进场
  // Animate bounded diagram frames, never their full-height gallery adapters.
  if (props.animate && !props.streaming) revealChildren(el, 'img:not(.mermaid-diagram img), pre, blockquote, table, .mermaid-diagram')
  emit('layout-change')

  // Streaming fences are incomplete documents. Defer parsing until generation
  // stops; cached, unchanged diagrams are included synchronously above.
  if (props.streaming) return
  const blocks = Array.from(el.querySelectorAll<HTMLElement>('pre.mermaid-src'))
  for (const [index, block] of blocks.entries()) {
    const code = block.querySelector('code')?.textContent || ''
    const key = diagramKey(index, code)
    if (diagramCache.has(key) || diagramFailures.has(key)) continue
    const wrapper = block.nextElementSibling as HTMLElement | null
    if (!wrapper) continue
    try {
      const svg = await renderMermaidDiagram(code, theme.isDark, el.clientWidth, () => !disposed && version === renderVersion && !props.streaming)
      if (!svg) return
      if (disposed || version !== renderVersion) return
      displayDiagram(wrapper, svg, index)
      if (diagramCache.size >= 32) diagramCache.delete(diagramCache.keys().next().value!)
      diagramCache.set(key, svg)
      bindImagePreviews(el)
      bindCanvases(el)
    } catch {
      if (disposed || version !== renderVersion) return
      if (diagramFailures.size >= 32) diagramFailures.clear()
      diagramFailures.add(key)
      wrapper.textContent = '图表语法未完整，请检查 Mermaid 源码'
    }
    emit('layout-change')
  }
}

watch(() => props.content, () => {
  if (!props.streaming) render()
  else if (!renderTimer) renderTimer = window.setTimeout(render, 120)
})
watch(() => theme.isDark, render)
watch(() => props.streaming, render)
onMounted(render)

onUnmounted(() => { clearCanvases(); window.clearTimeout(renderTimer); disposed = true; ++renderVersion; diagramCache.clear(); diagramFailures.clear() })
</script>

<template>
  <div ref="root" class="blog-markdown prose-blog" v-html="html" />
</template>

<style scoped>
.blog-markdown { min-width: 0; max-width: 100%; }
.blog-markdown :deep(.mermaid-diagram) { box-sizing: border-box; min-width: 0; max-width: 100%; }
.blog-markdown :deep(.mermaid-pending) { height: 10rem; display: flex; align-items: center; justify-content: center; padding: 1rem; color: var(--text-secondary); font-size: .8125rem; overflow: hidden; }
</style>
