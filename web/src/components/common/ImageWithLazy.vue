<script setup lang="ts">
import { ref } from 'vue'
import { vLazyImg } from '@/directives/vLazyImg'
import { useLightbox } from '@/composables/useLightbox'

const props = withDefaults(
  defineProps<{
    src: string
    alt?: string
    ratio?: string // e.g. "16/9"
    rounded?: boolean
    zoomable?: boolean
  }>(),
  { alt: '', ratio: '16/9', rounded: true, zoomable: false },
)

const failed = ref(false)
const { open } = useLightbox()

function onClick() {
  if (props.zoomable && !failed.value) open(props.src, props.alt)
}
</script>

<template>
  <div
    class="relative overflow-hidden bg-[var(--bg-tertiary)]"
    :class="rounded ? 'rounded-md' : ''"
    :style="{ aspectRatio: ratio }"
  >
    <img
      v-if="!failed"
      v-lazy-img="src"
      :alt="alt"
      class="w-full h-full object-cover transition-transform duration-500"
      :class="zoomable ? 'cursor-zoom-in hover:scale-105' : ''"
      @error="failed = true"
      @click="onClick"
    />
    <div
      v-else
      class="w-full h-full flex items-center justify-center text-sm"
      style="color: var(--text-secondary)"
    >
      <span class="meta-mono">image unavailable</span>
    </div>
  </div>
</template>
