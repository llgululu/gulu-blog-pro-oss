import { http } from '@/utils/request'
import { trimTextFields } from '@/utils/form-text'
import { emptyPage } from '@/utils/page'
import type { PaginatedData } from '@/types/api'
import type {
  AdminComment,
  AdminCommentQuery,
  Comment,
  CommentInput,
} from '@/types/comment'

// ---- public ---------------------------------------------------------------
function articleAccess(password?: string) {
  return password === undefined ? undefined : { Authorization: `ArticlePassword ${encodeURIComponent(password)}` }
}

export function getComments(articleId: string, password?: string) {
  return http
    .get<PaginatedData<Comment> | null>('/comments', {
      params: { article_id: articleId },
      headers: articleAccess(password),
    })
    .then((d) => d ?? emptyPage<Comment>())
}

export function postComment(data: CommentInput, password?: string) {
  return http.post<{ id: string }>('/comments', trimTextFields(data, ['nickname', 'email']), { headers: articleAccess(password) })
}

// ---- admin ----------------------------------------------------------------
export function getAdminComments(params: AdminCommentQuery = {}) {
  return http
    .get<PaginatedData<AdminComment> | null>('/admin/comments', { params: trimTextFields(params, ['keyword']) })
    .then((d) => d ?? emptyPage<AdminComment>())
}

export function reviewComment(id: string, status: 'approved' | 'rejected') {
  return http.put<null>(`/admin/comments/${id}/status`, { status })
}

export function deleteComment(id: string) {
  return http.delete<null>(`/admin/comments/${id}`)
}

export function replyComment(id: string, content: string) {
  return http.post<{ id: string }>(`/admin/comments/${id}/reply`, { content })
}
