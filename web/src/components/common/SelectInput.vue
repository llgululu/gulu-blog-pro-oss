<script setup lang="ts" generic="T extends string | number">
withDefaults(defineProps<{ density?: 'default' | 'compact' }>(), { density: 'default' })
const model = defineModel<T>({ required: true })
</script>

<template>
  <select v-model="model" class="input" :class="{ 'input--compact': density === 'compact' }"><slot /></select>
</template>
