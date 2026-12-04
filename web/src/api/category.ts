import { http } from '@/utils/request'
import { trimTextFields } from '@/utils/form-text'
import { emptyPage, getAllPages } from '@/utils/page'
import type { PaginatedData, PageQuery } from '@/types/api'
import type { Category, CategoryInput } from '@/types/category'

// ---- public ---------------------------------------------------------------
export function getCategories() {
  return http.get<Category[] | null>('/categories').then((d) => d ?? [])
}

export function getCategoriesPage(params: PageQuery = {}, signal?: AbortSignal) {
  return http.get<PaginatedData<Category>>('/categories', {
    params: { page: 1, page_size: 24, ...trimTextFields(params, ['keyword']) },
    signal,
  })
}

// ---- admin ----------------------------------------------------------------
export function getAdminCategories(params: PageQuery = {}) {
  return http
    .get<PaginatedData<Category> | null>('/admin/categories', { params: trimTextFields(params, ['keyword']) })
    .then((d) => d ?? emptyPage<Category>())
}

export function getAllAdminCategories() {
  return getAllPages(getAdminCategories)
}

export function createCategory(data: CategoryInput) {
  return http.post<{ id: string }>('/admin/categories', trimTextFields(data, ['name', 'slug', 'description']))
}

export function updateCategory(id: string, data: Partial<CategoryInput>) {
  return http.put<null>(`/admin/categories/${id}`, trimTextFields(data, ['name', 'slug', 'description']))
}

export function deleteCategory(id: string) {
  return http.delete<null>(`/admin/categories/${id}`)
}
