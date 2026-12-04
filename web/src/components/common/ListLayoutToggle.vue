<script setup lang="ts">
defineProps<{ modelValue: 'grid' | 'list' }>()
defineEmits<{ 'update:modelValue': [value: 'grid' | 'list'] }>()
</script>

<template>
  <div class="flex items-center gap-1 rounded-md p-1" style="background: var(--bg-tertiary)" role="group" aria-label="显示方式">
    <button
      v-for="view in (['grid', 'list'] as const)"
      :key="view"
      type="button"
      class="w-8 h-7 rounded flex items-center justify-center transition"
      :style="{ background: modelValue === view ? 'var(--bg-secondary)' : 'transparent', color: modelValue === view ? 'var(--accent)' : 'var(--text-secondary)' }"
      :aria-label="view === 'grid' ? '网格视图' : '列表视图'"
      :aria-pressed="modelValue === view"
      @click="$emit('update:modelValue', view)"
    >
      <svg v-if="view === 'grid'" aria-hidden="true" width="15" height="15" viewBox="0 0 24 24" fill="currentColor"><rect x="3" y="3" width="8" height="8" rx="1"/><rect x="13" y="3" width="8" height="8" rx="1"/><rect x="3" y="13" width="8" height="8" rx="1"/><rect x="13" y="13" width="8" height="8" rx="1"/></svg>
      <svg v-else aria-hidden="true" width="15" height="15" viewBox="0 0 24 24" fill="currentColor"><rect x="3" y="4" width="18" height="4" rx="1"/><rect x="3" y="10" width="18" height="4" rx="1"/><rect x="3" y="16" width="18" height="4" rx="1"/></svg>
    </button>
  </div>
</template>
