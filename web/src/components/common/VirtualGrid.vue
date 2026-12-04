<script setup lang="ts" generic="T extends { id: string }">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, shallowRef, watch, type ComponentPublicInstance } from 'vue'

// Document scrolling, variable-height rows, and a small overscan window. The
// caller owns the item markup; this component has no domain or API knowledge.
const props = withDefaults(defineProps<{
  items: T[]
  layout?: 'grid' | 'list'
  estimatedRowHeight?: number
  gap?: number
  total?: number
}>(), { layout: 'grid', estimatedRowHeight: 360, gap: 20 })
defineSlots<{ default(props: { item: T; index: number }): unknown }>()
const root = ref<HTMLElement | null>(null)
const columns = ref(1)
const viewportStart = ref(0)
const viewportEnd = ref(800)
const heights = shallowRef(new Map<number, number>())
const focusedRow = ref(-1)
const elements = new Map<number, HTMLElement>()
let rowObserver: ResizeObserver | undefined
let containerObserver: ResizeObserver | undefined
let frame = 0
let width = 0
let disposed = false

const rowCount = computed(() => Math.ceil(props.items.length / columns.value))
const offsets = computed(() => {
  const result = [0]
  for (let i = 0; i < rowCount.value; i++) {
    result.push(result[i]! + (heights.value.get(i) ?? props.estimatedRowHeight) + props.gap)
  }
  return result
})
const height = computed(() => Math.max(0, offsets.value[rowCount.value]! - props.gap))

function rowAt(position: number) {
  let low = 0, high = rowCount.value
  while (low < high) {
    const mid = (low + high) >>> 1
    if (offsets.value[mid + 1]! <= position) low = mid + 1
    else high = mid
  }
  return low
}

const visibleRows = computed(() => {
  const first = Math.max(0, rowAt(viewportStart.value) - 2)
  const last = Math.min(rowCount.value, rowAt(viewportEnd.value) + 3)
  const indices = new Set<number>()
  for (let i = first; i < last; i++) indices.add(i)
  // Scrolling with the mouse must not unmount the keyboard's focused link.
  if (focusedRow.value >= 0 && focusedRow.value < rowCount.value) indices.add(focusedRow.value)
  return [...indices].sort((a, b) => a - b).map(index => ({
    index,
    top: offsets.value[index]!,
    items: props.items.slice(index * columns.value, (index + 1) * columns.value),
  }))
})

function measureViewport() {
  frame = 0
  if (!root.value) return
  const rect = root.value.getBoundingClientRect()
  const nextColumns = props.layout === 'list' ? 1 : window.innerWidth >= 1024 ? 3 : window.innerWidth >= 640 ? 2 : 1
  if (Math.abs(rect.width - width) > 1 || columns.value !== nextColumns) {
    width = rect.width
    if (columns.value !== nextColumns) focusedRow.value = -1
    columns.value = nextColumns
    heights.value = new Map()
  }
  viewportStart.value = Math.max(0, -rect.top)
  viewportEnd.value = Math.max(0, window.innerHeight - rect.top)
}
function scheduleMeasure() {
  if (!frame && !disposed) frame = requestAnimationFrame(measureViewport)
}
function setRow(index: number, element: Element | ComponentPublicInstance | null) {
  const previous = elements.get(index)
  if (previous === element) return
  if (previous) rowObserver?.unobserve(previous)
  if (element instanceof HTMLElement) {
    elements.set(index, element)
    rowObserver?.observe(element)
  } else elements.delete(index)
}
function releaseFocus() {
  void nextTick(() => {
    if (!root.value?.contains(document.activeElement)) focusedRow.value = -1
  })
}

watch(() => props.layout, () => { width = 0; scheduleMeasure() }, { flush: 'post' })
watch(() => props.items.length, (length, previous) => {
  if (length < previous) { heights.value = new Map(); focusedRow.value = -1 }
  scheduleMeasure()
}, { flush: 'post' })

onMounted(() => {
  rowObserver = new ResizeObserver(entries => {
    const updated = new Map(heights.value)
    let changed = false
    let correction = 0
    for (const entry of entries) {
      const index = Number((entry.target as HTMLElement).dataset.row)
      if (elements.get(index) !== entry.target || index >= rowCount.value) continue
      const measured = entry.contentRect.height
      const previous = updated.get(index) ?? props.estimatedRowHeight
      if (!measured || Math.abs(measured - previous) < 0.5) continue
      // Keep the reading position stable when an earlier row is measured.
      if (offsets.value[index + 1]! <= viewportStart.value) correction += measured - previous
      updated.set(index, measured)
      changed = true
    }
    if (changed) {
      heights.value = updated
      void nextTick(() => {
        if (disposed) return
        if (correction) window.scrollBy({ top: correction, behavior: 'instant' })
        scheduleMeasure()
      })
    }
  })
  elements.forEach(element => rowObserver?.observe(element))
  containerObserver = new ResizeObserver(scheduleMeasure)
  if (root.value) containerObserver.observe(root.value)
  window.addEventListener('scroll', scheduleMeasure, { passive: true })
  window.addEventListener('resize', scheduleMeasure, { passive: true })
  measureViewport()
})
onBeforeUnmount(() => {
  disposed = true
  cancelAnimationFrame(frame)
  rowObserver?.disconnect()
  containerObserver?.disconnect()
  window.removeEventListener('scroll', scheduleMeasure)
  window.removeEventListener('resize', scheduleMeasure)
})
</script>

<template>
  <div ref="root" role="list" class="virtual-grid" :style="{ height: `${height}px` }" @focusout="releaseFocus">
    <div
      v-for="row in visibleRows" :key="`${layout}:${columns}:${row.index}`"
      :ref="element => setRow(row.index, element)" :data-row="row.index"
      role="presentation" class="virtual-grid-row"
      :style="{ top: `${row.top}px`, gridTemplateColumns: `repeat(${columns}, minmax(0, 1fr))`, gap: `${gap}px` }"
      @focusin="focusedRow = row.index"
    >
      <div v-for="(item, offset) in row.items" :key="item.id" role="listitem" class="virtual-grid-item"
        :aria-posinset="row.index * columns + offset + 1" :aria-setsize="total ?? items.length">
        <slot :item="item" :index="row.index * columns + offset" />
      </div>
    </div>
  </div>
</template>

<style scoped>
.virtual-grid { position: relative; min-width: 0; overflow-anchor: none; }
.virtual-grid-row { position: absolute; left: 0; right: 0; display: grid; align-items: stretch; }
.virtual-grid-item { min-width: 0; display: flex; flex-direction: column; }
.virtual-grid-item > :deep(*) { flex: 1; }
</style>
