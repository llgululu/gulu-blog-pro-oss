<script setup lang="ts">
withDefaults(
  defineProps<{ width?: string; height?: string; radius?: string }>(),
  { width: '100%', height: '16px', radius: 'var(--radius-md)' },
)
</script>

<template>
  <span
    class="skeleton block"
    :style="{ width, height, borderRadius: radius }"
  />
</template>
