/** Standard response envelope returned by every backend endpoint. */
export interface ApiResponse<T = unknown> {
  code: number
  message: string
  data: T
}

/** Paginated `data` payload shape. */
export interface PaginatedData<T> {
  list: T[]
  total: number
  page: number
  page_size: number
}

/** Common pagination query params. */
export interface PageQuery {
  page?: number
  page_size?: number
  keyword?: string
}
