<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import ModalDialog from './ModalDialog.vue'

const props = defineProps<{ src: string | null; title: string }>()
const emit = defineEmits<{ close: [] }>()
const player = ref<HTMLVideoElement | null>(null)
const failed = ref(false)

function releasePlayer() {
  const video = player.value
  if (!video) return
  video.pause()
  video.removeAttribute('src')
  video.load()
}

function close(open: boolean) {
  if (open) return
  releasePlayer()
  emit('close')
}

// Stop before Vue replaces the player, including route changes and source switches.
watch(() => props.src, () => { releasePlayer(); failed.value = false }, { flush: 'sync' })
onBeforeUnmount(releasePlayer)
</script>

<template>
  <ModalDialog :model-value="!!src" :title="title" size="fullscreen" @update:model-value="close">
    <div v-if="src" class="video-preview-content">
      <video ref="player" :key="src" :src="src" :aria-label="title" class="video-preview-player" controls autoplay playsinline preload="metadata" @error="failed = true">
        浏览器无法播放此视频。
      </video>
      <p v-if="failed" role="alert" class="shrink-0 text-sm" style="color: var(--text-secondary)">
        视频无法播放，请检查文件是否可用或浏览器是否支持该格式。
        <a :href="src" target="_blank" rel="noopener noreferrer" class="underline" style="color: var(--accent)">打开原文件</a>
      </p>
    </div>
  </ModalDialog>
</template>

<style scoped>
.video-preview-content { display: flex; flex: 1; flex-direction: column; gap: 1rem; min-width: 0; min-height: 0; }
.video-preview-player { display: block; flex: 1; width: 100%; height: 100%; min-height: 0; object-fit: contain; background: #000; }
</style>
