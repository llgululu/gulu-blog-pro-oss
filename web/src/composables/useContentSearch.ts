import { computed, onBeforeUnmount, ref, shallowRef } from 'vue'
import { searchContent } from '@/api/search'
import type { SearchGroup, SearchQuery } from '@/types/search'

export function useContentSearch() {
  const groups = shallowRef<SearchGroup[]>([])
  const loading = ref(false)
  const searched = ref(false)
  const error = ref('')
  const total = computed(() => groups.value.reduce((sum, group) => sum + group.total, 0))
  let version = 0
  let controller: AbortController | undefined

  function clear() {
    version += 1
    controller?.abort()
    groups.value = []
    loading.value = false
    searched.value = false
    error.value = ''
  }
  async function search(query: SearchQuery) {
    clear()
    if (!query.keyword.trim()) return
    searched.value = true
    if ([...query.keyword.trim()].length > 120) {
      error.value = '搜索关键词不能超过 120 个字符。'
      return
    }
    const current = version
    const request = new AbortController()
    controller = request
    loading.value = true
    try {
      const result = await searchContent(query, request.signal)
      if (current === version && !request.signal.aborted) groups.value = result
    } catch {
      if (current === version && !request.signal.aborted) {
        error.value = '搜索暂时不可用，请重试。'
        request.abort()
      }
    } finally {
      if (current === version) loading.value = false
    }
  }
  onBeforeUnmount(clear)
  return { groups, total, loading, searched, error, search, clear }
}
