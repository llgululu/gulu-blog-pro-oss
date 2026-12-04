export type ArticleStatus = 'draft' | 'published'

/** A minimal {id,name} ref embedded inside an article. */
export interface RefItem {
  id: string
  name: string
}

export interface ArticleNavRef {
  slug: string
  title: string
}

/** List item (public list & related shapes). */
export interface ArticleListItem {
  id: string
  title: string
  slug: string
  summary: string
  cover?: string
  category?: RefItem | null
  tags: RefItem[]
  like_count: number
  comment_count: number
  view_count: number
  is_top: boolean
  is_encrypted: boolean
  created_at: string
  updated_at: string
}

/** Admin list item — adds status. */
export interface AdminArticleListItem extends ArticleListItem {
  status: ArticleStatus
  hidden: boolean
}

/** Public detail — adds content, like state, prev/next nav. */
export interface ArticleDetail extends ArticleListItem {
  content: string
  is_liked: boolean
  is_encrypted: boolean
  prev_article?: ArticleNavRef | null
  next_article?: ArticleNavRef | null
}

export interface ArticleListQuery {
  page?: number
  page_size?: number
  category?: string
  tag?: string
  keyword?: string
  sort?: 'newest' | 'oldest' | 'popular'
}

export interface AdminArticleListQuery extends ArticleListQuery {
  status?: ArticleStatus | 'all'
}

/** Create / update payload (all optional on update). */
export interface ArticleInput {
  title: string
  slug?: string
  summary?: string
  content: string
  cover?: string
  category_id?: string
  tags?: string[]
  status?: ArticleStatus
  password?: string
  is_top?: boolean
}

export interface ArticleStatusInput {
  status: ArticleStatus
  is_top?: boolean
  move_to_top?: boolean
}

export interface LikeResult {
  liked: boolean
  like_count: number
}
