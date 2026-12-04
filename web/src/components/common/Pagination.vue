<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{ page: number; pageCount: number; siblings?: number; compact?: boolean }>(),
  { siblings: 1 },
)
const emit = defineEmits<{ (e: 'update:page', page: number): void }>()

// build page list with ellipsis, e.g. [1, '…', 4, 5, 6, '…', 20]
const items = computed<(number | '…')[]>(() => {
  const { page, pageCount, siblings } = props
  const total = pageCount
  if (total <= 1) return [1]
  const range: (number | '…')[] = []
  const left = Math.max(2, page - siblings)
  const right = Math.min(total - 1, page + siblings)
  range.push(1)
  if (left > 2) range.push('…')
  for (let i = left; i <= right; i++) range.push(i)
  if (right < total - 1) range.push('…')
  if (total > 1) range.push(total)
  return range
})

function go(p: number) {
  if (p >= 1 && p <= props.pageCount && p !== props.page) emit('update:page', p)
}
</script>

<template>
  <nav v-if="pageCount > 1" class="pagination flex flex-wrap items-center justify-center gap-1.5" :class="compact ? 'pagination--compact mt-4 pt-3 border-t' : 'mt-8'" aria-label="分页">
    <button
      class="btn btn-ghost px-3 py-1.5 text-sm disabled:opacity-40"
      type="button"
      aria-label="上一页"
      :disabled="page <= 1"
      @click="go(page - 1)"
    >
      ‹
    </button>
    <span v-if="compact" class="pagination-count min-w-0 flex-1 text-center text-xs tabular-nums" style="color: var(--text-secondary)" aria-live="polite">第 {{ page }} / {{ pageCount }} 页</span>
    <template v-for="(it, i) in (compact ? [] : items)" :key="i">
      <span v-if="it === '…'" class="px-2 select-none" style="color: var(--text-secondary)">…</span>
      <button
        v-else
        class="min-w-[36px] h-9 px-2 rounded-md text-sm transition font-mono"
        :class="it === page ? '' : 'btn-ghost'"
        :style="
          it === page
            ? 'background:var(--accent);color:var(--on-accent);font-weight:600'
            : ''
        "
        @click="go(it as number)"
      >
        {{ it }}
      </button>
    </template>
    <button
      class="btn btn-ghost px-3 py-1.5 text-sm disabled:opacity-40"
      type="button"
      aria-label="下一页"
      :disabled="page >= pageCount"
      @click="go(page + 1)"
    >
      ›
    </button>
  </nav>
</template>

<style scoped>
.pagination button {
  flex-shrink: 0;
}
.pagination-count {
  overflow-wrap: anywhere;
}
@media (any-pointer: coarse) {
  .pagination--compact button {
    min-width: 44px;
    min-height: 44px;
  }
}
</style>
