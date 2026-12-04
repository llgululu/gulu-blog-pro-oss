export interface Category {
  id: string
  name: string
  slug: string
  description?: string
  article_count: number
  created_at: string
  updated_at?: string
}

export interface CategoryInput {
  name: string
  slug?: string
  description?: string
}
