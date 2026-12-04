import { http } from '@/utils/request'
import { trimTextFields } from '@/utils/form-text'
import { emptyPage } from '@/utils/page'
import type { PaginatedData, PageQuery } from '@/types/api'
import type { Media } from '@/types/media'

export function getMediaList(params: PageQuery = {}) {
  return http
    .get<PaginatedData<Media> | null>('/admin/media', { params: trimTextFields(params, ['keyword']) })
    .then((d) => d ?? emptyPage<Media>(20))
}

export function deleteMedia(id: string) {
  return http.delete<null>(`/admin/media/${id}`)
}
