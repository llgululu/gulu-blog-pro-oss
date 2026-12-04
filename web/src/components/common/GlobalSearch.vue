<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useId, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useGlobalSearch } from '@/composables/useGlobalSearch'
import { useContentSearch } from '@/composables/useContentSearch'
import type { SearchItem } from '@/types/search'
import ModalDialog from '@/components/common/ModalDialog.vue'

const router = useRouter()
const { isOpen, openSearch, closeSearch } = useGlobalSearch()
const { groups, loading, searched, error, search, clear } = useContentSearch()
const keyword = ref('')
const composing = ref(false)
const pending = ref(false)
const activeIndex = ref(-1)
const inputEl = ref<HTMLInputElement | null>(null)
const resultsEl = ref<HTMLElement | null>(null)
const listID = useId()
const results = computed(() => groups.value.flatMap(group => group.items.map(item => ({ ...item, label: group.label }))))
const busy = computed(() => loading.value || pending.value)
let debounce = 0

watch(isOpen, value => {
  window.clearTimeout(debounce)
  clear()
  keyword.value = ''
  composing.value = false
  pending.value = false
  activeIndex.value = -1
  if (value) void nextTick(() => inputEl.value?.focus())
})
watch(results, items => { activeIndex.value = items.length ? 0 : -1 })
watch(activeIndex, index => {
  void nextTick(() => resultsEl.value?.querySelector<HTMLElement>(`[data-index="${index}"]`)?.scrollIntoView({ block: 'nearest' }))
})

function run() {
  window.clearTimeout(debounce)
  pending.value = false
  if (isOpen.value) void search({ keyword: keyword.value, pageSize: 3 })
}
function onInput(event?: Event) {
  window.clearTimeout(debounce)
  clear()
  pending.value = false
  activeIndex.value = -1
  if (composing.value || (event instanceof InputEvent && event.isComposing) || !keyword.value.trim()) return
  pending.value = true
  debounce = window.setTimeout(run, 300)
}
function beginComposition() {
  composing.value = true
  window.clearTimeout(debounce)
  clear()
  pending.value = false
}
function go(item?: SearchItem) {
  const target = item ?? results.value[activeIndex.value]
  if (!target) return
  closeSearch()
  void router.push(target.to)
}
function viewAll() {
  const q = keyword.value.trim()
  if (!q) return
  closeSearch()
  void router.push({ path: '/search', query: { q } })
}
function onKeydown(event: KeyboardEvent) {
  if (event.isComposing || composing.value || event.keyCode === 229) return
  if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
    event.preventDefault()
    if (results.value.length) {
      const delta = event.key === 'ArrowDown' ? 1 : -1
      activeIndex.value = (activeIndex.value + delta + results.value.length) % results.value.length
    }
  }
  if (event.key === 'Enter') {
    event.preventDefault()
    if (busy.value || !results.value.length) viewAll()
    else go()
  }
}
function onGlobalKeydown(event: KeyboardEvent) {
  if (event.isComposing || event.keyCode === 229) return
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
    event.preventDefault()
    if (isOpen.value) closeSearch()
    else openSearch()
  }
}
function escapeHTML(text: string): string {
  return text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;').replace(/'/g, '&#39;')
}
function highlight(text: string): string {
  const query = keyword.value.trim()
  if (!query) return escapeHTML(text)
  const escaped = query.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const matches = new RegExp(escaped, 'gi')
  let result = '', start = 0
  for (const match of text.matchAll(matches)) {
    const index = match.index ?? 0
    result += escapeHTML(text.slice(start, index)) + '<mark>' + escapeHTML(match[0]) + '</mark>'
    start = index + match[0].length
  }
  return result + escapeHTML(text.slice(start))
}
onMounted(() => document.addEventListener('keydown', onGlobalKeydown))
onBeforeUnmount(() => {
  document.removeEventListener('keydown', onGlobalKeydown)
  window.clearTimeout(debounce)
})
</script>

<template>
  <ModalDialog :model-value="isOpen" title="全站搜索" @update:model-value="value => { if (!value) closeSearch() }">
    <label :for="`${listID}-input`" class="sr-only">搜索文章、分类、标签、专栏</label>
    <input :id="`${listID}-input`" ref="inputEl" v-model="keyword" type="search" class="input" maxlength="120" autofocus
      placeholder="搜索文章、分类、标签、专栏…" role="combobox" aria-autocomplete="list"
      :aria-expanded="results.length > 0" :aria-controls="listID"
      :aria-activedescendant="activeIndex >= 0 ? `${listID}-${activeIndex}` : undefined"
      @input="onInput" @compositionstart="beginComposition" @compositionend="composing = false; onInput()" @keydown="onKeydown" />

    <div ref="resultsEl" class="max-h-[50vh] overflow-y-auto mt-3">
      <div v-if="busy" class="px-4 py-6 text-center text-sm" role="status" style="color: var(--text-secondary)">搜索中…</div>
      <div v-else-if="error" class="px-4 py-6 text-center text-sm" role="alert">
        <p>{{ error }}</p><button type="button" class="btn btn-ghost mt-3" @click="run">重试</button>
      </div>
      <div v-else-if="searched && !results.length" class="px-4 py-6 text-center text-sm" role="status" style="color: var(--text-secondary)">没有匹配的内容</div>
      <div :id="listID" role="listbox" aria-label="搜索结果" :aria-busy="busy">
        <RouterLink v-for="(item, index) in results" :id="`${listID}-${index}`" :key="`${item.type}:${item.id}`"
          :to="item.to" role="option" :aria-selected="index === activeIndex" :data-index="index"
          class="search-result w-full text-left px-4 py-3 flex items-center gap-3 rounded-md transition-colors"
          :style="{ background: index === activeIndex ? 'var(--bg-tertiary)' : undefined }"
          @click="closeSearch" @mouseenter="activeIndex = index" @focus="activeIndex = index">
          <div class="flex-1 min-w-0">
            <div class="text-sm font-medium break-words line-clamp-2" style="color: var(--text-primary)" v-html="highlight(item.title)" />
            <div v-if="item.summary" class="text-xs mt-1 line-clamp-1" style="color: var(--text-secondary)" v-html="highlight(item.summary)" />
            <div v-if="item.articleCount !== undefined" class="meta-mono mt-1">{{ item.articleCount }} 篇文章</div>
          </div>
          <span class="tag-chip shrink-0">{{ item.label }}</span>
        </RouterLink>
      </div>
      <div v-if="!busy && !searched && !error" class="px-4 py-6 text-center text-sm" style="color: var(--text-secondary)">输入关键词搜索文章、分类、标签与专栏</div>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-3 mt-4 pt-3 border-t">
      <span class="meta-mono text-xs">↑↓ 选择 · Enter 打开 · Esc 关闭</span>
      <button v-if="keyword.trim()" type="button" class="btn btn-ghost text-sm" @click="viewAll">查看全部结果</button>
    </div>
  </ModalDialog>
</template>

<style scoped>
.search-result:hover { background: var(--bg-tertiary); }
.search-result:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
</style>
