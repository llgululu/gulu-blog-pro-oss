import { defineStore } from 'pinia'
import {
  getArticles,
  getArticleBySlug,
  createArticle as createArticleApi,
  updateArticle as updateArticleApi,
  deleteArticle as deleteArticleApi,
  likeArticle,
} from '@/api/article'
import type {
  ArticleDetail,
  ArticleInput,
  ArticleListItem,
  ArticleListQuery,
} from '@/types/article'

interface PaginationState {
  page: number
  pageSize: number
  total: number
}

interface FilterState {
  category: string
  tag: string
  sort: ArticleListQuery['sort']
  keyword: string
}

export const useArticleStore = defineStore('article', {
  state: () => ({
    articles: [] as ArticleListItem[],
    currentArticle: null as ArticleDetail | null,
    loading: false,
    pagination: { page: 1, pageSize: 10, total: 0 } as PaginationState,
    filters: { category: '', tag: '', sort: 'newest', keyword: '' } as FilterState,
  }),

  actions: {
    async fetchArticles(params: ArticleListQuery = {}) {
      this.loading = true
      try {
        const query: ArticleListQuery = {
          page: params.page ?? this.pagination.page,
          page_size: params.page_size ?? this.pagination.pageSize,
          category: (params.category ?? this.filters.category) || undefined,
          tag: (params.tag ?? this.filters.tag) || undefined,
          sort: params.sort ?? this.filters.sort,
          keyword: (params.keyword ?? this.filters.keyword) || undefined,
        }
        const data = await getArticles(query)
        this.articles = data.list
        this.pagination = {
          page: data.page,
          pageSize: data.page_size,
          total: data.total,
        }
      } finally {
        this.loading = false
      }
    },

    async fetchArticleBySlug(slug: string): Promise<ArticleDetail | null> {
      this.loading = true
      try {
        this.currentArticle = await getArticleBySlug(slug)
        return this.currentArticle
      } finally {
        this.loading = false
      }
    },

    async createArticle(data: ArticleInput) {
      return createArticleApi(data)
    },

    async updateArticle(id: string, data: Partial<ArticleInput>) {
      return updateArticleApi(id, data)
    },

    async deleteArticle(id: string) {
      await deleteArticleApi(id)
      this.articles = this.articles.filter((a) => a.id !== id)
    },

    async toggleLike(slug: string, fingerprint?: string) {
      const result = await likeArticle(slug, fingerprint)
      if (this.currentArticle && this.currentArticle.slug === slug) {
        this.currentArticle.is_liked = result.liked
        this.currentArticle.like_count = result.like_count
      }
      return result
    },
  },
})
