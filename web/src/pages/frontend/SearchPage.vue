<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useSeo } from '@/composables/useSeo'
import { useContentSearch } from '@/composables/useContentSearch'
import { parseSearchScope, searchTypes, type SearchScope } from '@/types/search'
import ArticleCard from '@/components/common/ArticleCard.vue'
import ColumnCard from '@/components/column/ColumnCard.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Pagination from '@/components/common/Pagination.vue'

const route = useRoute(), router = useRouter()
const keyword = ref('')
const composing = ref(false)
const pending = ref(false)
const scope = computed(() => parseSearchScope(route.query.type))
const page = computed(() => {
  const value = Number(route.query.page)
  return Number.isSafeInteger(value) && value > 0 ? value : 1
})
const { groups, total, loading, searched, error, search, clear } = useContentSearch()
const visibleGroups = computed(() => groups.value.filter(group => group.items.length))
const pageSize = 12
const pageCount = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))
let debounce = 0
useSeo({ title: '搜索', description: '搜索站内文章、分类、标签与专栏。', noindex: true })

async function load() {
  const query = typeof route.query.q === 'string' ? route.query.q : ''
  const requestedScope = scope.value, requestedPage = page.value
  await search({ keyword: query, type: requestedScope, page: requestedScope === 'all' ? 1 : requestedPage, pageSize: requestedScope === 'all' ? 6 : pageSize })
  if (error.value || loading.value || !searched.value || requestedScope === 'all') return
  if (route.query.q === query && scope.value === requestedScope && page.value === requestedPage && requestedPage > pageCount.value) {
    void router.replace({ query: { ...route.query, page: undefined } })
  }
}
function navigate(type = scope.value, nextPage = 1) {
  window.clearTimeout(debounce)
  pending.value = false
  const q = keyword.value.trim()
  if (q === (route.query.q || '') && type === scope.value && nextPage === page.value) {
    void load()
    return
  }
  void router.replace({ path: '/search', query: { q: q || undefined, type: type === 'all' ? undefined : type, page: nextPage > 1 ? nextPage : undefined } })
}
function onInput(event?: Event) {
  window.clearTimeout(debounce)
  clear()
  pending.value = false
  if (composing.value || (event instanceof InputEvent && event.isComposing)) return
  pending.value = !!keyword.value.trim()
  debounce = window.setTimeout(() => navigate(), 300)
}
function beginComposition() {
  composing.value = true
  window.clearTimeout(debounce)
  pending.value = false
  clear()
}
function selectScope(type: SearchScope) {
  if (!composing.value) navigate(type)
}
function submit(event: KeyboardEvent) {
  if (event.isComposing || composing.value || event.keyCode === 229) return
  event.preventDefault()
  navigate()
}
watch(() => [route.query.q, route.query.type, route.query.page], () => {
  window.clearTimeout(debounce)
  pending.value = false
  keyword.value = typeof route.query.q === 'string' ? route.query.q : ''
  void load()
}, { immediate: true })
onBeforeUnmount(() => window.clearTimeout(debounce))
</script>

<template>
  <div class="max-w-4xl mx-auto px-4 sm:px-6 py-12">
    <header class="mb-8">
      <span class="kicker mb-3">Search</span>
      <h1 class="font-display text-3xl sm:text-4xl mt-3 mb-6">全站搜索</h1>
      <label for="site-search" class="sr-only">搜索文章、分类、标签、专栏</label>
      <input id="site-search" v-model="keyword" type="search" class="input text-lg py-3" maxlength="120"
        placeholder="搜索文章、分类、标签、专栏…" autofocus
        @input="onInput" @compositionstart="beginComposition" @compositionend="composing = false; onInput()" @keydown.enter="submit" />
      <div class="flex flex-wrap gap-2 mt-4" role="group" aria-label="搜索范围">
        <button type="button" class="btn btn-ghost" :aria-pressed="scope === 'all'"
          :style="scope === 'all' ? { background: 'var(--accent)', color: 'var(--on-accent)' } : {}" @click="selectScope('all')">全部</button>
        <button v-for="item in searchTypes" :key="item.type" type="button" class="btn btn-ghost" :aria-pressed="scope === item.type"
          :style="scope === item.type ? { background: 'var(--accent)', color: 'var(--on-accent)' } : {}"
          @click="selectScope(item.type)">{{ item.label }}</button>
      </div>
      <p v-if="searched && !loading && !pending && !error" class="meta-mono mt-3" role="status">找到 {{ total }} 个结果</p>
    </header>

    <LoadingSpinner v-if="loading || pending" />
    <div v-else-if="error" class="card p-8 text-center" role="alert">
      <p>{{ error }}</p><button type="button" class="btn btn-ghost mt-4" @click="load">重试</button>
    </div>
    <template v-else>
      <section v-for="group in visibleGroups" :key="group.type" class="mb-10" :aria-label="`${group.label}搜索结果`">
        <div class="flex flex-wrap items-center justify-between gap-3 mb-4">
          <h2 class="font-display text-xl">{{ group.label }} <span class="meta-mono">{{ group.total }}</span></h2>
          <button v-if="scope === 'all' && group.total > group.items.length" type="button" class="btn btn-ghost text-sm" @click="selectScope(group.type)">查看全部{{ group.label }}</button>
        </div>
        <div class="grid sm:grid-cols-2 gap-5">
          <template v-for="(item, index) in group.items" :key="`${item.type}:${item.id}`">
            <ArticleCard v-if="item.article" :article="item.article" :index="index" />
            <ColumnCard v-else-if="item.column" :column="item.column" />
            <RouterLink v-else :to="item.to" class="card card-hover p-6 group min-w-0">
              <span class="tag-chip">{{ group.label }}</span>
              <h3 class="font-display text-xl mt-3 break-words group-hover:text-[var(--accent)]">{{ item.title }}</h3>
              <p v-if="item.summary" class="text-sm mt-2 line-clamp-2" style="color: var(--text-secondary)">{{ item.summary }}</p>
              <p class="meta-mono mt-4">{{ item.articleCount }} 篇文章</p>
            </RouterLink>
          </template>
        </div>
      </section>
      <Pagination v-if="scope !== 'all' && searched && total" :page="page" :page-count="pageCount" @update:page="navigate(scope, $event)" />
      <EmptyState v-if="searched && !total" title="没有匹配的内容" description="换个关键词或搜索范围试试" />
      <EmptyState v-else-if="!searched" title="开始搜索" icon="search" description="输入关键词查找文章、分类、标签与专栏" />
    </template>
  </div>
</template>
