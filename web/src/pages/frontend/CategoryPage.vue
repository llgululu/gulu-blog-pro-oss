<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { getCategoriesPage } from '@/api/category'
import { useSeo } from '@/composables/useSeo'
import { useInfiniteList } from '@/composables/useInfiniteList'
import PageHero from '@/components/common/PageHero.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import VirtualGrid from '@/components/common/VirtualGrid.vue'
import InfiniteListFooter from '@/components/common/InfiniteListFooter.vue'

const { items: categories, total, loading, error, hasMore, loadMore } = useInfiniteList(
  () => 'categories',
  (page, pageSize, signal) => getCategoriesPage({ page, page_size: pageSize }, signal),
)
useSeo({ title: '分类', description: '按分类浏览全部文章。' })
</script>

<template>
  <div>
    <PageHero kicker="Categories" title="文章分类">
      <p v-if="categories.length || (!loading && !error)" class="meta-mono mt-2">{{ total }} 个分类</p>
    </PageHero>
    <div class="max-w-6xl mx-auto px-4 sm:px-6 py-10">
      <LoadingSpinner v-if="loading && !categories.length" />
      <EmptyState v-else-if="!error && !categories.length" title="还没有分类" />
      <VirtualGrid v-if="categories.length" :items="categories" :total="total" :estimated-row-height="220">
        <template #default="{ item: c, index }">
          <RouterLink :to="{ path: '/articles', query: { category: c.id } }" class="card card-hover p-6 group">
            <span class="font-display text-2xl opacity-30 text-grad">{{ String(index + 1).padStart(2, '0') }}</span>
            <h3 class="font-display text-xl mt-2 break-words group-hover:text-[var(--accent)] transition">{{ c.name }}</h3>
            <p v-if="c.description" class="text-sm mt-2 line-clamp-2" style="color: var(--text-secondary)">{{ c.description }}</p>
            <div class="meta-mono mt-4">{{ c.article_count }} 篇</div>
          </RouterLink>
        </template>
      </VirtualGrid>
      <InfiniteListFooter v-if="categories.length || error" :loading="loading" :error="error" :has-more="hasMore"
        :count="categories.length" :total="total" @load="loadMore" />
    </div>
  </div>
</template>
