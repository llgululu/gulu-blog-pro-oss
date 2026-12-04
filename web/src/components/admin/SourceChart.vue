<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { EChartsType } from 'echarts'
import { chartTheme, echarts } from '@/utils/echarts'
import type { SourceItem } from '@/types/stat'

const props = defineProps<{ data: SourceItem[] }>()

const el = ref<HTMLDivElement | null>(null)
let chart: EChartsType | null = null
let resizeObserver: ResizeObserver | null = null

function palette(t: ReturnType<typeof chartTheme>): string[] {
  return [t.accent, t.accent2, '#fbbf24', '#f87171', '#7dd3fc', '#a78bfa']
}

function build() {
  if (!chart) return
  const t = chartTheme()
  chart.setOption({
    color: palette(t),
    tooltip: {
      trigger: 'item',
      backgroundColor: t.surface,
      borderColor: t.border,
      textStyle: { color: t.text },
      formatter: '{b}: {c} ({d}%)',
    },
    legend: {
      orient: 'vertical',
      right: 10,
      top: 'center',
      textStyle: { color: t.muted },
      icon: 'roundRect',
    },
    series: [
      {
        name: '访问来源',
        type: 'pie',
        radius: ['45%', '70%'],
        center: ['38%', '50%'],
        avoidLabelOverlap: true,
        itemStyle: { borderColor: t.surface, borderWidth: 2, borderRadius: 6 },
        label: { show: false },
        emphasis: {
          label: { show: true, fontSize: 16, fontWeight: 'bold', color: t.text },
        },
        data: props.data.map((d) => ({ name: d.source, value: d.count })),
      },
    ],
  })
}

function resize() {
  chart?.resize()
}

onMounted(() => {
  if (!el.value) return
  chart = echarts.init(el.value)
  build()
  resizeObserver = new ResizeObserver(resize)
  resizeObserver.observe(el.value)
})
watch(() => props.data, build, { deep: true })
onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  chart?.dispose()
})
</script>

<template>
  <div ref="el" class="w-full h-72 min-h-72 min-w-0 flex-1" />
</template>
