<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, useId, watch } from 'vue'
import AppIcon from '@/components/common/AppIcon.vue'

const props = withDefaults(defineProps<{
  modelValue: boolean
  title?: string
  busy?: boolean
}>(), { title: 'AI 助手', busy: false })
const emit = defineEmits<{ 'update:modelValue': [open: boolean]; stop: [] }>()
const panelID = useId(), titleID = useId()
const launcher = ref<HTMLButtonElement | null>(null)
const panel = ref<HTMLElement | null>(null)
const viewport = reactive({ width: window.innerWidth, height: window.visualViewport?.height || window.innerHeight, top: window.visualViewport?.offsetTop || 0 })
const size = reactive({ width: Math.min(420, viewport.width - 32), height: Math.min(640, viewport.height - 112) })
const position = reactive({ x: Math.max(16, viewport.width - size.width - 24), y: Math.max(16, viewport.height - size.height - 96) })
type ResizeDirection = 'n' | 's' | 'e' | 'w' | 'ne' | 'nw' | 'se' | 'sw'
const resizeHandles: { direction: ResizeDirection; label: string }[] = [
  { direction: 'n', label: '上边缘' }, { direction: 's', label: '下边缘' },
  { direction: 'e', label: '右边缘' }, { direction: 'w', label: '左边缘' },
  { direction: 'ne', label: '右上角' }, { direction: 'nw', label: '左上角' },
  { direction: 'se', label: '右下角' }, { direction: 'sw', label: '左下角' },
]
interface ResizeOrigin { x: number; y: number; width: number; height: number }
let resizing: (ResizeOrigin & { direction: ResizeDirection; pointerID: number; clientX: number; clientY: number; element: HTMLElement }) | null = null
const isResizing = ref(false)
let positioned = false
let drag: { pointerID: number; clientX: number; clientY: number; x: number; y: number } | null = null

function clampPosition() {
  position.x = Math.max(16, Math.min(position.x, viewport.width - size.width - 16))
  position.y = Math.max(16, Math.min(position.y, viewport.height - size.height - 16))
}

function updateViewport() {
  endResize()
  viewport.width = window.visualViewport?.width || window.innerWidth
  viewport.height = window.visualViewport?.height || window.innerHeight
  viewport.top = window.visualViewport?.offsetTop || 0
  const availableWidth = Math.max(0, viewport.width - 32), availableHeight = Math.max(0, viewport.height - 32)
  size.width = Math.max(Math.min(320, availableWidth), Math.min(size.width, availableWidth))
  size.height = Math.max(Math.min(280, availableHeight), Math.min(size.height, availableHeight))
  clampPosition()
}

const panelStyle = computed(() => ({
  left: `${position.x}px`, top: `${viewport.top + position.y}px`,
  width: `${size.width}px`, height: `${size.height}px`,
  maxWidth: `${Math.max(0, viewport.width - 32)}px`, maxHeight: `${Math.max(0, viewport.height - 32)}px`,
  minWidth: `${Math.min(320, Math.max(0, viewport.width - 32))}px`,
  minHeight: `${Math.min(280, Math.max(0, viewport.height - 32))}px`,
}))

function resizeFrom(origin: ResizeOrigin, direction: ResizeDirection, dx: number, dy: number) {
  const minWidth = Math.min(320, Math.max(0, viewport.width - 32))
  const minHeight = Math.min(280, Math.max(0, viewport.height - 32))
  let left = origin.x, right = origin.x + origin.width
  let top = origin.y, bottom = origin.y + origin.height
  if (direction.includes('w')) left = Math.max(16, Math.min(origin.x + dx, right - minWidth))
  if (direction.includes('e')) right = Math.min(viewport.width - 16, Math.max(right + dx, left + minWidth))
  if (direction.includes('n')) top = Math.max(16, Math.min(origin.y + dy, bottom - minHeight))
  if (direction.includes('s')) bottom = Math.min(viewport.height - 16, Math.max(bottom + dy, top + minHeight))
  position.x = left; position.y = top
  size.width = right - left; size.height = bottom - top
}
function startResize(event: PointerEvent, direction: ResizeDirection) {
  if (event.button !== 0 || !event.isPrimary) return
  event.preventDefault(); event.stopPropagation(); endDrag(); endResize()
  const element = event.currentTarget as HTMLElement
  resizing = { direction, pointerID: event.pointerId, clientX: event.clientX, clientY: event.clientY, x: position.x, y: position.y, width: size.width, height: size.height, element }
  isResizing.value = true
  element.setPointerCapture(event.pointerId)
}
function moveResize(event: PointerEvent) {
  if (!resizing || resizing.pointerID !== event.pointerId) return
  resizeFrom(resizing, resizing.direction, event.clientX - resizing.clientX, event.clientY - resizing.clientY)
}
function endResize() {
  const previous = resizing
  resizing = null; isResizing.value = false
  if (previous?.element.hasPointerCapture(previous.pointerID)) previous.element.releasePointerCapture(previous.pointerID)
}
function resizeByKeyboard(event: KeyboardEvent, direction: ResizeDirection) {
  const step = event.shiftKey ? 32 : 16
  const offsets: Record<string, [number, number]> = { ArrowLeft: [-step, 0], ArrowRight: [step, 0], ArrowUp: [0, -step], ArrowDown: [0, step] }
  const offset = offsets[event.key]
  if (!offset) return
  event.preventDefault(); event.stopPropagation()
  resizeFrom({ x: position.x, y: position.y, width: size.width, height: size.height }, direction, ...offset)
}

function startDrag(event: PointerEvent) {
  if (event.button !== 0 || !event.isPrimary) return
  event.preventDefault()
  endResize()
  drag = { pointerID: event.pointerId, clientX: event.clientX, clientY: event.clientY, x: position.x, y: position.y }
  ;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId)
}

function moveDrag(event: PointerEvent) {
  if (!drag || drag.pointerID !== event.pointerId) return
  position.x = drag.x + event.clientX - drag.clientX
  position.y = drag.y + event.clientY - drag.clientY
  clampPosition()
}

function endDrag() { drag = null }
function moveByKeyboard(event: KeyboardEvent) {
  const offsets: Record<string, [number, number]> = { ArrowLeft: [-16, 0], ArrowRight: [16, 0], ArrowUp: [0, -16], ArrowDown: [0, 16] }
  const offset = offsets[event.key]
  if (!offset) return
  event.preventDefault()
  position.x += offset[0]; position.y += offset[1]
  clampPosition()
}

async function minimize() {
  endDrag(); endResize()
  emit('update:modelValue', false)
  await nextTick()
  launcher.value?.focus({ preventScroll: true })
}

watch(() => props.modelValue, async open => {
  if (!open) { endDrag(); endResize(); return }
  updateViewport()
  if (!positioned) {
    position.x = viewport.width - size.width - 24
    position.y = viewport.height - size.height - 96
    clampPosition()
    positioned = true
  }
  await nextTick()
  panel.value?.focus({ preventScroll: true })
})

onMounted(() => {
  window.addEventListener('resize', updateViewport)
  window.visualViewport?.addEventListener('resize', updateViewport)
  window.visualViewport?.addEventListener('scroll', updateViewport)

})
onBeforeUnmount(() => {
  endDrag(); endResize()
  window.removeEventListener('resize', updateViewport)
  window.visualViewport?.removeEventListener('resize', updateViewport)
  window.visualViewport?.removeEventListener('scroll', updateViewport)
})
</script>

<template>
  <Teleport to="body">
    <section
      v-show="modelValue"
      :id="panelID"
      ref="panel"
      class="floating-assistant-panel"
      :class="{ 'floating-assistant-panel--resizing': isResizing }"
      role="dialog"
      aria-modal="false"
      :aria-labelledby="titleID"
      :style="panelStyle"
      tabindex="-1"
      @keydown.esc="!$event.defaultPrevented && minimize()"
    >
      <header class="floating-assistant-header">
        <div class="floating-assistant-handle" role="group" tabindex="0" aria-label="拖动标题移动助手，或使用方向键调整位置" title="拖动移动，方向键微调" @pointerdown="startDrag" @pointermove="moveDrag" @pointerup="endDrag" @pointercancel="endDrag" @lostpointercapture="endDrag" @keydown="moveByKeyboard">
          <AppIcon name="message" :size="18" />
          <h2 :id="titleID" class="font-display text-base truncate">{{ title }}</h2>
          <span v-if="busy" class="meta-mono text-xs ml-auto">处理中</span>
        </div>
        <button type="button" class="btn btn-ghost p-2 shrink-0" aria-label="收起 AI 助手" title="收起" @click="minimize"><AppIcon name="close" :size="18" /></button>
      </header>
      <div class="floating-assistant-content"><slot /></div>
      <button v-for="handle in resizeHandles" :key="handle.direction" type="button" class="floating-assistant-resize" :data-direction="handle.direction" :aria-label="`调整${handle.label}大小，方向键微调，Shift 加速`" :aria-controls="panelID" :title="`拖动${handle.label}调整大小`" @pointerdown="startResize($event, handle.direction)" @pointermove="moveResize" @pointerup="endResize" @pointercancel="endResize" @lostpointercapture="endResize" @keydown="resizeByKeyboard($event, handle.direction)" />
    </section>
    <div class="floating-assistant-launcher">
      <button v-if="busy && !modelValue" type="button" class="btn btn-ghost floating-assistant-stop" @click="emit('stop')"><AppIcon name="pause" />停止生成</button>
      <button ref="launcher" type="button" class="floating-assistant-button" :aria-expanded="modelValue" :aria-controls="panelID" :aria-label="modelValue ? '收起 AI 助手' : busy ? '打开 AI 助手，正在处理' : '打开 AI 助手'" :title="modelValue ? '收起 AI 助手' : 'AI 助手'" @click="modelValue ? minimize() : emit('update:modelValue', true)">
        <svg class="assistant-spark" aria-hidden="true" viewBox="0 0 32 32" fill="none"><path d="M17 5c0 7-4 11-11 11 7 0 11 4 11 11 0-7 4-11 11-11-7 0-11-4-11-11Z" fill="currentColor"/><path d="M6 3v6M3 6h6" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"/></svg>
        <span class="floating-assistant-label" aria-hidden="true">AI</span>
        <span v-if="busy" class="floating-assistant-activity" aria-hidden="true" />
      </button>
    </div>
  </Teleport>
</template>

<style scoped>
.floating-assistant-panel{position:fixed;z-index:50;display:flex;flex-direction:column;overflow:hidden;box-sizing:border-box;border:1px solid var(--border);border-radius:var(--radius-lg);background:var(--bg-primary);color:var(--text-primary);box-shadow:var(--glass-shadow)}
.floating-assistant-header{display:flex;align-items:center;gap:8px;padding:8px 12px;border-bottom:1px solid var(--border);flex-shrink:0}
.floating-assistant-handle{display:flex;align-items:center;gap:10px;flex:1;min-width:0;min-height:36px;cursor:move;touch-action:none;user-select:none;border-radius:var(--radius-sm)}
.floating-assistant-handle:focus-visible{outline:2px solid var(--accent);outline-offset:2px}
.floating-assistant-content{flex:1;min-width:0;min-height:0;overflow:hidden}
.floating-assistant-launcher{position:fixed;right:max(24px,env(safe-area-inset-right));bottom:max(24px,env(safe-area-inset-bottom));z-index:50;display:flex;align-items:center;gap:12px}
.floating-assistant-button{position:relative;display:flex;align-items:center;justify-content:center;width:60px;height:60px;flex-shrink:0;border:1px solid var(--accent);border-radius:22px;background:var(--bg-primary);color:var(--accent);box-shadow:0 6px 24px color-mix(in srgb,var(--accent) 16%,transparent),var(--glass-shadow);cursor:pointer;transition:transform .18s ease,box-shadow .18s ease}
.floating-assistant-button:hover{transform:translateY(-2px);box-shadow:0 10px 30px color-mix(in srgb,var(--accent) 24%,transparent),var(--glass-shadow)}
.assistant-spark{width:34px;height:34px}.floating-assistant-label{position:absolute;right:8px;bottom:6px;font:700 9px var(--font-mono);letter-spacing:.04em}
@media(prefers-reduced-motion:reduce){.floating-assistant-button{transition:none}.floating-assistant-button:hover{transform:none}}
.floating-assistant-button:focus-visible{outline:2px solid var(--accent);outline-offset:4px}
.floating-assistant-badge{position:absolute;right:5px;bottom:5px;font-family:var(--font-mono);font-size:9px;font-weight:700;line-height:1}
.floating-assistant-activity{position:absolute;top:1px;right:1px;width:10px;height:10px;border:2px solid var(--bg-primary);border-radius:50%;background:var(--text-primary)}
.floating-assistant-stop{background:var(--bg-primary);border:1px solid var(--border);box-shadow:var(--glass-shadow)}
@media(max-width:639px){.floating-assistant-launcher{right:max(16px,env(safe-area-inset-right));bottom:max(16px,env(safe-area-inset-bottom))}}
</style>

<style scoped>
.floating-assistant-panel--resizing { user-select: none; }
.floating-assistant-resize { position: absolute; z-index: 2; margin: 0; padding: 0; border: 0; background: transparent; touch-action: none; }
.floating-assistant-resize[data-direction="n"], .floating-assistant-resize[data-direction="s"] { left: 14px; right: 14px; height: 8px; cursor: ns-resize; }
.floating-assistant-resize[data-direction="n"] { top: 0; }
.floating-assistant-resize[data-direction="s"] { bottom: 0; }
.floating-assistant-resize[data-direction="e"], .floating-assistant-resize[data-direction="w"] { top: 14px; bottom: 14px; width: 8px; cursor: ew-resize; }
.floating-assistant-resize[data-direction="e"] { right: 0; }
.floating-assistant-resize[data-direction="w"] { left: 0; }
.floating-assistant-resize[data-direction="ne"], .floating-assistant-resize[data-direction="nw"], .floating-assistant-resize[data-direction="se"], .floating-assistant-resize[data-direction="sw"] { width: 16px; height: 16px; z-index: 3; }
.floating-assistant-resize[data-direction="ne"] { top: 0; right: 0; cursor: nesw-resize; }
.floating-assistant-resize[data-direction="nw"] { top: 0; left: 0; cursor: nwse-resize; }
.floating-assistant-resize[data-direction="se"] { bottom: 0; right: 0; cursor: nwse-resize; }
.floating-assistant-resize[data-direction="sw"] { bottom: 0; left: 0; cursor: nesw-resize; }
.floating-assistant-resize[data-direction="se"]::after { content: ''; position: absolute; right: 4px; bottom: 4px; width: 6px; height: 6px; border-right: 1px solid var(--text-secondary); border-bottom: 1px solid var(--text-secondary); opacity: .6; }
.floating-assistant-resize:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; border-radius: 3px; }
</style>
