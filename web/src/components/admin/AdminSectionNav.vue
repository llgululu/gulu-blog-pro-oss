<script setup lang="ts">
defineProps<{ label: string; disabled?: boolean; items: { id: string; label: string }[] }>()
</script>

<template>
  <nav :aria-label="label" class="flex flex-wrap gap-1">
    <a v-for="item in items" :key="item.id" :href="disabled ? undefined : `#${item.id}`" :aria-disabled="disabled || undefined" :class="{ 'opacity-50 pointer-events-none': disabled }" class="btn btn-ghost text-xs px-2 py-1.5">{{ item.label }}</a>
  </nav>
</template>
