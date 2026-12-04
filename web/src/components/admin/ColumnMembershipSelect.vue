<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { getAdminColumns } from '@/api/column'
import type { ColumnAdmin } from '@/types/column'
import ArticleMetadataSelect from './ArticleMetadataSelect.vue'
import Pagination from '@/components/common/Pagination.vue'
import { createColumnRequestGuard } from '@/utils/column-context'

const props = defineProps<{ modelValue: string[]; memberships: ColumnAdmin[]; disabled?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [ids: string[]] }>()
const query = ref(''), page = ref(1), total = ref(0)
const candidates = ref<ColumnAdmin[]>([]), loading = ref(true), error = ref('')
const cache = ref<Record<string, ColumnAdmin>>({})
const guard = createColumnRequestGuard()
let timer = 0
watch(() => props.memberships, columns => {
  for (const column of columns) cache.value[column.id] = column
}, { immediate: true })
const pageCount = computed(() => Math.max(1, Math.ceil(total.value / 10)))
const toOption = (column: ColumnAdmin) => ({ id: column.id, name: column.name, note: column.status === 'draft' ? '草稿' : undefined })
const options = computed(() => candidates.value.map(toOption))
const selectedOptions = computed(() => props.modelValue.flatMap(id => cache.value[id] ? [toOption(cache.value[id])] : []))
async function load() {
  window.clearTimeout(timer)
  const token = guard.next()
  loading.value = true; error.value = ''
  try {
    const data = await getAdminColumns({ page: page.value, page_size: 10, keyword: query.value })
    if (!guard.isCurrent(token)) return
    candidates.value = data.list; total.value = data.total
    for (const column of data.list) cache.value[column.id] = column
    if (page.value > pageCount.value) { page.value = pageCount.value; void load() }
  } catch (e) {
    if (guard.isCurrent(token)) { candidates.value = []; error.value = (e as Error).message || '专栏列表加载失败' }
  } finally {
    if (guard.isCurrent(token)) loading.value = false
  }
}
// ElSelect owns IME composition; invalidate stale responses before debouncing the request.
function search(value: string) {
  if (props.disabled) return
  query.value = value.trim(); page.value = 1
  window.clearTimeout(timer); guard.invalidate()
  loading.value = true; error.value = ''
  if (!query.value) void load()
  else timer = window.setTimeout(load, 300)
}
function goPage(value: number) {
  if (props.disabled || loading.value) return
  page.value = value; void load()
}
void load()
onBeforeUnmount(() => { window.clearTimeout(timer); guard.invalidate() })
</script>

<template>
  <ArticleMetadataSelect
    :model-value="modelValue"
    :options="options"
    :selected-options="selectedOptions"
    :loading="loading"
    :error="error"
    :disabled="disabled"
    remote
    fallback-label="已选专栏"
    label="搜索并选择所属专栏"
    placeholder="搜索或选择专栏…"
    loading-text="正在加载专栏…"
    no-match-text="没有匹配的专栏"
    :empty-text="query ? '没有匹配的专栏' : '暂无专栏，请先在专栏管理中创建'"
    retry-text="重新加载专栏"
    @update:model-value="emit('update:modelValue', $event)"
    @search="search"
    @clear="search('')"
    @retry="load"
  >
    <template #footer>
      <p role="status">已选 {{ modelValue.length }} 个专栏<span v-if="!loading && !error"> · {{ query ? '匹配' : '共' }} {{ total }} 个</span></p>
      <fieldset v-if="!error" :disabled="disabled || loading" class="min-w-0"><Pagination compact :page="page" :page-count="pageCount" @update:page="goPage" /></fieldset>
    </template>
  </ArticleMetadataSelect>
</template>
