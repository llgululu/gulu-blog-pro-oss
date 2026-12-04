export type CommentStatus = 'pending' | 'approved' | 'rejected'

/** A reply nested under a top-level comment. */
export interface CommentReply {
  id: string
  nickname: string
  avatar?: string
  content: string
  reply_to: string | null
  reply_to_nickname?: string
  is_admin?: boolean
  created_at: string
}

/** Public top-level comment (tree structure). */
export interface Comment {
  id: string
  article_id: string
  nickname: string
  avatar?: string
  content: string
  reply_to: string | null
  replies?: CommentReply[]
  created_at: string
}

/** Admin flat comment row. */
export interface AdminComment {
  id: string
  article_id: string
  article_title?: string
  nickname: string
  email: string
  content: string
  status: CommentStatus
  reply_to: string | null
  created_at: string
}

export interface CommentInput {
  article_id: string
  nickname: string
  email: string
  content: string
  reply_to?: string | null
}

export interface AdminCommentQuery {
  page?: number
  page_size?: number
  status?: CommentStatus | 'all'
  article?: string
  keyword?: string
}
