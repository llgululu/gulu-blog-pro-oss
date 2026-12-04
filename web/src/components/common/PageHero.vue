<script setup lang="ts">
// 内容页通用头图横幅：极光辉光 + 大标题（粒子由前台布局的全局背景提供）。
defineProps<{ kicker: string; title: string }>()
</script>

<template>
  <header class="relative overflow-hidden border-b" style="border-color: var(--border)">
    <div class="relative max-w-6xl mx-auto px-4 sm:px-6 py-10 sm:py-14">
      <span class="kicker mb-3">{{ kicker }}</span>
      <h1 class="font-display text-3xl sm:text-4xl mt-3">{{ title }}</h1>
      <slot />
    </div>
  </header>
</template>
