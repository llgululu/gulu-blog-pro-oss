<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { prefersReducedMotion } from '@/utils/motion'

// 数字滚动递增展示；系统开启“减少动态效果”时直接显示终值。
const props = withDefaults(defineProps<{ value: number; duration?: number }>(), { duration: 900 })

const display = ref(0)
let raf = 0

function animate() {
  cancelAnimationFrame(raf)
  const target = props.value
  if (prefersReducedMotion() || target <= 0 || props.duration <= 0) {
    display.value = target
    return
  }
  const from = display.value
  const start = performance.now()
  const step = (now: number) => {
    const t = Math.min((now - start) / props.duration, 1)
    const eased = 1 - Math.pow(1 - t, 3) // easeOutCubic
    display.value = Math.round(from + (target - from) * eased)
    if (t < 1) raf = requestAnimationFrame(step)
  }
  raf = requestAnimationFrame(step)
}

onMounted(animate)
watch(() => props.value, animate)
onBeforeUnmount(() => cancelAnimationFrame(raf))
</script>

<template>
  <span>{{ display }}</span>
</template>
