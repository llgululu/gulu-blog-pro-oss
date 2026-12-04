<script setup lang="ts">
import AppIcon from '@/components/common/AppIcon.vue'
import type { AppIconName } from '@/utils/icons'

withDefaults(defineProps<{ title?: string; description?: string; icon?: AppIconName }>(), {
  title: '空空如也',
  description: '',
  icon: 'inbox',
})
</script>

<template>
  <div class="flex flex-col items-center justify-center text-center py-16 px-6">
    <div
      class="font-display text-4xl mb-4 opacity-40 select-none"
      style="color: var(--accent)"
    >
      <AppIcon :name="icon" :size="40" />
    </div>
    <h3 class="font-display text-xl mb-1" style="color: var(--text-primary)">{{ title }}</h3>
    <p v-if="description" class="text-sm" style="color: var(--text-secondary)">
      {{ description }}
    </p>
    <slot />
  </div>
</template>
