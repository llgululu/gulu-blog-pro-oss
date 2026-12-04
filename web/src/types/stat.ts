export interface TrendPoint {
  date: string
  pv: number
  uv: number
}

export interface TrendSummary {
  total_pv: number
  total_uv: number
  avg_pv: number
  avg_uv: number
}

export interface TrendData {
  summary: TrendSummary
  trend: TrendPoint[]
}

export interface HotArticle {
  article_id: string
  title: string
  views: number
}

export interface RecentVisit {
  article_id: string
  title: string
  visited_at: string
}

export interface SourceItem {
  source: string
  count: number
  percentage: number
}
