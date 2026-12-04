import { http } from '@/utils/request'
import { trimTextFields } from '@/utils/form-text'
import type { PaginatedData } from '@/types/api'
import type { ColumnAdmin, ColumnAdminDirectory, ColumnDirectory, ColumnUpdateInput, ColumnCreateInput, ColumnNavigation, ColumnPublic, ColumnQuery } from '@/types/column'

export const getColumns = (params: ColumnQuery = {}, signal?: AbortSignal) => http.get<PaginatedData<ColumnPublic>>('/columns', { params: trimTextFields(params, ['keyword']), signal })
export const getColumn = (slug: string) => http.get<ColumnPublic>(`/columns/${encodeURIComponent(slug)}`)
export const getColumnArticles = (slug: string, page = 1) => http.get<ColumnDirectory>(`/columns/${encodeURIComponent(slug)}/articles`, { params: { page, page_size: 30 } })
export const getColumnNavigation = (slug: string, id: string) => http.get<ColumnNavigation>(`/columns/${encodeURIComponent(slug)}/articles/${id}/navigation`)
export const getArticleColumns = (slug: string) => http.get<ColumnPublic[]>(`/articles/${encodeURIComponent(slug)}/columns`)
export const getAdminColumns = (params: ColumnQuery = {}) => http.get<PaginatedData<ColumnAdmin>>('/admin/columns', { params: trimTextFields(params, ['keyword']) })
export const getAdminColumn = (id: string) => http.get<ColumnAdmin>(`/admin/columns/${id}`)
export const createColumn = (data: ColumnCreateInput) => http.post<ColumnAdmin>('/admin/columns', trimTextFields(data, ['name', 'slug', 'summary', 'cover']))
export const updateColumn = (id: string, data: ColumnUpdateInput) => http.put<ColumnAdmin>(`/admin/columns/${id}`, trimTextFields(data, ['name', 'summary', 'cover']))
export const deleteColumn = (id: string) => http.delete<null>(`/admin/columns/${id}`)
export const getAdminColumnArticles = (id: string, page = 1, pageSize = 100) => http.get<ColumnAdminDirectory>(`/admin/columns/${id}/articles`, { params: { page, page_size: pageSize } })
export const replaceColumnArticles = (id: string, article_ids: string[], revision: number) => http.put<ColumnAdminDirectory>(`/admin/columns/${id}/articles`, { article_ids, revision })
export const addArticleToColumn = (id: string, articleID: string) => http.put<ColumnAdmin>(`/admin/columns/${id}/articles/${articleID}`)
export const removeArticleFromColumn = (id: string, articleID: string) => http.delete<ColumnAdmin>(`/admin/columns/${id}/articles/${articleID}`)
export const getAdminArticleColumns = (id: string) => http.get<ColumnAdmin[]>(`/admin/articles/${id}/columns`)
