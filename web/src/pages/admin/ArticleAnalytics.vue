<script setup lang="ts">
import AppIcon from '@/components/common/AppIcon.vue'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { EChartsType } from 'echarts'
import { getArticleSummary } from '@/api/stat'
import type { ArticleSummary, NameCount } from '@/api/stat'
import { chartTheme, echarts } from '@/utils/echarts'
import { useTitle } from '@/composables/useTitle'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

const { setTitle } = useTitle()

const loading = ref(true)
const data = ref<ArticleSummary>({
  article_count: 0,
  total_words: 0,
  category_count: 0,
  tag_count: 0,
  categories: [],
  tags: [],
  top_articles: [],
  monthly: [],
})

const tagLimit = ref(5)
const limitOptions = [5, 10, 20]

const visibleTags = computed(() => data.value.tags.slice(0, tagLimit.value))

// ---- pie chart (category distribution) ----
const pieEl = ref<HTMLDivElement | null>(null)
let pieChart: EChartsType | null = null

function palette(t: ReturnType<typeof chartTheme>): string[] {
  return [t.accent, t.accent2, '#fbbf24', '#f87171', '#7dd3fc', '#a78bfa', '#fb923c', '#4ade80']
}

function buildPie() {
  if (!pieChart) return
  const t = chartTheme()
  const cats = data.value.categories
  pieChart.setOption({
    color: palette(t),
    tooltip: {
      trigger: 'item',
      backgroundColor: t.surface,
      borderColor: t.border,
      textStyle: { color: t.text },
      formatter: '{b}: {c} ({d}%)',
    },
    legend: {
      orient: 'horizontal',
      bottom: 0,
      left: 'center',
      textStyle: { color: t.muted },
      icon: 'roundRect',
      itemWidth: 12,
      itemHeight: 8,
    },
    series: [
      {
        name: '分类分布',
        type: 'pie',
        radius: ['42%', '62%'],
        center: ['50%', '42%'],
        avoidLabelOverlap: true,
        itemStyle: { borderColor: t.surface, borderWidth: 2, borderRadius: 6 },
        label: { show: false },
        emphasis: {
          label: { show: true, fontSize: 16, fontWeight: 'bold', color: t.text },
        },
        data: cats.map((c: NameCount) => ({ name: c.name, value: c.count })),
      },
    ],
  })
}

// ---- bar chart (tag distribution) ----
const barEl = ref<HTMLDivElement | null>(null)
let barChart: EChartsType | null = null

function buildBar() {
  if (!barChart) return
  const t = chartTheme()
  const tags = visibleTags.value
  barChart.setOption({
    color: [t.accent],
    tooltip: {
      trigger: 'axis',
      backgroundColor: t.surface,
      borderColor: t.border,
      textStyle: { color: t.text },
      axisPointer: { type: 'shadow' },
    },
    grid: { left: 60, right: 20, top: 10, bottom: 30 },
    xAxis: {
      type: 'category',
      data: tags.map((tg: NameCount) => tg.name),
      axisLabel: { color: t.muted, fontSize: 11 },
      axisLine: { lineStyle: { color: t.border } },
      axisTick: { show: false },
    },
    yAxis: {
      type: 'value',
      minInterval: 1,
      axisLabel: { color: t.muted },
      splitLine: { lineStyle: { color: t.border } },
    },
    series: [
      {
        name: '文章数',
        type: 'bar',
        barWidth: '50%',
        itemStyle: { borderRadius: [4, 4, 0, 0] },
        data: tags.map((tg: NameCount) => tg.count),
      },
    ],
  })
}

// ---- bar chart (monthly publishing) ----
const monthlyEl = ref<HTMLDivElement | null>(null)
let monthlyChart: EChartsType | null = null

function buildMonthly() {
  if (!monthlyChart) return
  const t = chartTheme()
  const months = data.value.monthly
  monthlyChart.setOption({
    color: [t.accent2],
    tooltip: {
      trigger: 'axis',
      backgroundColor: t.surface,
      borderColor: t.border,
      textStyle: { color: t.text },
      axisPointer: { type: 'shadow' },
    },
    grid: { left: 36, right: 16, top: 10, bottom: 30 },
    xAxis: {
      type: 'category',
      data: months.map((m) => m.month.slice(2)), // "26-01"
      axisLabel: { color: t.muted, fontSize: 11 },
      axisLine: { lineStyle: { color: t.border } },
      axisTick: { show: false },
    },
    yAxis: {
      type: 'value',
      minInterval: 1,
      axisLabel: { color: t.muted },
      splitLine: { lineStyle: { color: t.border } },
    },
    series: [
      {
        name: '发文数',
        type: 'bar',
        barWidth: '55%',
        itemStyle: { borderRadius: [4, 4, 0, 0] },
        data: months.map((m) => m.count),
      },
    ],
  })
}

let monthlyObserver: ResizeObserver | null = null

function handleResize() {
  pieChart?.resize()
  barChart?.resize()
  monthlyChart?.resize()
}

watch(visibleTags, () => {
  nextTick(buildBar)
})

async function load() {
  loading.value = true
  try {
    data.value = await getArticleSummary()
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  setTitle('文章分析')
  await load()
  // init charts after data loaded & DOM rendered
  await nextTick()
  if (pieEl.value) {
    pieChart = echarts.init(pieEl.value)
    buildPie()
  }
  if (barEl.value) {
    barChart = echarts.init(barEl.value)
    buildBar()
  }
  if (monthlyEl.value) {
    monthlyChart = echarts.init(monthlyEl.value)
    buildMonthly()
    // 左侧互动榜行数变化带动卡片高度变化时，图表跟随重绘
    monthlyObserver = new ResizeObserver(() => monthlyChart?.resize())
    monthlyObserver.observe(monthlyEl.value)
  }
  window.addEventListener('resize', handleResize)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', handleResize)
  pieChart?.dispose()
  barChart?.dispose()
  monthlyChart?.dispose()
  monthlyObserver?.disconnect()
})
</script>

<template>
  <div class="flex flex-col gap-6">
    <LoadingSpinner v-if="loading" />

    <template v-else>
      <!-- summary cards -->
      <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <div class="card p-5">
          <div class="text-xs mb-1" style="color: var(--text-secondary)">文章数</div>
          <div class="text-2xl font-bold font-mono" style="color: var(--text-primary)">
            {{ data.article_count.toLocaleString() }}
          </div>
        </div>
        <div class="card p-5">
          <div class="text-xs mb-1" style="color: var(--text-secondary)">总字数</div>
          <div class="text-2xl font-bold font-mono" style="color: var(--text-primary)">
            {{ data.total_words.toLocaleString() }}
          </div>
        </div>
        <div class="card p-5">
          <div class="text-xs mb-1" style="color: var(--text-secondary)">分类数</div>
          <div class="text-2xl font-bold font-mono" style="color: var(--text-primary)">
            {{ data.category_count }}
          </div>
        </div>
        <div class="card p-5">
          <div class="text-xs mb-1" style="color: var(--text-secondary)">标签数</div>
          <div class="text-2xl font-bold font-mono" style="color: var(--text-primary)">
            {{ data.tag_count }}
          </div>
        </div>
      </div>

      <!-- 分布图表：饼图（窄）与柱状图（宽）左右并排 -->
      <div v-if="data.categories.length || data.tags.length" class="grid grid-cols-1 xl:grid-cols-[minmax(0,2fr)_minmax(0,3fr)] gap-6 items-stretch">
        <div v-if="data.categories.length" class="card p-5">
          <div class="kicker mb-4">分类分布</div>
          <div ref="pieEl" class="w-full h-72" />
        </div>

        <div v-if="data.tags.length" class="card p-5">
          <div class="flex items-center justify-between mb-4">
            <div class="kicker">标签文章数 TOP</div>
            <select
              v-model.number="tagLimit"
              class="text-xs px-2 py-1 rounded border"
              style="background: var(--bg-secondary); color: var(--text-primary); border-color: var(--border)"
            >
              <option v-for="n in limitOptions" :key="n" :value="n">近{{ n }}条</option>
            </select>
          </div>
          <div ref="barEl" class="w-full h-72" />
        </div>
      </div>

      <!-- 互动榜 + 创作节奏 -->
      <div v-if="data.top_articles.length || data.monthly.length" class="grid grid-cols-1 xl:grid-cols-2 gap-6 items-stretch">
        <div v-if="data.top_articles.length" class="card p-5">
          <div class="kicker mb-4">互动榜 · 按点赞</div>
          <div class="flex flex-col gap-2">
            <div
              v-for="(a, i) in data.top_articles"
              :key="a.id"
              class="flex items-center gap-3 px-3 py-2 rounded-lg"
              style="background: var(--bg-tertiary)"
            >
              <span
                class="font-display text-base w-6 text-center shrink-0"
                :style="{ color: i < 3 ? 'var(--accent)' : 'var(--text-secondary)' }"
              >{{ i + 1 }}</span>
              <span class="text-sm flex-1 min-w-0 truncate" style="color: var(--text-primary)" :title="a.title">{{ a.title }}</span>
              <span class="meta-mono text-xs shrink-0 inline-flex items-center gap-1" style="color: var(--text-secondary)" title="阅读"><AppIcon name="eye" :size="14" /><span class="sr-only">阅读：</span>{{ a.views }}</span>
              <span class="meta-mono text-xs shrink-0 inline-flex items-center gap-1" style="color: var(--accent)" title="点赞"><AppIcon name="heart" :size="14" /><span class="sr-only">点赞：</span>{{ a.likes }}</span>
              <span class="meta-mono text-xs shrink-0 inline-flex items-center gap-1" style="color: var(--text-secondary)" title="评论"><AppIcon name="message" :size="14" /><span class="sr-only">评论：</span>{{ a.comments }}</span>
            </div>
          </div>
        </div>

        <div v-if="data.monthly.length" class="card p-5 flex flex-col">
          <div class="kicker mb-4 shrink-0">创作节奏 · 近 12 个月发文数</div>
          <div ref="monthlyEl" class="w-full flex-1 min-h-[220px]" />
        </div>
      </div>

      <p
        v-if="!data.categories.length && !data.tags.length"
        class="meta-mono py-10 text-center"
      >
        暂无文章数据
      </p>
    </template>
  </div>
</template>
