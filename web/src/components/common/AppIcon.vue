<script setup lang="ts">
import { ICON_PATHS, type AppIconName } from '@/utils/icons'

withDefaults(defineProps<{ name: AppIconName; size?: number; filled?: boolean }>(), {
  size: 16,
  filled: false,
})
</script>

<template>
  <svg
    class="app-icon"
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    :fill="filled ? 'currentColor' : 'none'"
    stroke="currentColor"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
    focusable="false"
  >
    <path :d="ICON_PATHS[name]" />
  </svg>
</template>
