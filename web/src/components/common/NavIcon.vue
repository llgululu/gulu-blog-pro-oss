<script setup lang="ts">
import { computed } from 'vue'
import { navIconPath, brandIconPath, isImageIcon } from '@/utils/nav-icons'

// 统一渲染导航菜单图标：内置 key（线条/品牌）/ 图片 URL / 旧数据 SVG path 四种形态。
const props = withDefaults(defineProps<{ icon: string; size?: number }>(), { size: 15 })

const presetPath = computed(() => (props.icon && !isImageIcon(props.icon) ? navIconPath(props.icon) : null))
const brandPath = computed(() => (props.icon && !isImageIcon(props.icon) ? brandIconPath(props.icon) : null))
const asPath = computed(() => {
  if (!props.icon || isImageIcon(props.icon) || presetPath.value || brandPath.value) return false
  // 形似 SVG path 数据（以 M/m 起头的绘制指令）按路径渲染，兼容旧数据
  return /^[Mm]\s|^[Mm][\d.,\s]/.test(props.icon.trim())
})
</script>

<template>
  <img
    v-if="icon && isImageIcon(icon)"
    :src="icon"
    alt=""
    class="nav-icon-img"
    :style="{ width: `${size}px`, height: `${size}px` }"
  />
  <!-- 品牌图标为填充式（fill），与线条图标的 stroke 画法区分 -->
  <svg
    v-else-if="brandPath"
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    fill="currentColor"
    class="nav-icon-svg shrink-0"
    aria-hidden="true"
  >
    <path :d="brandPath" />
  </svg>
  <svg
    v-else-if="presetPath || asPath"
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
    class="nav-icon-svg shrink-0"
    aria-hidden="true"
  >
    <path :d="presetPath ?? icon" />
  </svg>
</template>

<style scoped>
.nav-icon-img { object-fit: contain; flex-shrink: 0; }
.nav-icon-svg { display: inline-block; vertical-align: -2px; }
</style>
