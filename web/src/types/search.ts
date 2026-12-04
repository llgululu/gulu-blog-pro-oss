import type { RouteLocationRaw } from 'vue-router'
import type { ArticleListItem } from './article'
import type { ColumnPublic } from './column'

export type SearchType = 'article' | 'category' | 'tag' | 'column'
export type SearchScope = 'all' | SearchType
export const searchTypes: { type: SearchType; label: string }[] = [
  { type: 'article', label: '文章' },
  { type: 'category', label: '分类' },
  { type: 'tag', label: '标签' },
  { type: 'column', label: '专栏' },
]

export interface SearchItem {
  id: string
  type: SearchType
  title: string
  summary: string
  to: RouteLocationRaw
  articleCount?: number
  article?: ArticleListItem
  column?: ColumnPublic
}
export interface SearchGroup {
  type: SearchType
  label: string
  items: SearchItem[]
  total: number
}
export interface SearchQuery {
  keyword: string
  type?: SearchScope
  page?: number
  pageSize?: number
}

export function parseSearchScope(value: unknown): SearchScope {
  return searchTypes.some(item => item.type === value) ? value as SearchType : 'all'
}
