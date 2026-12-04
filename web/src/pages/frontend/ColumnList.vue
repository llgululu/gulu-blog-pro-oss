<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getColumns } from '@/api/column'
import type { ColumnKind } from '@/types/column'
import { useSeo } from '@/composables/useSeo'
import { useInfiniteList } from '@/composables/useInfiniteList'
import PageHero from '@/components/common/PageHero.vue'
import ColumnCard from '@/components/column/ColumnCard.vue'
import ListLayoutToggle from '@/components/common/ListLayoutToggle.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import VirtualGrid from '@/components/common/VirtualGrid.vue'
import InfiniteListFooter from '@/components/common/InfiniteListFooter.vue'

const route = useRoute(), router = useRouter()
const kind = computed<ColumnKind | ''>(() => route.query.kind === 'tutorial' || route.query.kind === 'collection' ? route.query.kind : '')
const layout = ref<'grid' | 'list'>('grid')
const { items: rows, total, loading, error, hasMore, loadMore } = useInfiniteList(
  kind,
  (page, pageSize, signal) => getColumns({ page, page_size: pageSize, kind: kind.value }, signal),
)
useSeo({ title: '专栏', description: '按顺序阅读系列教程，或从主题合集中发现感兴趣的文章。' })

function changeKind(event: Event) {
  const value = (event.target as HTMLSelectElement).value
  void router.replace({ query: { ...route.query, kind: value || undefined, page: undefined } })
}
</script>

<template>
  <div>
    <PageHero kicker="Collections" title="专栏">
      <p v-if="rows.length || (!loading && !error)" class="meta-mono mt-2">{{ total }} 个专栏</p>
    </PageHero>
    <div class="max-w-6xl mx-auto px-4 sm:px-6 py-8">
      <div class="card p-4 mb-8 flex flex-wrap items-center gap-4">
        <div class="flex items-center gap-2">
          <label for="public-column-kind" class="meta-mono">类型</label>
          <select id="public-column-kind" :value="kind" class="input w-auto py-1.5 text-sm" @change="changeKind">
            <option value="">全部专栏</option>
            <option value="tutorial">系列教程</option>
            <option value="collection">主题合集</option>
          </select>
        </div>
        <div class="flex-1" />
        <ListLayoutToggle v-model="layout" />
      </div>
      <div class="min-h-52">
        <LoadingSpinner v-if="loading && !rows.length" />
        <div v-else-if="!error && !rows.length" class="card p-12 text-center">
          <h2 class="font-display text-xl">还没有公开的专栏</h2>
          <p class="text-sm mt-3" style="color: var(--text-secondary)">可以先去看看最新文章。</p>
          <RouterLink to="/articles" class="btn btn-ghost mt-5">浏览文章</RouterLink>
        </div>
        <VirtualGrid v-if="rows.length" :items="rows" :total="total" :layout="layout" :gap="layout === 'grid' ? 20 : 16" :estimated-row-height="layout === 'grid' ? 440 : 280">
          <template #default="{ item }"><ColumnCard :column="item" :layout="layout" /></template>
        </VirtualGrid>
        <InfiniteListFooter v-if="rows.length || error" :loading="loading" :error="error" :has-more="hasMore"
          :count="rows.length" :total="total" @load="loadMore" />
      </div>
    </div>
  </div>
</template>
