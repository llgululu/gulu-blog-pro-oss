<script setup lang="ts">
import AppIcon from '@/components/common/AppIcon.vue'
import { useLightbox } from '@/composables/useLightbox'

const { state, close } = useLightbox()
</script>

<template>
  <Teleport to="body">
    <Transition name="fade">
      <div
        v-if="state.open"
        class="fixed inset-0 z-[110] flex items-center justify-center p-6 cursor-zoom-out"
        style="background: rgba(0, 0, 0, 0.85); backdrop-filter: blur(6px)"
        @click="close"
      >
        <img
          :src="state.src"
          :alt="state.alt"
          class="max-w-full max-h-full rounded-lg shadow-2xl select-none"
          style="box-shadow: 0 24px 80px rgba(0, 0, 0, 0.6)"
        />
        <button
          type="button"
          @click.stop="close"
          class="absolute top-5 right-5 w-10 h-10 rounded-full glass flex items-center justify-center text-lg"
          style="color: var(--text-primary)"
          aria-label="关闭"
        >
          <AppIcon name="close" />
        </button>
      </div>
    </Transition>
  </Teleport>
</template>
