<script setup lang="ts">
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { deleteArticle, getAdminArticles, updateArticleStatus, toggleArticleHidden } from '@/api/article'
import { getAllAdminCategories } from '@/api/category'
import { getAllAdminTags } from '@/api/tag'
import { useTitle } from '@/composables/useTitle'
import { useToast } from '@/composables/useToast'
import { useConfirm } from '@/composables/useConfirm'
import { compactNumber, formatDate } from '@/utils/format'
import type { AdminArticleListItem, ArticleStatus } from '@/types/article'
import type { Category } from '@/types/category'
import type { Tag } from '@/types/tag'
import Pagination from '@/components/common/Pagination.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

const { setTitle } = useTitle()
const toast = useToast()
const { confirm } = useConfirm()

const list = ref<AdminArticleListItem[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const status = ref<ArticleStatus | 'all'>('all')
const keyword = ref('')
const appliedKeyword = ref('')
const category = ref('')
const tag = ref('')
const categories = ref<Category[]>([])
const tags = ref<Tag[]>([])
const optionsLoading = ref(true)
const categoryError = ref('')
const tagError = ref('')
const loadError = ref('')
const searchInput = ref<HTMLInputElement | null>(null)
let loadSequence = 0
let optionsSequence = 0
const loading = ref(true)
const pinning = ref(false)

const pageCount = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))
const hasFilters = computed(() => status.value !== 'all' || !!category.value || !!tag.value || !!appliedKeyword.value)
const optionsError = computed(() => [categoryError.value, tagError.value].filter(Boolean).join('；'))

const statusOptions: { value: ArticleStatus | 'all'; label: string }[] = [
  { value: 'all', label: '全部状态' },
  { value: 'published', label: '已发布' },
  { value: 'draft', label: '草稿' },
]

async function load() {
  const request = ++loadSequence
  loading.value = true
  loadError.value = ''
  try {
    const data = await getAdminArticles({
      page: page.value,
      page_size: pageSize,
      status: status.value,
      keyword: appliedKeyword.value || undefined,
      category: category.value || undefined,
      tag: tag.value || undefined,
    })
    if (request !== loadSequence) return
    const lastPage = Math.max(1, Math.ceil(data.total / pageSize))
    if (page.value > lastPage) {
      page.value = lastPage
      void load()
      return
    }
    list.value = data.list
    total.value = data.total
  } catch (error) {
    if (request === loadSequence) loadError.value = (error as Error).message || '文章加载失败，请重试'
  } finally {
    if (request === loadSequence) loading.value = false
  }
}

async function loadOptions() {
  const request = ++optionsSequence
  optionsLoading.value = true
  categoryError.value = ''
  tagError.value = ''
  const [categoryResult, tagResult] = await Promise.allSettled([getAllAdminCategories(), getAllAdminTags()])
  if (request !== optionsSequence) return
  if (categoryResult.status === 'fulfilled') categories.value = categoryResult.value
  else categoryError.value = `分类加载失败：${(categoryResult.reason as Error).message || '请重试'}`
  if (tagResult.status === 'fulfilled') tags.value = tagResult.value
  else tagError.value = `标签加载失败：${(tagResult.reason as Error).message || '请重试'}`
  optionsLoading.value = false
}

function applyFilters() {
  page.value = 1
  void load()
}

function search() {
  appliedKeyword.value = keyword.value.trim()
  applyFilters()
}

function onSearchKeydown(event: KeyboardEvent) {
  if (event.key === 'Enter' && !event.isComposing) {
    event.preventDefault()
    search()
  }
}

function clearSearch() {
  keyword.value = ''
  search()
  searchInput.value?.focus()
}

function resetFilters() {
  keyword.value = ''
  appliedKeyword.value = ''
  category.value = ''
  tag.value = ''
  status.value = 'all'
  applyFilters()
}

function goPage(p: number) {
  page.value = p
  load()
}

async function togglePublish(a: AdminArticleListItem) {
  const next: ArticleStatus = a.status === 'published' ? 'draft' : 'published'
  try {
    await updateArticleStatus(a.id, { status: next })
    await load()
    toast.success(next === 'published' ? '已发布' : '已转为草稿')
  } catch (e) {
    toast.error((e as Error).message)
  }
}

async function toggleTop(a: AdminArticleListItem, moveToTop = false) {
  if (pinning.value) return
  const nextTop = moveToTop || !a.is_top
  pinning.value = true
  try {
    await updateArticleStatus(a.id, { status: a.status, is_top: nextTop, move_to_top: moveToTop })
    if (nextTop) page.value = 1
    await load()
    toast.success(moveToTop ? '已移到最前' : nextTop ? '已置顶' : '已取消置顶')
  } catch (e) {
    toast.error((e as Error).message)
  } finally {
    pinning.value = false
  }
}

async function toggleHidden(a: AdminArticleListItem) {
  const nextHidden = !a.hidden
  try {
    await toggleArticleHidden(a.id, nextHidden)
    await load()
    toast.success(nextHidden ? '已隐藏' : '已取消隐藏')
  } catch (e) {
    toast.error((e as Error).message)
  }
}

async function remove(a: AdminArticleListItem) {
  const ok = await confirm({ title: '删除文章', message: `确定删除《${a.title}》？此操作可在后端恢复。`, danger: true, confirmText: '删除' })
  if (!ok) return
  try {
    await deleteArticle(a.id)
    toast.success('已删除')
    load()
  } catch (e) {
    toast.error((e as Error).message)
  }
}

onMounted(() => {
  setTitle('文章管理')
  void load()
  void loadOptions()
})

onUnmounted(() => {
  loadSequence += 1
  optionsSequence += 1
})
</script>

<template>
  <div class="flex flex-col gap-5">
    <!-- filters -->
    <AdminToolbar label="文章筛选与操作">
      <div class="flex flex-wrap items-end gap-3 w-full">
        <div class="flex-1 min-w-32">
          <label for="article-status-filter" class="sr-only">状态</label>
          <select id="article-status-filter" v-model="status" class="input text-sm" @change="applyFilters">
            <option v-for="item in statusOptions" :key="item.value" :value="item.value">{{ item.label }}</option>
          </select>
        </div>
        <div class="flex-1 min-w-32">
          <label for="article-category-filter" class="sr-only">分类</label>
          <select id="article-category-filter" v-model="category" class="input text-sm" :disabled="optionsLoading || !!categoryError" @change="applyFilters">
            <option value="">{{ optionsLoading ? '正在加载分类…' : categoryError ? '分类加载失败' : '全部分类' }}</option>
            <option v-for="item in categories" :key="item.id" :value="item.id">{{ item.name }}</option>
          </select>
        </div>
        <div class="flex-1 min-w-32">
          <label for="article-tag-filter" class="sr-only">标签</label>
          <select id="article-tag-filter" v-model="tag" class="input text-sm" :disabled="optionsLoading || !!tagError" @change="applyFilters">
            <option value="">{{ optionsLoading ? '正在加载标签…' : tagError ? '标签加载失败' : '全部标签' }}</option>
            <option v-for="item in tags" :key="item.id" :value="item.id">{{ item.name }}</option>
          </select>
        </div>
        <div class="flex-[2] min-w-44">
          <label for="article-keyword-filter" class="sr-only">名称搜索</label>
          <div class="relative">
            <input id="article-keyword-filter" ref="searchInput" v-model="keyword" type="search" class="input text-sm pr-10 article-search" placeholder="搜索标题或 Slug…" autocomplete="off" @keydown="onSearchKeydown" />
            <button v-if="keyword" type="button" class="absolute right-1 top-1/2 -translate-y-1/2 w-8 h-8 rounded text-[var(--text-secondary)] hover:text-[var(--accent)]" aria-label="清空名称搜索" title="清空名称搜索" @click="clearSearch"><AppIcon name="close" class="mx-auto" /></button>
          </div>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <button type="button" class="btn btn-primary" @click="search">搜索</button>
          <button type="button" class="btn btn-ghost" :disabled="!hasFilters && !keyword" @click="resetFilters">重置筛选</button>
        </div>
      </div>
      <template #actions>
        <RouterLink to="/admin/articles/new" class="btn btn-primary">+ 新建文章</RouterLink>
      </template>
      <template v-if="optionsError" #footer>
        <div class="flex flex-wrap items-center gap-2 text-sm" role="alert">
          <span>{{ optionsError }}</span>
          <button type="button" class="btn btn-ghost text-xs" :disabled="optionsLoading" @click="loadOptions">重新加载筛选项</button>
        </div>
      </template>
    </AdminToolbar>

    <!-- table -->
    <div class="card overflow-hidden" :aria-busy="loading">
      <div class="flex flex-wrap items-center justify-between gap-2 px-4 py-3 border-b" style="border-color: var(--border)">
        <h2 class="text-sm font-medium">{{ hasFilters ? '筛选结果' : '文章列表' }}</h2>
        <span class="meta-mono" role="status">{{ loading ? '正在加载…' : loadError ? '加载失败' : `共 ${total} 篇文章` }}</span>
      </div>
      <LoadingSpinner v-if="loading" />
      <div v-else-if="loadError" class="p-6 text-center" role="alert">
        <p class="text-sm">{{ loadError }}</p>
        <button type="button" class="btn btn-ghost mt-3" @click="load">重新加载文章</button>
      </div>
      <EmptyState v-else-if="!list.length" :title="hasFilters ? '没有符合条件的文章' : '还没有文章'" :description="hasFilters ? '调整分类、标签或名称搜索后再试。' : ''">
        <button v-if="hasFilters" type="button" class="btn btn-ghost mt-4" @click="resetFilters">重置筛选</button>
        <RouterLink v-else to="/admin/articles/new" class="btn btn-primary mt-4">写第一篇</RouterLink>
      </EmptyState>
      <div v-else class="overflow-x-auto" role="region" aria-label="文章管理表格，可横向滚动查看完整信息" tabindex="0">
        <table class="admin-content-table w-full min-w-[1568px] table-fixed text-sm">
          <colgroup>
            <col style="width:220px" />
            <col style="width:220px" />
            <col style="width:100px" />
            <col style="width:160px" />
            <col style="width:100px" />
            <col style="width:100px" />
            <col style="width:100px" />
            <col style="width:112px" />
            <col style="width:112px" />
            <col style="width:244px" />
          </colgroup>
          <thead>
            <tr class="meta-mono text-left" style="background: var(--bg-tertiary)">
              <th scope="col" class="px-4 py-3 font-normal">标题</th>
              <th scope="col" class="px-4 py-3 font-normal">摘要</th>
              <th scope="col" class="px-4 py-3 font-normal">分类</th>
              <th scope="col" class="px-4 py-3 font-normal">标签</th>
              <th scope="col" class="px-4 py-3 font-normal whitespace-nowrap">状态</th>
              <th scope="col" class="px-4 py-3 font-normal whitespace-nowrap">加密状态</th>
              <th scope="col" class="px-4 py-3 font-normal whitespace-nowrap">数据</th>
              <th scope="col" class="px-4 py-3 font-normal whitespace-nowrap">创建日期</th>
              <th scope="col" class="px-4 py-3 font-normal whitespace-nowrap">更新日期</th>
              <th scope="col" class="px-4 py-3 font-normal text-right">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="a in list" :key="a.id" class="border-t" style="border-color: var(--border)">
              <td class="px-4 py-3">
                <div class="flex items-start gap-2 min-w-0">
                  <span v-if="a.is_top" class="tag-chip shrink-0" style="background: var(--accent); color: var(--on-accent)">顶</span>
                  <span v-if="a.hidden" class="tag-chip shrink-0" style="background: rgba(168,85,247,0.15); color: #a855f7">隐</span>
                  <RouterLink :to="`/admin/articles/${a.id}/edit`" class="min-w-0 flex-1 line-clamp-2 break-words [overflow-wrap:anywhere] hover:text-[var(--accent)]" :title="a.title" :style="{ color: a.hidden ? 'var(--text-tertiary)' : 'var(--text-primary)' }">{{ a.title }}</RouterLink>
                </div>
              </td>
              <td class="px-4 py-3">
                <p class="line-clamp-2 break-words [overflow-wrap:anywhere] text-xs leading-5" style="color:var(--text-secondary)" :title="a.summary || undefined">{{ a.summary || '—' }}</p>
              </td>
              <td class="px-4 py-3">
                <span class="block truncate" :title="a.category?.name || '未分类'">{{ a.category?.name || '未分类' }}</span>
              </td>
              <td class="px-4 py-3">
                <div v-if="a.tags?.length" class="space-y-1" :title="a.tags.map(item => item.name).join('、')">
                  <div v-for="(item, index) in a.tags.slice(0, 2)" :key="item.id" class="flex items-center gap-1 min-w-0">
                    <span class="tag-chip block truncate min-w-0" :title="item.name">#{{ item.name }}</span>
                    <span v-if="index === 1 && a.tags.length > 2" class="text-xs shrink-0" style="color:var(--text-secondary)" :aria-label="`另有 ${a.tags.length - 2} 个标签：${a.tags.slice(2).map(tag => tag.name).join('、')}`">+{{ a.tags.length - 2 }}</span>
                  </div>
                </div>
                <span v-else class="meta-mono">无标签</span>
              </td>
              <td class="px-4 py-3">
                <button
                  class="tag-chip whitespace-nowrap"
                  :title="a.status === 'published' ? '转为草稿' : '发布文章'"
                  :style="a.status === 'published'
                    ? 'background:rgba(var(--accent-2-rgb),0.16);color:var(--accent-2)'
                    : 'background:var(--bg-tertiary);color:var(--text-secondary)'"
                  @click="togglePublish(a)"
                >
                  {{ a.status === 'published' ? '已发布' : '草稿' }}
                </button>
              </td>
              <td class="px-4 py-3 whitespace-nowrap">
                <span class="inline-flex items-center gap-1.5 text-xs" :style="{ color: a.is_encrypted ? 'var(--accent)' : 'var(--text-secondary)' }">
                  <svg v-if="a.is_encrypted" class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true"><rect x="5" y="10" width="14" height="11" rx="2" /><path d="M8 10V7a4 4 0 0 1 8 0v3" /></svg>
                  {{ a.is_encrypted ? '已加密' : '未加密' }}
                </span>
              </td>
              <td class="px-4 py-3 meta-mono whitespace-nowrap">
                <div :title="`浏览 ${a.view_count} 次`">浏览 {{ compactNumber(a.view_count) }}</div>
                <div :title="`点赞 ${a.like_count} 次`">点赞 {{ compactNumber(a.like_count) }}</div>
                <div :title="`评论 ${a.comment_count} 条`">评论 {{ compactNumber(a.comment_count) }}</div>
              </td>
              <td class="px-4 py-3 meta-mono whitespace-nowrap"><time :datetime="a.created_at" :title="a.created_at">{{ formatDate(a.created_at) || '—' }}</time></td>
              <td class="px-4 py-3 meta-mono whitespace-nowrap"><time :datetime="a.updated_at" :title="a.updated_at">{{ formatDate(a.updated_at) || '—' }}</time></td>
              <td class="px-4 py-3">
                <div class="flex flex-wrap items-center justify-end gap-x-3 gap-y-2">
                  <button v-if="a.is_top" class="meta-mono hover:text-[var(--accent)] disabled:opacity-50" :disabled="pinning" @click="toggleTop(a, true)">移到最前</button>
                  <button class="meta-mono hover:text-[var(--accent)] disabled:opacity-50" :disabled="pinning" @click="toggleTop(a)">{{ a.is_top ? '取消置顶' : '置顶' }}</button>
                  <button class="meta-mono hover:text-[#a855f7]" :style="{ color: a.hidden ? '#a855f7' : 'var(--text-secondary)' }" @click="toggleHidden(a)">{{ a.hidden ? '取消隐藏' : '隐藏' }}</button>
                  <RouterLink :to="`/admin/articles/${a.id}/edit`" class="meta-mono hover:text-[var(--accent)]">编辑</RouterLink>
                  <button class="meta-mono" style="color: #f87171" @click="remove(a)">删除</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <Pagination v-if="!loadError && total > 0" :page="page" :page-count="pageCount" @update:page="goPage" />
  </div>
</template>

<style scoped>
.admin-content-table td { vertical-align: top; }
.article-search::-webkit-search-cancel-button { display: none; }
button:focus-visible, select:focus-visible, a:focus-visible, [role="region"]:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
</style>
