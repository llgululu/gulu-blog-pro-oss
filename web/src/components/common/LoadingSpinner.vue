<script setup lang="ts">
withDefaults(defineProps<{ size?: number; label?: string }>(), { size: 28 })
</script>

<template>
  <div class="flex flex-col items-center justify-center gap-3 py-8">
    <span
      class="inline-block rounded-full animate-spin-slow"
      :style="{
        width: size + 'px',
        height: size + 'px',
        border: '2px solid var(--border)',
        borderTopColor: 'var(--accent)',
      }"
    />
    <span v-if="label" class="meta-mono">{{ label }}</span>
  </div>
</template>
