<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { EChartsType } from 'echarts'
import { chartTheme, echarts } from '@/utils/echarts'
import type { TrendPoint } from '@/types/stat'

const props = defineProps<{ data: TrendPoint[] }>()

const el = ref<HTMLDivElement | null>(null)
let chart: EChartsType | null = null

function build() {
  if (!chart) return
  const t = chartTheme()
  chart.setOption({
    grid: { top: 30, right: 20, bottom: 30, left: 45 },
    tooltip: {
      trigger: 'axis',
      backgroundColor: t.surface,
      borderColor: t.border,
      textStyle: { color: t.text },
    },
    legend: {
      data: ['PV', 'UV'],
      top: 0,
      textStyle: { color: t.muted },
      icon: 'roundRect',
    },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: props.data.map((d) => d.date.slice(5)),
      axisLine: { lineStyle: { color: t.border } },
      axisLabel: { color: t.muted, fontSize: 11 },
    },
    yAxis: {
      type: 'value',
      splitLine: { lineStyle: { color: t.border } },
      axisLabel: { color: t.muted, fontSize: 11 },
    },
    series: [
      {
        name: 'PV',
        type: 'line',
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        data: props.data.map((d) => d.pv),
        itemStyle: { color: t.accent },
        lineStyle: { width: 2.5, color: t.accent },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: t.accent + '55' },
            { offset: 1, color: t.accent + '00' },
          ]),
        },
      },
      {
        name: 'UV',
        type: 'line',
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        data: props.data.map((d) => d.uv),
        itemStyle: { color: t.accent2 },
        lineStyle: { width: 2.5, color: t.accent2 },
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
  window.addEventListener('resize', resize)
})
watch(() => props.data, build, { deep: true })
onBeforeUnmount(() => {
  window.removeEventListener('resize', resize)
  chart?.dispose()
})
</script>

<template>
  <div ref="el" class="w-full h-72" />
</template>
