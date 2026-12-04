import { http } from '@/utils/request'
import { trimTextFields } from '@/utils/form-text'
import { emptyPage } from '@/utils/page'
import type { PaginatedData, PageQuery } from '@/types/api'
import type { LoginLog } from '@/types/log'

export function getLoginLogs(params: PageQuery = {}) {
  return http
    .get<PaginatedData<LoginLog> | null>('/admin/logs/login', { params: trimTextFields(params, ['keyword']) })
    .then((d) => d ?? emptyPage<LoginLog>())
}

export function clearLoginLogs() {
  return http.delete<null>('/admin/logs/login')
}
