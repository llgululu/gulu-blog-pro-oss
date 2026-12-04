import type { PaginatedData } from './api'

export type ColumnKind = 'tutorial' | 'collection'
export type ColumnStatus = 'draft' | 'published'
export type ColumnProgress = 'ongoing' | 'completed'
export interface ColumnPublic {
  id: string; name: string; slug: string; cover: string; summary: string; description: string; description_format?: 'text' | 'markdown'
  kind: ColumnKind; progress: ColumnProgress; is_top: boolean; sort_order: number; article_count: number
  created_at: string; updated_at: string
}
export interface ColumnAdmin extends ColumnPublic { status: ColumnStatus; revision: number; total_article_count: number }
export interface ColumnArticleEntry {
  id: string; title: string; slug: string; cover: string; is_encrypted: boolean; position: number
  status?: string; hidden?: boolean; missing?: boolean
}
export type ColumnDirectory = PaginatedData<ColumnArticleEntry>
export interface ColumnAdminDirectory extends ColumnDirectory { article_ids: string[]; revision: number }
export interface ColumnNavigation {
  column: ColumnPublic; position: number; total: number; directory_page: number
  prev_article: ColumnArticleEntry | null; next_article: ColumnArticleEntry | null
}
export interface ColumnQuery { page?: number; page_size?: number; keyword?: string; kind?: ColumnKind | ''; status?: ColumnStatus | '' }
export interface ColumnInput { name: string; slug?: string; cover: string; summary: string; description: string; description_format?: 'text' | 'markdown'; kind: ColumnKind; status: ColumnStatus; progress: ColumnProgress; is_top: boolean; sort_order: number }

export interface ColumnCreateInput extends ColumnInput { article_ids?: string[] }
export type ColumnUpdateInput = Partial<Omit<ColumnInput, 'slug'>> & { move_to_top?: boolean } & (
  | { article_ids: string[]; revision: number }
  | { article_ids?: never; revision?: never }
)
