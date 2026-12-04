<script setup lang="ts">
import { useGlobalSearch } from '@/composables/useGlobalSearch'

const props = withDefaults(defineProps<{ compact?: boolean }>(), { compact: false })
const { openSearch } = useGlobalSearch()
</script>

<template>
  <button
    class="relative flex items-center gap-2 px-3 rounded-full transition-all duration-300 cursor-pointer"
    :class="[props.compact ? 'h-9' : 'h-10']"
    style="background: var(--bg-tertiary); border: 1px solid var(--border)"
    @click="openSearch"
  >
    <svg
      width="16" height="16" viewBox="0 0 24 24" fill="none"
      stroke="currentColor" stroke-width="2" style="color: var(--text-secondary)"
    >
      <circle cx="11" cy="11" r="7" />
      <path d="M21 21l-4.3-4.3" stroke-linecap="round" />
    </svg>
    <span class="text-sm" style="color: var(--text-secondary); min-width: 80px">搜索全站…</span>
    <kbd
      v-if="!props.compact"
      class="hidden md:inline-block text-[10px] font-mono px-1.5 py-0.5 rounded"
      style="background: var(--bg-secondary); color: var(--text-secondary); border: 1px solid var(--border)"
    >
      ⌘K
    </kbd>
  </button>
</template>
