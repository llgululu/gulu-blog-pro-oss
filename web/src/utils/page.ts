import type { PageQuery, PaginatedData } from '@/types/api'

/** A safe empty paginated payload, used when the backend returns `data: null`. */
export function emptyPage<T>(pageSize = 10): PaginatedData<T> {
  return { list: [], total: 0, page: 1, page_size: pageSize }
}

/** Load the full dataset from a paginated admin endpoint for selection controls. */
export async function getAllPages<T>(loadPage: (params: PageQuery) => Promise<PaginatedData<T>>): Promise<T[]> {
  const items: T[] = []
  let page = 1
  while (true) {
    const result = await loadPage({ page, page_size: 100 })
    items.push(...result.list)
    if (items.length >= result.total || !result.list.length) return items
    page += 1
  }
}
