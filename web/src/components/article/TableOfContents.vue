<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { TocHeading } from '@/utils/markdown'

const props = defineProps<{ headings: TocHeading[] }>()

const activeId = ref('')
let observer: IntersectionObserver | null = null

function setup() {
  observer?.disconnect()
  if (!props.headings.length) return
  observer = new IntersectionObserver(
    (entries) => {
      for (const e of entries) {
        if (e.isIntersecting) activeId.value = e.target.id
      }
    },
    { rootMargin: '-80px 0px -70% 0px', threshold: 0 },
  )
  props.headings.forEach((h) => {
    const el = document.getElementById(h.id)
    if (el) observer?.observe(el)
  })
}

function jump(id: string) {
  const el = document.getElementById(id)
  if (el) {
    window.scrollTo({ top: el.getBoundingClientRect().top + window.scrollY - 80, behavior: 'smooth' })
  }
}

watch(() => props.headings, () => setTimeout(setup, 50), { deep: true })
onMounted(() => setTimeout(setup, 50))
onBeforeUnmount(() => observer?.disconnect())
</script>

<template>
  <nav v-if="headings.length" class="blog-toc toc text-sm" aria-label="文章目录">
    <div class="kicker mb-3">文章目录</div>
    <ul class="flex flex-col gap-1 border-l" style="border-color: var(--border)">
      <li v-for="h in headings" :key="h.id" :style="{ paddingLeft: (h.level - 1) * 12 + 'px' }">
        <button
          class="block w-full text-left py-1 pl-3 -ml-px border-l-2 transition-colors whitespace-normal break-words"
          :style="{
            borderColor: activeId === h.id ? 'var(--accent)' : 'transparent',
            color: activeId === h.id ? 'var(--accent)' : 'var(--text-secondary)',
          }"
          @click="jump(h.id)"
        >
          {{ h.text }}
        </button>
      </li>
    </ul>
  </nav>
</template>
