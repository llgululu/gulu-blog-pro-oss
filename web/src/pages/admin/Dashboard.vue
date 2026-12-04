<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { getHotArticles, getSource, getTrend } from '@/api/stat'
import { getAdminArticles } from '@/api/article'
import { getAdminComments } from '@/api/comment'
import { useTitle } from '@/composables/useTitle'
import { compactNumber } from '@/utils/format'
import type { HotArticle, SourceItem, TrendData } from '@/types/stat'
import StatsChart from '@/components/admin/StatsChart.vue'
import SourceChart from '@/components/admin/SourceChart.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

const { setTitle } = useTitle()

const days = ref(7)
const trend = ref<TrendData | null>(null)
const hot = ref<HotArticle[]>([])
const source = ref<SourceItem[]>([])
const articleCount = ref(0)
const commentCount = ref(0)
const loading = ref(true)

const totalPv = computed(() => trend.value?.summary?.total_pv ?? 0)
const totalUv = computed(() => trend.value?.summary?.total_uv ?? 0)

const ranges = [
  { value: 7, label: '7 天' },
  { value: 14, label: '14 天' },
  { value: 30, label: '30 天' },
  { value: 90, label: '90 天' },
]

async function loadRange() {
  loading.value = true
  try {
    const [t, h, s] = await Promise.all([
      getTrend(days.value),
      getHotArticles(days.value, 10),
      getSource(days.value),
    ])
    trend.value = t
    hot.value = h
    source.value = s
  } finally {
    loading.value = false
  }
}

async function loadCounts() {
  try {
    const [a, c] = await Promise.all([
      getAdminArticles({ page: 1, page_size: 1, status: 'all' }),
      getAdminComments({ page: 1, page_size: 1, status: 'all' }),
    ])
    articleCount.value = a.total
    commentCount.value = c.total
  } catch {
    /* non-critical */
  }
}

function setDays(d: number) {
  days.value = d
  loadRange()
}

onMounted(() => {
  setTitle('仪表盘')
  loadCounts()
  loadRange()
})
</script>

<template>
  <div class="flex flex-col gap-6">
    <!-- stat cards -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="card p-5">
        <div class="meta-mono">总浏览 PV</div>
        <div class="font-display text-3xl mt-2 text-grad">{{ compactNumber(totalPv) }}</div>
      </div>
      <div class="card p-5">
        <div class="meta-mono">独立访客 UV</div>
        <div class="font-display text-3xl mt-2 text-grad">{{ compactNumber(totalUv) }}</div>
      </div>
      <div class="card p-5">
        <div class="meta-mono">文章总数</div>
        <div class="font-display text-3xl mt-2">{{ articleCount }}</div>
      </div>
      <div class="card p-5">
        <div class="meta-mono">评论总数</div>
        <div class="font-display text-3xl mt-2">{{ commentCount }}</div>
      </div>
    </div>

    <!-- range selector -->
    <div class="flex items-center gap-2">
      <span class="meta-mono">时间范围</span>
      <button
        v-for="r in ranges"
        :key="r.value"
        class="px-3 py-1.5 rounded-md text-sm transition"
        :style="{
          background: days === r.value ? 'var(--accent)' : 'var(--bg-secondary)',
          color: days === r.value ? 'var(--on-accent)' : 'var(--text-secondary)',
          border: '1px solid var(--border)',
        }"
        @click="setDays(r.value)"
      >
        {{ r.label }}
      </button>
    </div>

    <!-- trend chart -->
    <div class="card p-5">
      <div class="kicker mb-4">PV / UV 趋势</div>
      <LoadingSpinner v-if="loading" />
      <StatsChart v-else-if="trend?.trend?.length" :data="trend.trend" />
      <p v-else class="meta-mono py-10 text-center">暂无访问数据</p>
    </div>

    <div class="grid lg:grid-cols-2 gap-6">
      <!-- hot articles -->
      <div class="card p-5">
        <div class="kicker mb-4">热门文章</div>
        <table class="w-full text-sm">
          <thead>
            <tr class="meta-mono text-left" style="color: var(--text-secondary)">
              <th class="pb-2 font-normal">#</th>
              <th class="pb-2 font-normal">标题</th>
              <th class="pb-2 font-normal text-right">浏览</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(a, i) in hot" :key="a.article_id" class="border-t" style="border-color: var(--border)">
              <td class="py-2.5 font-mono" :style="{ color: i < 3 ? 'var(--accent)' : 'var(--text-secondary)' }">{{ i + 1 }}</td>
              <td class="py-2.5 max-w-[200px]">
                <RouterLink :to="`/article/${a.article_id}`" class="line-clamp-1 hover:text-[var(--accent)] transition" style="color: var(--text-primary)">
                  {{ a.title }}
                </RouterLink>
              </td>
              <td class="py-2.5 text-right font-mono" style="color: var(--text-secondary)">{{ compactNumber(a.views) }}</td>
            </tr>
          </tbody>
        </table>
        <p v-if="!loading && !hot.length" class="meta-mono py-4 text-center">暂无数据</p>
      </div>

      <!-- source pie -->
      <div class="card p-5 flex flex-col min-w-0">
        <div class="kicker mb-4">访问来源</div>
        <LoadingSpinner v-if="loading" />
        <SourceChart v-else-if="source.length" :data="source" />
        <p v-else class="meta-mono py-4 text-center">暂无数据</p>
      </div>
    </div>
  </div>
</template>
