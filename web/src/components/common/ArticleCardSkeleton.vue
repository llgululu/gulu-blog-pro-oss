<script setup lang="ts">
import Skeleton from './Skeleton.vue'

withDefaults(defineProps<{ layout?: 'grid' | 'list' }>(), { layout: 'grid' })
</script>

<template>
  <div class="card p-0 overflow-hidden" :class="layout === 'list' ? 'sm:flex sm:items-stretch' : ''">
    <div
      class="relative shrink-0 overflow-hidden aspect-video"
      :class="layout === 'list' ? 'sm:aspect-auto sm:w-64 sm:min-h-40 sm:self-stretch' : ''"
    >
      <Skeleton class="absolute inset-0" height="100%" radius="0" />
    </div>
    <div class="p-5 flex flex-col gap-3 flex-1 min-w-0">
      <Skeleton width="40%" height="12px" />
      <Skeleton width="90%" height="20px" />
      <Skeleton width="100%" height="14px" />
      <Skeleton width="70%" height="14px" />
      <div class="flex gap-2 mt-2">
        <Skeleton width="48px" height="20px" radius="9999px" />
        <Skeleton width="48px" height="20px" radius="9999px" />
      </div>
    </div>
  </div>
</template>
