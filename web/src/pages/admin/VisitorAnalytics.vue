<script setup lang="ts">
import FieldHelp from '@/components/common/FieldHelp.vue'
import { onMounted, ref, watch } from 'vue'
import {
  getHotArticles,
  getLatestVisit,
  getRecentVisits,
  getStatSummary,
  getVisitorProfile,
} from '@/api/stat'
import type { LatestVisit, StatSummary, VisitorProfile } from '@/api/stat'
import { getAdminSiteConfig } from '@/api/site-config'
import { useTitle } from '@/composables/useTitle'
import { compactNumber, timeAgo } from '@/utils/format'
import type { HotArticle, RecentVisit } from '@/types/stat'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

const { setTitle } = useTitle()

const hours = ref(1)
const recentVisits = ref<RecentVisit[]>([])
const hotArticles = ref<HotArticle[]>([])
const latestVisit = ref<LatestVisit | null>(null)
const summary = ref<StatSummary>({
  total_pv: 0,
  total_uv: 0,
  max_article_pv: 0,
  max_article_uv: 0,
})
const loadingLeft = ref(true)
const loadingRight = ref(true)

const baiduEnabled = ref(false)

const profile = ref<VisitorProfile | null>(null)

async function loadProfile() {
  try {
    profile.value = await getVisitorProfile(30)
  } catch {
    profile.value = null
  }
}

function profilePercent(count: number, total = profile.value?.total || 0): number {
  return total > 0 ? Math.max(0, Math.min(100, Math.round((count / total) * 100))) : 0
}

function parseBool(v: unknown): boolean {
  return v === 'true' || v === true
}

async function loadAnalyticsConfig() {
  try {
    const c = await getAdminSiteConfig() as unknown as Record<string, unknown>
    baiduEnabled.value = parseBool(c.baidu_tongji_enabled) && !!c.baidu_tongji_token
  } catch {
    baiduEnabled.value = false
  }
}

const recentLimit = ref(5)
const hotLimit = ref(5)
const limitOptions = [5, 10, 20]

const timeRanges = [
  { value: 1, label: '1h' },
  { value: 3, label: '3h' },
  { value: 6, label: '6h' },
  { value: 12, label: '12h' },
  { value: 24, label: '24h' },
]

async function loadRecent() {
  loadingLeft.value = true
  try {
    recentVisits.value = await getRecentVisits(hours.value, recentLimit.value)
  } finally {
    loadingLeft.value = false
  }
}

async function loadHot() {
  loadingRight.value = true
  try {
    hotArticles.value = await getHotArticles(9999, hotLimit.value)
  } finally {
    loadingRight.value = false
  }
}

async function loadLatest() {
  latestVisit.value = await getLatestVisit()
}

async function loadSummary() {
  summary.value = await getStatSummary()
}

function setHours(h: number) {
  hours.value = h
  loadRecent()
}

watch(recentLimit, () => loadRecent())
watch(hotLimit, () => loadHot())

/** Strip /api prefix to show a friendly route path. */
function friendlyPath(url: string) {
  return url.replace(/^\/api/, '') || '/'
}

onMounted(() => {
  setTitle('访客统计')
  loadRecent()
  loadHot()
  loadLatest()
  loadSummary()
  loadAnalyticsConfig()
  loadProfile()
})
</script>

<template>
  <div class="flex flex-col gap-6">
    <!-- analytics provider config -->
    <div class="card p-5">
      <div class="kicker mb-4">统计服务商配置</div>
      <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <!-- 百度统计 -->
        <div class="flex items-center gap-3 p-3 rounded-lg" style="background: var(--bg-secondary)">
          <span class="w-2 h-2 rounded-full shrink-0" :style="{ background: baiduEnabled ? '#22c55e' : '#ef4444' }"></span>
          <div class="min-w-0">
            <div class="flex items-center gap-1"><span class="text-sm font-medium" style="color: var(--text-primary)">百度统计</span><FieldHelp label="百度统计" text="接入百度统计抓取访客与访问量数据，可在站点设置中配置。" /></div>
            <div class="text-xs" :style="{ color: baiduEnabled ? '#22c55e' : 'var(--text-secondary)' }">{{ baiduEnabled ? '已开启' : '未配置' }}</div>
          </div>
        </div>

        <!-- 最近访问时间 -->
        <div class="flex items-center gap-3 p-3 rounded-lg" style="background: var(--bg-secondary)">
          <span class="w-2 h-2 rounded-full shrink-0" style="background: var(--accent)"></span>
          <div class="min-w-0">
            <div class="text-sm font-medium" style="color: var(--text-primary)">最近访问</div>
            <div class="text-xs" :style="{ color: latestVisit ? 'var(--accent)' : 'var(--text-secondary)' }">
              {{ latestVisit ? timeAgo(latestVisit.visited_at) : '暂无' }}
            </div>
          </div>
        </div>

        <!-- 最近访问路径 -->
        <div class="flex items-center gap-3 p-3 rounded-lg" style="background: var(--bg-secondary)">
          <span class="w-2 h-2 rounded-full shrink-0" style="background: var(--text-secondary)"></span>
          <div class="min-w-0">
            <div class="text-sm font-medium" style="color: var(--text-primary)">最近访问路径</div>
            <div class="text-xs font-mono truncate" style="color: var(--text-secondary)">
              {{ latestVisit ? friendlyPath(latestVisit.url) : '暂无' }}
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- visitor profile -->
    <div v-if="profile && profile.total > 0" class="card p-5">
      <div class="kicker mb-5">访客画像 · 近 {{ profile.days }} 天（{{ compactNumber(profile.total) }} 次浏览）</div>
      <div class="grid sm:grid-cols-2 xl:grid-cols-4 gap-6">
        <div v-if="profile.visitors.new + profile.visitors.returning > 0">
          <div class="profile-label mb-3">新老访客</div>
          <div class="flex flex-col gap-2.5">
            <div v-for="item in [{ name: '新访客', count: profile.visitors.new }, { name: '回访客', count: profile.visitors.returning }]" :key="item.name" class="flex items-center gap-2">
              <span class="text-xs w-14 shrink-0" style="color: var(--text-secondary)">{{ item.name }}</span>
              <div class="profile-track" role="progressbar" :aria-label="`${item.name}占比`" :aria-valuenow="profilePercent(item.count, profile.visitors.new + profile.visitors.returning)" aria-valuemin="0" aria-valuemax="100" :aria-valuetext="`${item.count} 人，占比 ${profilePercent(item.count, profile.visitors.new + profile.visitors.returning)}%`">
                <span class="profile-fill" :style="{ width: profilePercent(item.count, profile.visitors.new + profile.visitors.returning) + '%' }" />
              </div>
              <span class="meta-mono text-xs text-right shrink-0 whitespace-nowrap" style="color: var(--text-secondary)">{{ item.count }} · {{ profilePercent(item.count, profile.visitors.new + profile.visitors.returning) }}%</span>
            </div>
          </div>
        </div>
        <div v-for="group in ([
          { label: '设备分布', items: profile.devices },
          { label: '浏览器', items: profile.browsers },
          { label: '操作系统', items: profile.oses },
        ] as const)" :key="group.label">
          <div class="profile-label mb-3">{{ group.label }}</div>
          <div class="flex flex-col gap-2.5">
            <div v-for="item in group.items" :key="item.name" class="flex items-center gap-2">
              <span class="text-xs w-14 shrink-0 truncate" :title="item.name" style="color: var(--text-secondary)">{{ item.name }}</span>
              <div class="profile-track">
                <span class="profile-fill" :style="{ width: profilePercent(item.count) + '%' }" />
              </div>
              <span class="meta-mono text-xs w-9 text-right shrink-0" style="color: var(--text-secondary)">{{ profilePercent(item.count) }}%</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- core data cards -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="card p-5">
        <div class="text-xs mb-1" style="color: var(--text-secondary)">总访客数</div>
        <div class="text-2xl font-bold font-mono" style="color: var(--text-primary)">
          {{ compactNumber(summary.total_uv) }}
        </div>
      </div>
      <div class="card p-5">
        <div class="text-xs mb-1" style="color: var(--text-secondary)">总访问数</div>
        <div class="text-2xl font-bold font-mono" style="color: var(--text-primary)">
          {{ compactNumber(summary.total_pv) }}
        </div>
      </div>
      <div class="card p-5">
        <div class="text-xs mb-1" style="color: var(--text-secondary)">单篇最高访客数</div>
        <div class="text-2xl font-bold font-mono" style="color: var(--text-primary)">
          {{ compactNumber(summary.max_article_uv) }}
        </div>
      </div>
      <div class="card p-5">
        <div class="text-xs mb-1" style="color: var(--text-secondary)">单篇最高访问量</div>
        <div class="text-2xl font-bold font-mono" style="color: var(--text-primary)">
          {{ compactNumber(summary.max_article_pv) }}
        </div>
      </div>
    </div>

    <!-- time range selector -->
    <div class="flex items-center gap-2">
      <span class="meta-mono">时间范围</span>
      <button
        v-for="r in timeRanges"
        :key="r.value"
        class="px-3 py-1.5 rounded-md text-sm transition"
        :style="{
          background: hours === r.value ? 'var(--accent)' : 'var(--bg-secondary)',
          color: hours === r.value ? 'var(--on-accent)' : 'var(--text-secondary)',
          border: '1px solid var(--border)',
        }"
        @click="setHours(r.value)"
      >
        {{ r.label }}
      </button>
    </div>

    <!-- two-column layout -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- left: recent visits -->
      <div class="card p-5">
        <div class="flex items-center justify-between mb-4">
          <div class="kicker">最近访问 TOP</div>
          <select
            v-model.number="recentLimit"
            class="text-xs px-2 py-1 rounded border"
            style="background: var(--bg-secondary); color: var(--text-primary); border-color: var(--border)"
          >
            <option v-for="n in limitOptions" :key="n" :value="n">近{{ n }}条</option>
          </select>
        </div>
        <LoadingSpinner v-if="loadingLeft" />
        <template v-else>
          <div
            v-for="(v, i) in recentVisits"
            :key="v.article_id"
            class="flex items-center gap-3 py-3 border-t"
            style="border-color: var(--border)"
          >
            <span
              class="font-mono text-sm w-6 text-center shrink-0"
              :style="{ color: i < 3 ? 'var(--accent)' : 'var(--text-secondary)' }"
            >
              {{ i + 1 }}
            </span>
            <div class="flex-1 min-w-0">
              <div class="line-clamp-1 text-sm" style="color: var(--text-primary)">
                {{ v.title }}
              </div>
              <div class="meta-mono text-xs mt-0.5" style="color: var(--text-secondary)">
                {{ timeAgo(v.visited_at) }}被访问
              </div>
            </div>
          </div>
          <p v-if="!recentVisits.length" class="meta-mono py-10 text-center">暂无访问数据</p>
        </template>
      </div>

      <!-- right: article views TOP -->
      <div class="card p-5">
        <div class="flex items-center justify-between mb-4">
          <div class="kicker">文章访问量 TOP</div>
          <select
            v-model.number="hotLimit"
            class="text-xs px-2 py-1 rounded border"
            style="background: var(--bg-secondary); color: var(--text-primary); border-color: var(--border)"
          >
            <option v-for="n in limitOptions" :key="n" :value="n">近{{ n }}条</option>
          </select>
        </div>
        <LoadingSpinner v-if="loadingRight" />
        <template v-else>
          <div
            v-for="(a, i) in hotArticles"
            :key="a.article_id"
            class="flex items-center gap-3 py-3 border-t"
            style="border-color: var(--border)"
          >
            <span
              class="font-mono text-sm w-6 text-center shrink-0"
              :style="{ color: i < 3 ? 'var(--accent)' : 'var(--text-secondary)' }"
            >
              {{ i + 1 }}
            </span>
            <div class="flex-1 min-w-0">
              <div class="line-clamp-1 text-sm" style="color: var(--text-primary)">
                {{ a.title }}
              </div>
            </div>
            <span class="meta-mono text-sm shrink-0" style="color: var(--text-secondary)">
              {{ compactNumber(a.views) }} 人次
            </span>
          </div>
          <p v-if="!hotArticles.length" class="meta-mono py-10 text-center">暂无数据</p>
        </template>
      </div>
    </div>
  </div>
</template>

<style scoped>
.profile-label {
  font-size: 12px;
  letter-spacing: 0.5px;
  color: var(--text-secondary);
  font-family: var(--font-mono);
}
.profile-track {
  flex: 1;
  height: 6px;
  border-radius: 3px;
  background: var(--bg-tertiary);
  overflow: hidden;
  min-width: 0;
}
.profile-fill {
  display: block;
  height: 100%;
  border-radius: 3px;
  background: linear-gradient(90deg, rgba(var(--accent-rgb), 0.55), var(--accent));
  transition: width 0.6s cubic-bezier(0.22, 1, 0.36, 1);
}
</style>
