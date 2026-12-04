<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'

const progress = ref(0)

function onScroll() {
  const h = document.documentElement
  const scrolled = h.scrollTop
  const max = h.scrollHeight - h.clientHeight
  progress.value = max > 0 ? Math.min(100, (scrolled / max) * 100) : 0
}

onMounted(() => {
  window.addEventListener('scroll', onScroll, { passive: true })
  onScroll()
})
onBeforeUnmount(() => window.removeEventListener('scroll', onScroll))
</script>

<template>
  <div class="reading-progress" :style="{ width: progress + '%' }" />
</template>
