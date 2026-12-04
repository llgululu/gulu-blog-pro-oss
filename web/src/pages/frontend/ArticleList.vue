<script setup lang="ts">
import AppIcon from '@/components/common/AppIcon.vue'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getArticles } from '@/api/article'
import { getCategories } from '@/api/category'
import { getTags } from '@/api/tag'
import { useSeo } from '@/composables/useSeo'
import PageHero from '@/components/common/PageHero.vue'
import ListLayoutToggle from '@/components/common/ListLayoutToggle.vue'
import type { ArticleListItem, ArticleListQuery } from '@/types/article'
import type { Category } from '@/types/category'
import type { Tag } from '@/types/tag'
import ArticleCard from '@/components/common/ArticleCard.vue'
import ArticleCardSkeleton from '@/components/common/ArticleCardSkeleton.vue'
import Pagination from '@/components/common/Pagination.vue'
import EmptyState from '@/components/common/EmptyState.vue'

const route = useRoute()
const router = useRouter()

useSeo({ title: '文章', description: '浏览全部技术文章归档，按分类、标签与热度筛选。' })

const articles = ref<ArticleListItem[]>([])
const categories = ref<Category[]>([])
const tags = ref<Tag[]>([])
const loading = ref(true)
const total = ref(0)
const layout = ref<'grid' | 'list'>('grid')

const sorts: { value: NonNullable<ArticleListQuery['sort']>; label: string }[] = [
  { value: 'newest', label: '最新' },
  { value: 'oldest', label: '最早' },
  { value: 'popular', label: '最热' },
]

const filters = reactive<Required<Pick<ArticleListQuery, 'page' | 'category' | 'tag' | 'sort' | 'keyword'>>>({
  page: 1,
  category: '',
  tag: '',
  sort: 'newest',
  keyword: '',
})

const pageSize = 12
const pageCount = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

function syncFromRoute() {
  filters.category = (route.query.category as string) || ''
  filters.tag = (route.query.tag as string) || ''
  filters.keyword = (route.query.q as string) || ''
  filters.sort = ((route.query.sort as ArticleListQuery['sort']) || 'newest') as NonNullable<ArticleListQuery['sort']>
  filters.page = Number(route.query.page) || 1
}

async function load() {
  loading.value = true
  try {
    const data = await getArticles({
      page: filters.page,
      page_size: pageSize,
      category: filters.category || undefined,
      tag: filters.tag || undefined,
      keyword: filters.keyword || undefined,
      sort: filters.sort,
    })
    articles.value = data.list
    total.value = data.total
  } finally {
    loading.value = false
  }
}

function applyQuery(patch: Partial<typeof filters>) {
  const next = { ...filters, ...patch }
  if (!('page' in patch)) next.page = 1
  router.push({
    path: '/articles',
    query: {
      category: next.category || undefined,
      tag: next.tag || undefined,
      q: next.keyword || undefined,
      sort: next.sort !== 'newest' ? next.sort : undefined,
      page: next.page > 1 ? next.page : undefined,
    },
  })
}

watch(() => route.query, () => {
  syncFromRoute()
  load()
})

onMounted(async () => {
  syncFromRoute()
  const [c, t] = await Promise.all([getCategories(), getTags()])
  categories.value = c
  tags.value = t
  load()
})
</script>

<template>
  <div>
    <PageHero kicker="Archive" title="全部文章">
      <p class="meta-mono mt-2">{{ total }} 篇文章</p>
    </PageHero>

    <div class="max-w-6xl mx-auto px-4 sm:px-6 py-8">

    <!-- filter bar -->
    <div class="card p-4 mb-8 flex flex-wrap items-center gap-4">
      <!-- category -->
      <div class="flex items-center gap-2">
        <span class="meta-mono">分类</span>
        <select
          class="input w-auto py-1.5 text-sm"
          :value="filters.category"
          @change="applyQuery({ category: ($event.target as HTMLSelectElement).value })"
        >
          <option value="">全部</option>
          <option v-for="c in categories" :key="c.id" :value="c.id">{{ c.name }}</option>
        </select>
      </div>

      <!-- sort -->
      <div class="flex items-center gap-1">
        <span class="meta-mono mr-1">排序</span>
        <button
          v-for="s in sorts"
          :key="s.value"
          class="px-3 py-1.5 rounded-md text-sm transition"
          :style="{
            background: filters.sort === s.value ? 'var(--accent)' : 'transparent',
            color: filters.sort === s.value ? 'var(--on-accent)' : 'var(--text-secondary)',
          }"
          @click="applyQuery({ sort: s.value })"
        >
          {{ s.label }}
        </button>
      </div>

      <div class="flex-1" />

      <!-- view toggle -->
      <ListLayoutToggle v-model="layout" />
    </div>

    <!-- active tag filter chip -->
    <div v-if="filters.tag" class="mb-4 flex items-center gap-2">
      <span class="meta-mono">标签筛选</span>
      <button class="tag-chip inline-flex items-center gap-1" aria-label="清除标签筛选" title="清除标签筛选" @click="applyQuery({ tag: '' })">
        #{{ tags.find((t) => t.id === filters.tag)?.name || filters.tag }} <AppIcon name="close" :size="14" />
      </button>
    </div>

    <!-- list -->
    <div
      :class="layout === 'grid' ? 'grid sm:grid-cols-2 lg:grid-cols-3 gap-5' : 'flex flex-col gap-4'"
    >
      <template v-if="loading">
        <ArticleCardSkeleton v-for="i in 6" :key="i" :layout="layout" />
      </template>
      <ArticleCard
        v-for="(a, i) in articles"
        v-else
        :key="a.id"
        :article="a"
        new-tab
        :layout="layout"
        :index="i"
      />
    </div>

    <EmptyState v-if="!loading && !articles.length" title="没有找到文章" description="试试调整筛选条件" />

    <Pagination
      :page="filters.page"
      :page-count="pageCount"
      @update:page="applyQuery({ page: $event })"
    />
  </div>
  </div>
</template>
