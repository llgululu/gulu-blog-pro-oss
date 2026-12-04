import { http } from '@/utils/request'
import type {
  HotArticle,
  RecentVisit,
  SourceItem,
  TrendData,
} from '@/types/stat'

// ---- admin ----------------------------------------------------------------
export function getTrend(days = 7) {
  return http.get<TrendData>('/admin/stats/trend', { params: { days } })
}

export function getHotArticles(days = 7, limit = 10) {
  return http
    .get<HotArticle[] | null>('/admin/stats/hot-articles', { params: { days, limit } })
    .then((d) => d ?? [])
}

export function getRecentVisits(hours = 1, limit = 5) {
  return http
    .get<RecentVisit[] | null>('/admin/stats/recent-visits', { params: { hours, limit } })
    .then((d) => d ?? [])
}

export function getSource(days = 7) {
  return http
    .get<SourceItem[] | null>('/admin/stats/source', { params: { days } })
    .then((d) => d ?? [])
}

export interface LatestVisit {
  visited_at: string
  url: string
}

export interface ProfileCount {
  name: string
  count: number
}

export interface VisitorProfile {
  days: number
  total: number
  browsers: ProfileCount[]
  oses: ProfileCount[]
  devices: ProfileCount[]
  visitors: { new: number; returning: number }
}

export function getVisitorProfile(days = 30) {
  return http.get<VisitorProfile>('/admin/stats/visitor-profile', { params: { days } })
}

export function getLatestVisit() {
  return http.get<LatestVisit | null>('/admin/stats/latest-visit')
}

export interface StatSummary {
  total_pv: number
  total_uv: number
  max_article_pv: number
  max_article_uv: number
}

export function getStatSummary() {
  return http.get<StatSummary>('/admin/stats/summary')
}

export interface NameCount {
  name: string
  count: number
}

export interface TopEngagement {
  id: string
  title: string
  views: number
  likes: number
  comments: number
}

export interface MonthlyCount {
  month: string
  count: number
}

export interface ArticleSummary {
  article_count: number
  total_words: number
  category_count: number
  tag_count: number
  categories: NameCount[]
  tags: NameCount[]
  top_articles: TopEngagement[]
  monthly: MonthlyCount[]
}

export function getArticleSummary() {
  return http.get<ArticleSummary>('/admin/stats/article-summary')
}
