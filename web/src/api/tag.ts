import { http } from '@/utils/request'
import { trimTextFields } from '@/utils/form-text'
import { emptyPage, getAllPages } from '@/utils/page'
import type { PaginatedData, PageQuery } from '@/types/api'
import type { Tag, TagInput } from '@/types/tag'

// ---- public ---------------------------------------------------------------
export function getTags() {
  return http.get<Tag[] | null>('/tags').then((d) => d ?? [])
}

export function getTagsPage(params: PageQuery = {}, signal?: AbortSignal) {
  return http.get<PaginatedData<Tag>>('/tags', {
    params: { page: 1, page_size: 24, ...trimTextFields(params, ['keyword']) },
    signal,
  })
}

// ---- admin ----------------------------------------------------------------
export function getAdminTags(params: PageQuery = {}) {
  return http
    .get<PaginatedData<Tag> | null>('/admin/tags', { params: trimTextFields(params, ['keyword']) })
    .then((d) => d ?? emptyPage<Tag>())
}

export function getAllAdminTags() {
  return getAllPages(getAdminTags)
}

export function createTag(data: TagInput) {
  return http.post<{ id: string }>('/admin/tags', trimTextFields(data, ['name', 'slug']))
}

export function updateTag(id: string, data: Partial<TagInput>) {
  return http.put<null>(`/admin/tags/${id}`, trimTextFields(data, ['name', 'slug']))
}

export function deleteTag(id: string) {
  return http.delete<null>(`/admin/tags/${id}`)
}
