import { defineStore } from 'pinia'
import { getHotArticles, getSource, getTrend } from '@/api/stat'
import type {
  HotArticle,
  SourceItem,
  TrendData,
  TrendPoint,
  TrendSummary,
} from '@/types/stat'

export const useStatStore = defineStore('stat', {
  state: () => ({
    trend: [] as TrendPoint[],
    summary: null as TrendSummary | null,
    hotArticles: [] as HotArticle[],
    sourceData: [] as SourceItem[],
    loading: false,
  }),

  getters: {
    dailyPV: (state) => state.trend.map((t) => ({ date: t.date, value: t.pv })),
    dailyUV: (state) => state.trend.map((t) => ({ date: t.date, value: t.uv })),
  },

  actions: {
    async fetchTrend(days = 7) {
      const data: TrendData = await getTrend(days)
      this.trend = data.trend
      this.summary = data.summary
    },

    async fetchHotArticles(days = 7, limit = 10) {
      this.hotArticles = await getHotArticles(days, limit)
    },

    async fetchSource(days = 7) {
      this.sourceData = await getSource(days)
    },

    async fetchAll(days = 7) {
      this.loading = true
      try {
        await Promise.all([
          this.fetchTrend(days),
          this.fetchHotArticles(days),
          this.fetchSource(days),
        ])
      } finally {
        this.loading = false
      }
    },
  },
})
