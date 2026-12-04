import { http } from '@/utils/request'
import { trimTextFields } from '@/utils/form-text'
import { emptyPage } from '@/utils/page'
import type { PaginatedData } from '@/types/api'
import type {
  AdminArticleListItem,
  AdminArticleListQuery,
  ArticleDetail,
  ArticleInput,
  ArticleListItem,
  ArticleListQuery,
  ArticleStatusInput,
  LikeResult,
} from '@/types/article'

// ---- public ---------------------------------------------------------------
export function getArticles(params: ArticleListQuery = {}, signal?: AbortSignal) {
  return http
    .get<PaginatedData<ArticleListItem> | null>('/articles', { params: trimTextFields(params, ['keyword']), signal })
    .then((d) => d ?? emptyPage<ArticleListItem>())
}

export function getArticleBySlug(slug: string) {
  return http.get<ArticleDetail>(`/articles/${slug}`)
}

export function likeArticle(slug: string, fingerprint?: string) {
  return http.post<LikeResult>(`/articles/${slug}/like`, { fingerprint })
}

export function verifyArticlePassword(slug: string, password: string) {
  return http.post<ArticleDetail>(`/articles/${slug}/verify`, { password })
}

function normalizeArticleInput<T extends Partial<ArticleInput>>(data: T): T {
  const normalized = trimTextFields(data, ['title', 'slug', 'summary', 'cover'])
  if (normalized.tags) normalized.tags = normalized.tags.map(tag => tag.trim())
  return normalized
}

// ---- admin ----------------------------------------------------------------
export function getAdminArticles(params: AdminArticleListQuery = {}) {
  return http
    .get<PaginatedData<AdminArticleListItem> | null>('/admin/articles', { params: trimTextFields(params, ['keyword']) })
    .then((d) => d ?? emptyPage<AdminArticleListItem>())
}

export function getAdminArticle(id: string) {
  return http.get<ArticleDetail & { status: string }>(`/admin/articles/${id}`)
}

export function createArticle(data: ArticleInput) {
  return http.post<{ id: string; slug: string }>('/admin/articles', normalizeArticleInput(data))
}

export function updateArticle(id: string, data: Partial<ArticleInput>) {
  return http.put<null>(`/admin/articles/${id}`, normalizeArticleInput(data))
}

export function deleteArticle(id: string) {
  return http.delete<null>(`/admin/articles/${id}`)
}

export function updateArticleStatus(id: string, data: ArticleStatusInput) {
  return http.put<null>(`/admin/articles/${id}/status`, data)
}

export function toggleArticleHidden(id: string, hidden: boolean) {
  return http.put<null>(`/admin/articles/${id}/hidden`, { hidden })
}
