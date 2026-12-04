<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import type { EChartsType } from 'echarts'
import { chartTheme, echarts } from '@/utils/echarts'
import { getTags } from '@/api/tag'
import { useSeo } from '@/composables/useSeo'
import PageHero from '@/components/common/PageHero.vue'
import type { Tag } from '@/types/tag'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'

const tags = ref<Tag[]>([])
const loading = ref(true)
const el = ref<HTMLDivElement | null>(null)
let chart: EChartsType | null = null
const router = useRouter()

useSeo({ title: '标签', description: '按标签浏览全部文章。' })

function build() {
  if (!chart || !tags.value.length) return
  const t = chartTheme()

  const data = tags.value.map((tag) => ({
    name: tag.name,
    value: tag.article_count,
  }))

  chart.setOption({
    tooltip: {
      show: true,
      backgroundColor: t.surface,
      borderColor: t.border,
      textStyle: { color: t.text },
      formatter: (params: { name: string; value: number }) =>
        `${params.name}：${params.value} 篇`,
    },
    series: [
      {
        type: 'wordCloud',
        shape: 'circle',
        left: 'center',
        top: 'center',
        width: '90%',
        height: '90%',
        sizeRange: [14, 60],
        rotationRange: [-30, 30],
        rotationStep: 15,
        gridSize: 10,
        drawOutOfBound: false,
        layoutAnimation: true,
        textStyle: {
          fontFamily: 'sans-serif',
          fontWeight: 'bold',
          color: () => {
            const palette = [
              t.accent,
              t.accent2,
              t.text,
              t.accent + 'cc',
              t.accent2 + 'cc',
            ]
            return palette[Math.floor(Math.random() * palette.length)]
          },
        },
        emphasis: {
          textStyle: {
            shadowBlur: 10,
            shadowColor: t.accent + '80',
          },
        },
        data,
      },
    ],
  })
}

function resize() {
  chart?.resize()
}

function handleClick(params: { name?: string }) {
  if (!params.name) return
  const tag = tags.value.find((t) => t.name === params.name)
  if (tag) router.push(`/articles?tag=${tag.id}`)
}

onMounted(async () => {
  try {
    tags.value = await getTags()
  } finally {
    loading.value = false
  }
  // v-if was false while loading → el was hidden → wait for DOM
  await nextTick()
  if (el.value) {
    chart = echarts.init(el.value)
    chart.on('click', handleClick)
    build()
    window.addEventListener('resize', resize)
  }
})

// rebuild when theme changes (tags ref is stable, but chartTheme reads CSS vars)
watch(tags, () => {
  if (chart) {
    chart.dispose()
  }
  if (el.value) {
    chart = echarts.init(el.value)
    chart.on('click', handleClick)
    build()
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', resize)
  chart?.dispose()
})
</script>

<template>
  <div>
    <PageHero kicker="Tags" title="标签云" />

    <div class="max-w-5xl mx-auto px-4 sm:px-6 py-10">

    <LoadingSpinner v-if="loading" />
    <EmptyState v-else-if="!tags.length" title="还没有标签" />
    <div v-else ref="el" class="card w-full" style="height: 520px" />
  </div>
  </div>
</template>
