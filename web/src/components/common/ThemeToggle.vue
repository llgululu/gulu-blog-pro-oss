<script setup lang="ts">
import { computed } from 'vue'
import { useThemeStore } from '@/stores/theme'

const theme = useThemeStore()

const label = computed(() =>
  theme.theme === 'light' ? '亮色' : theme.theme === 'dark' ? '暗色' : '跟随系统',
)
</script>

<template>
  <button
    class="w-9 h-9 rounded-full btn-ghost flex items-center justify-center transition hover:glow-ring"
    :title="`主题：${label}（点击切换）`"
    :aria-label="`主题：${label}`"
    @click="theme.toggleTheme()"
  >
    <!-- sun -->
    <svg
      v-if="theme.theme === 'light'"
      width="18" height="18" viewBox="0 0 24 24" fill="none"
      stroke="currentColor" stroke-width="2" stroke-linecap="round"
      style="color: var(--accent)"
    >
      <circle cx="12" cy="12" r="4" />
      <path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" />
    </svg>
    <!-- moon -->
    <svg
      v-else-if="theme.theme === 'dark'"
      width="18" height="18" viewBox="0 0 24 24" fill="none"
      stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"
      style="color: var(--accent)"
    >
      <path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z" />
    </svg>
    <!-- system -->
    <svg
      v-else
      width="18" height="18" viewBox="0 0 24 24" fill="none"
      stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"
      style="color: var(--accent)"
    >
      <rect x="3" y="4" width="18" height="12" rx="2" />
      <path d="M8 20h8M12 16v4" />
    </svg>
  </button>
</template>
