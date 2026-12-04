import { computed, onBeforeUnmount, ref, shallowRef, watch, type WatchSource } from 'vue'
import type { PaginatedData } from '@/types/api'

/** Owns paging and request lifetime; rendering and domain filters stay with callers. */
export function useInfiniteList<T extends { id: string }>(
  source: WatchSource,
  fetchPage: (page: number, pageSize: number, signal: AbortSignal) => Promise<PaginatedData<T>>,
  pageSize = 24,
) {
  const items = shallowRef<T[]>([])
  const total = ref(0)
  const loading = ref(false)
  const error = ref('')
  const finished = ref(false)
  const hasMore = computed(() => !finished.value)
  let nextPage = 1
  let version = 0
  let controller: AbortController | undefined

  async function loadMore() {
    if (loading.value || finished.value) return
    const current = version
    const request = new AbortController()
    controller = request
    loading.value = true
    error.value = ''
    try {
      const data = await fetchPage(nextPage, pageSize, request.signal)
      if (current !== version || request.signal.aborted) return
      const known = new Set(items.value.map(item => item.id))
      items.value = [...items.value, ...data.list.filter(item => !known.has(item.id))]
      total.value = data.total
      finished.value = data.list.length < pageSize || nextPage * pageSize >= data.total
      nextPage += 1
    } catch {
      if (current === version && !request.signal.aborted) error.value = '加载失败，请重试。'
    } finally {
      if (current === version) loading.value = false
    }
  }

  function reset() {
    version += 1
    controller?.abort()
    items.value = []
    total.value = 0
    loading.value = false
    error.value = ''
    finished.value = false
    nextPage = 1
    void loadMore()
  }

  watch(source, reset, { immediate: true })
  onBeforeUnmount(() => { version += 1; controller?.abort() })
  return { items, total, loading, error, hasMore, loadMore, reset }
}
