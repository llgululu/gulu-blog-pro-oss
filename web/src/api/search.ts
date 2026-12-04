import { getArticles } from './article'
import { getCategoriesPage } from './category'
import { getTagsPage } from './tag'
import { getColumns } from './column'
import { searchTypes, type SearchGroup, type SearchQuery, type SearchType } from '@/types/search'

/** Aggregate only public, bounded endpoints. Each group has its own total. */
export async function searchContent(query: SearchQuery, signal?: AbortSignal): Promise<SearchGroup[]> {
  const keyword = query.keyword.trim()
  if (!keyword) return []
  const types = searchTypes.filter(item => !query.type || query.type === 'all' || item.type === query.type)
  const params = { keyword, page: query.page ?? 1, page_size: query.pageSize ?? 6 }

  async function load(type: SearchType, label: string): Promise<SearchGroup> {
    switch (type) {
      case 'article': {
        const data = await getArticles(params, signal)
        return { type, label, total: data.total, items: data.list.map(article => ({
          id: article.id, type, title: article.title, summary: article.summary,
          to: { name: 'article', params: { slug: article.slug } }, article,
        })) }
      }
      case 'category': {
        const data = await getCategoriesPage(params, signal)
        return { type, label, total: data.total, items: data.list.map(category => ({
          id: category.id, type, title: category.name, summary: category.description ?? '',
          to: { path: '/articles', query: { category: category.id } }, articleCount: category.article_count,
        })) }
      }
      case 'tag': {
        const data = await getTagsPage(params, signal)
        return { type, label, total: data.total, items: data.list.map(tag => ({
          id: tag.id, type, title: tag.name, summary: '',
          to: { path: '/articles', query: { tag: tag.id } }, articleCount: tag.article_count,
        })) }
      }
      case 'column': {
        const data = await getColumns(params, signal)
        return { type, label, total: data.total, items: data.list.map(column => ({
          id: column.id, type, title: column.name, summary: column.summary,
          to: { name: 'column', params: { slug: column.slug } }, articleCount: column.article_count, column,
        })) }
      }
    }
  }
  return Promise.all(types.map(({ type, label }) => load(type, label)))
}
