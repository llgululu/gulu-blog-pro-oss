<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import draggable from 'vuedraggable'
import { getAdminArticles } from '@/api/article'
import type { AdminArticleListItem } from '@/types/article'
import type { ColumnArticleEntry } from '@/types/column'
import { appendColumnArticles, moveColumnArticle, removeColumnArticles, reorderColumnPage } from '@/utils/column-directory'
import { createColumnRequestGuard } from '@/utils/column-context'
import Pagination from '@/components/common/Pagination.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import AppIcon from '@/components/common/AppIcon.vue'

const props = defineProps<{ modelValue: string[]; entries: Record<string, ColumnArticleEntry>; disabled?: boolean; directoryLoading?: boolean; fill?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [ids: string[]]; cache: [entries: ColumnArticleEntry[]] }>()
const query = ref(''), targetQuery = ref(''), sourcePage = ref(1), targetPage = ref(1), total = ref(0)
const candidates = ref<AdminArticleListItem[]>([]), checkedSource = ref<string[]>([]), checkedTarget = ref<string[]>([])
const loading = ref(false), error = ref(''), composing = ref(false), input = ref<HTMLInputElement | null>(null), targetInput = ref<HTMLInputElement | null>(null)
const guard = createColumnRequestGuard()
let timer = 0
const available = computed(() => candidates.value.filter(a => !props.modelValue.includes(a.id)))
const sourcePages = computed(() => Math.max(1, Math.ceil(total.value / 10)))
const filtering = computed(() => !!targetQuery.value.trim())
const filteredIds = computed(() => { const keyword = targetQuery.value.trim().toLowerCase(); return keyword ? props.modelValue.filter(id => entry(id).title.toLowerCase().includes(keyword)) : props.modelValue })
const targetPages = computed(() => Math.max(1, Math.ceil(filteredIds.value.length / 30)))
const offset = computed(() => (targetPage.value - 1) * 30)
function entry(id: string): ColumnArticleEntry { return props.entries[id] || { id, title: '文章已删除或不存在', slug: '', cover: '', is_encrypted: false, position: 0, missing: true } }
const selectedPage = computed({
  get: () => filteredIds.value.slice(offset.value, offset.value + 30).map(entry),
  set: (items: ColumnArticleEntry[]) => emit('update:modelValue', reorderColumnPage(props.modelValue, offset.value, items.map(a => a.id))),
})
const status = (a: { missing?: boolean; hidden?: boolean; status?: string }) => a.missing ? '失效条目' : a.hidden ? '隐藏' : a.status === 'published' ? '已发布' : '草稿'
async function load() {
  const token = guard.next(); loading.value = true; error.value = ''
  try {
    const data = await getAdminArticles({ page: sourcePage.value, page_size: 10, keyword: query.value.trim(), status: 'all' })
    if (!guard.isCurrent(token)) return
    candidates.value = data.list; total.value = data.total
    emit('cache', data.list.map(a => ({ id: a.id, title: a.title, slug: a.slug, cover: a.cover || '', status: a.status, hidden: a.hidden, is_encrypted: a.is_encrypted, position: 0 })))
  } catch (e) { if (guard.isCurrent(token)) error.value = (e as Error).message || '文章读取失败' }
  finally { if (guard.isCurrent(token)) loading.value = false }
}
function search() { if (composing.value) return; guard.invalidate(); window.clearTimeout(timer); sourcePage.value = 1; timer = window.setTimeout(load, 300) }
function beginComposition() { composing.value = true; guard.invalidate(); window.clearTimeout(timer) }
function enter(event: KeyboardEvent) { if (composing.value || event.isComposing) return; event.preventDefault(); window.clearTimeout(timer); sourcePage.value = 1; void load() }
function clear() { query.value = ''; window.clearTimeout(timer); sourcePage.value = 1; void load(); input.value?.focus() }
function clearTarget() { targetQuery.value = ''; targetInput.value?.focus() }
function sourceGo(page: number) { window.clearTimeout(timer); sourcePage.value = page; void load() }
function toggle(ids: string[], id: string, checked: boolean): string[] { return checked ? [...new Set([...ids, id])] : ids.filter(v => v !== id) }
function selectPage(side: 'source' | 'target', checked: boolean) {
  if (side === 'source') checkedSource.value = checked ? appendColumnArticles(checkedSource.value, available.value.map(a => a.id)) : removeColumnArticles(checkedSource.value, available.value.map(a => a.id))
  else checkedTarget.value = checked ? appendColumnArticles(checkedTarget.value, selectedPage.value.map(a => a.id)) : removeColumnArticles(checkedTarget.value, selectedPage.value.map(a => a.id))
}
function add() { if (props.disabled) return; emit('update:modelValue', appendColumnArticles(props.modelValue, checkedSource.value)); checkedSource.value = [] }
function remove(ids = checkedTarget.value) { if (props.disabled) return; emit('update:modelValue', removeColumnArticles(props.modelValue, ids)); checkedTarget.value = [] }
function move(id: string, delta: number) {
  if (props.disabled) return
  const next = moveColumnArticle(props.modelValue, id, delta)
  targetPage.value = Math.floor(next.indexOf(id) / 30) + 1
  emit('update:modelValue', next)
}
watch(() => props.modelValue, ids => {
  checkedSource.value = checkedSource.value.filter(id => !ids.includes(id))
  checkedTarget.value = checkedTarget.value.filter(id => ids.includes(id))
  targetPage.value = Math.min(targetPage.value, targetPages.value)
})
watch(targetQuery, () => { targetPage.value = 1 })
onMounted(load)
onBeforeUnmount(() => { guard.invalidate(); window.clearTimeout(timer) })
</script>

<template>
  <div class="column-transfer" :class="{ 'column-transfer--fill': fill }">
    <div class="column-transfer-grid grid gap-3 items-stretch">
      <section class="column-transfer-pane border rounded-lg min-w-0 flex flex-col" aria-labelledby="transfer-source-title">
        <div class="p-3 border-b space-y-3">
          <h3 id="transfer-source-title" class="text-sm font-medium">可选文章 <span class="meta-mono">{{ total }}</span></h3>
          <div class="relative"><label for="transfer-search" class="sr-only">搜索可选文章</label><input id="transfer-search" ref="input" v-model="query" :disabled="disabled" class="input text-sm pr-10" placeholder="搜索文章标题…" @input="search" @compositionstart="beginComposition" @compositionend="composing = false; search()" @keydown.enter="enter" /><button v-if="query" type="button" :disabled="disabled" class="btn btn-ghost absolute right-1 top-1 px-2" aria-label="清除文章搜索" @click="clear">×</button></div>
          <label class="text-xs flex items-center gap-2"><input type="checkbox" aria-label="选择本页可选文章" :disabled="disabled || loading || !!error || !available.length" :checked="!!available.length && available.every(a => checkedSource.includes(a.id))" :indeterminate="available.some(a => checkedSource.includes(a.id)) && !available.every(a => checkedSource.includes(a.id))" @change="selectPage('source', ($event.target as HTMLInputElement).checked)" />本页全选<span class="ml-auto" style="color:var(--text-secondary)">已勾选 {{ checkedSource.length }}</span></label>
        </div>
        <div class="column-transfer-list min-h-64 max-h-[420px] overflow-y-auto flex-1 p-2">
          <LoadingSpinner v-if="loading" />
          <div v-else-if="error" role="alert" class="p-3 text-sm"><p>{{ error }}</p><button type="button" class="btn btn-ghost mt-2" @click="load">重试文章读取</button></div>
          <p v-else-if="!available.length" class="p-5 text-sm" style="color:var(--text-secondary)">{{ !candidates.length ? (query ? '没有匹配的文章' : '还没有可选文章') : '本页文章均已收录，可搜索或翻页选择其他文章。' }}</p>
          <ul v-else class="space-y-1"><li v-for="article in available" :key="article.id"><label class="flex items-start gap-2 p-3 rounded-md hover:bg-[var(--bg-tertiary)]"><input type="checkbox" class="mt-1" :aria-label="article.title" :disabled="disabled" :checked="checkedSource.includes(article.id)" @change="checkedSource = toggle(checkedSource, article.id, ($event.target as HTMLInputElement).checked)" /><span class="min-w-0"><span class="block break-words text-sm">{{ article.title }}</span><span class="block text-xs mt-1" style="color:var(--text-secondary)">{{ status(article) }}<span v-if="article.is_encrypted"> · 密码保护</span></span></span></label></li></ul>
        </div>
        <div class="p-3 border-t"><Pagination :page="sourcePage" :page-count="sourcePages" @update:page="sourceGo" /></div>
      </section>
      <div class="column-transfer-actions flex justify-center items-center gap-2" role="group" aria-label="移动选中文章">
        <button type="button" class="btn btn-primary text-xs px-3" :disabled="disabled || !checkedSource.length" @click="add">加入选中 <span aria-hidden="true">→</span></button>
        <button type="button" class="btn btn-ghost text-xs px-3" :disabled="disabled || !checkedTarget.length" @click="remove()"><span aria-hidden="true">←</span> 移出选中</button>
      </div>
      <section class="column-transfer-pane border rounded-lg min-w-0 flex flex-col" aria-labelledby="transfer-target-title">
        <div class="p-3 border-b space-y-3">
          <h3 id="transfer-target-title" class="text-sm font-medium">已选文章 <span class="meta-mono">{{ modelValue.length }}</span></h3>
          <div class="relative"><label for="transfer-target-search" class="sr-only">筛选已选文章</label><input id="transfer-target-search" ref="targetInput" v-model="targetQuery" :disabled="disabled" class="input text-sm pr-10" placeholder="筛选已选文章…" /><button v-if="targetQuery" type="button" :disabled="disabled" class="btn btn-ghost absolute right-1 top-1 px-2" aria-label="清除已选筛选" @click="clearTarget">×</button></div>
          <label class="text-xs flex items-center gap-2"><input type="checkbox" aria-label="选择本页已选文章" :disabled="disabled || !selectedPage.length" :checked="!!selectedPage.length && selectedPage.every(a => checkedTarget.includes(a.id))" :indeterminate="selectedPage.some(a => checkedTarget.includes(a.id)) && !selectedPage.every(a => checkedTarget.includes(a.id))" @change="selectPage('target', ($event.target as HTMLInputElement).checked)" />本页全选<span class="ml-auto" style="color:var(--text-secondary)">已勾选 {{ checkedTarget.length }}</span></label>
        </div>
        <div class="column-transfer-list min-h-64 max-h-[420px] overflow-y-auto flex-1 p-2">
          <LoadingSpinner v-if="directoryLoading" />
          <p v-else-if="!selectedPage.length" class="p-5 text-sm" style="color:var(--text-secondary)">{{ filtering ? '没有匹配的已选文章' : '从可选文章勾选后，点击“加入选中”。' }}</p>
          <draggable v-else v-model="selectedPage" tag="ol" item-key="id" handle=".column-drag-handle" :disabled="disabled || filtering" :animation="0" class="space-y-2">
            <template #item="{ element, index }"><li class="border rounded-md p-3" :data-selected-id="element.id"><div class="flex items-start gap-2"><span v-if="!filtering" class="column-drag-handle cursor-grab" aria-hidden="true">⠿</span><input type="checkbox" class="mt-1" :aria-label="`选中已收录 ${element.title}`" :disabled="disabled" :checked="checkedTarget.includes(element.id)" @change="checkedTarget = toggle(checkedTarget, element.id, ($event.target as HTMLInputElement).checked)" /><span class="meta-mono shrink-0">{{ modelValue.indexOf(element.id) + 1 }}</span><div class="min-w-0 flex-1"><p class="text-sm break-words">{{ element.title }}</p><p class="text-xs mt-1" style="color:var(--text-secondary)">{{ status(element) }}<span v-if="element.is_encrypted"> · 密码保护</span></p></div></div><div class="flex flex-wrap justify-end gap-1 mt-2"><button type="button" class="btn btn-ghost px-2 py-1 text-xs" :aria-label="`上移 ${element.title}`" :disabled="disabled || filtering || offset + index === 0" @click="move(element.id, -1)"><AppIcon name="arrow-up" :size="14" />上移</button><button type="button" class="btn btn-ghost px-2 py-1 text-xs" :aria-label="`下移 ${element.title}`" :disabled="disabled || filtering || offset + index === modelValue.length - 1" @click="move(element.id, 1)"><AppIcon name="arrow-down" :size="14" />下移</button><button type="button" class="btn btn-ghost px-2 py-1 text-xs" :aria-label="`移除 ${element.title}`" :disabled="disabled" @click="remove([element.id])">移除</button></div></li></template>
          </draggable>
        </div>
        <div class="p-3 border-t"><Pagination v-model:page="targetPage" :page-count="targetPages" /></div>
      </section>
    </div>
  </div>
</template>

<style scoped>
.column-transfer { container-type:inline-size; }
.column-transfer--fill {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  overflow-y: auto;
}
.column-transfer--fill .column-transfer-grid {
  flex: 1;
  min-height: 0;
}
.column-transfer--fill .column-transfer-pane {
  min-height: 22rem;
}
.column-transfer--fill .column-transfer-pane > :not(.column-transfer-list) {
  flex-shrink: 0;
}
.column-transfer--fill .column-transfer-list {
  min-height: 0;
  max-height: none;
}

@container (min-width: 640px) {
  .column-transfer-grid { grid-template-columns:minmax(0,1fr) auto minmax(0,1fr); }
  .column-transfer-actions { flex-direction:column; }
  .column-transfer--fill .column-transfer-grid { grid-template-rows:minmax(0,1fr); }
  .column-transfer--fill .column-transfer-pane { min-height:0; }
}
</style>
