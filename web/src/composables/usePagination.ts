import { computed, ref } from 'vue'

export function usePagination(initialPageSize = 10) {
  const page = ref(1)
  const pageSize = ref(initialPageSize)
  const total = ref(0)

  const pageCount = computed(() =>
    Math.max(1, Math.ceil(total.value / pageSize.value)),
  )
  const hasPrev = computed(() => page.value > 1)
  const hasNext = computed(() => page.value < pageCount.value)

  function setTotal(t: number) {
    total.value = t
  }
  function goTo(p: number) {
    page.value = Math.min(Math.max(1, p), pageCount.value)
  }
  function prev() {
    if (hasPrev.value) page.value--
  }
  function next() {
    if (hasNext.value) page.value++
  }
  function reset() {
    page.value = 1
  }

  return { page, pageSize, total, pageCount, hasPrev, hasNext, setTotal, goTo, prev, next, reset }
}
