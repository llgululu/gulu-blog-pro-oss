<script setup lang="ts">
import { ref } from 'vue'
import type { ColumnDirectory, ColumnPublic } from '@/types/column'
import { articleColumnLocation } from '@/utils/column-context'
import Pagination from '@/components/common/Pagination.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import AppIcon from '@/components/common/AppIcon.vue'
const props = defineProps<{
  column: ColumnPublic
  directory: ColumnDirectory | null
  currentArticleId?: string
  loading?: boolean
  error?: string
  collapsible?: boolean
  defaultExpanded?: boolean
  newTab?: boolean
  variant?: 'overview' | 'reading'
}>()
const emit = defineEmits<{ page: [page: number]; retry: [] }>()
const expanded = ref(!props.collapsible || !!props.defaultExpanded)
</script>

<template>
  <component
    :is="collapsible ? 'details' : 'section'"
    class="column-contents"
    :class="variant === 'reading' ? 'column-contents--reading' : 'card p-4 sm:p-5'"
    :open="collapsible ? expanded : undefined"
    @toggle="expanded = ($event.target as HTMLDetailsElement).open"
  >
    <summary v-if="collapsible" class="column-summary">
      <span class="min-w-0">
        <span class="kicker block">专栏目录</span>
        <span class="column-name block mt-2 text-sm font-medium break-words" :title="column.name">{{ column.name }}</span>
        <span class="column-count block">{{ directory?.total ?? column.article_count }} 篇文章</span>
      </span>
      <AppIcon name="arrow-down" :size="16" class="column-summary-arrow" />
    </summary>
    <div v-else-if="variant === 'reading'" class="column-heading">
      <h2 class="kicker">专栏目录</h2>
      <RouterLink :to="`/columns/${column.slug}`" class="column-title" :title="column.name">
        <span class="column-name min-w-0">{{ column.name }}</span>
        <AppIcon name="arrow-right" :size="15" class="shrink-0 mt-1" />
      </RouterLink>
      <p class="column-count">{{ directory?.total ?? column.article_count }} 篇文章</p>
    </div>
    <h2 v-else class="font-display text-xl">文章目录</h2>

    <div :class="variant === 'reading' ? 'column-body' : 'mt-5'">
      <RouterLink v-if="collapsible" :to="`/columns/${column.slug}`" class="column-intro">查看专栏介绍 <span aria-hidden="true">→</span></RouterLink>
      <div class="min-h-20" :aria-busy="loading || undefined">
        <LoadingSpinner v-if="loading" />
        <div v-else-if="error" role="alert" class="text-sm py-3">
          <p>{{ error }}</p>
          <button type="button" class="btn btn-ghost mt-2" @click="emit('retry')">重试目录</button>
        </div>
        <p v-else-if="!directory?.total" class="text-sm py-8 text-center" style="color:var(--text-secondary)">还没有公开文章，稍后再来看看。</p>
        <ol v-else :class="variant === 'reading' ? 'chapter-list' : 'divide-y'">
          <li v-for="entry in directory.list" :key="entry.id">
            <RouterLink
              :to="articleColumnLocation(entry.slug, column.slug)"
              :target="newTab ? '_blank' : undefined"
              :rel="newTab ? 'noopener noreferrer' : undefined"
              :title="entry.title"
              class="chapter-link"
              :class="{ 'chapter-link--current': entry.id === currentArticleId }"
              :aria-current="entry.id === currentArticleId ? 'step' : undefined"
            >
              <span v-if="column.kind === 'tutorial'" class="chapter-number">
                <template v-if="variant === 'reading'"><span class="sr-only">第 </span>{{ String(entry.position).padStart(2, '0') }}<span class="sr-only"> 章</span></template>
                <template v-else>第 {{ entry.position }} 章</template>
              </span>
              <span class="chapter-title">
                {{ entry.title }}
                <span v-if="entry.id === currentArticleId" class="sr-only">（正在阅读）</span>
              </span>
              <span v-if="entry.is_encrypted" class="chapter-lock"><AppIcon name="lock" :size="13" /><span class="sr-only">需要密码</span></span>
            </RouterLink>
          </li>
        </ol>
      </div>
      <Pagination
        v-if="directory && !error"
        :page="directory.page"
        :page-count="Math.max(1, Math.ceil(directory.total / directory.page_size))"
        :compact="variant === 'reading'"
        @update:page="emit('page', $event)"
      />
    </div>
  </component>
</template>

<style scoped>
.column-name {
  overflow-wrap: anywhere;
}
.column-contents--reading {
  padding: 4px 8px 4px 0;
}
.column-heading {
  padding: 0 12px 18px;
  border-bottom: 1px solid var(--border);
}
.column-title {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-top: 10px;
  color: var(--text-primary);
  font-size: 15px;
  font-weight: 600;
  line-height: 1.6;
  overflow-wrap: anywhere;
}
.column-count {
  margin-top: 8px;
  color: var(--text-secondary);
  font-size: 12px;
  font-weight: 400;
}
.column-contents--reading .column-name,
.column-contents--reading .chapter-title {
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  overflow: hidden;
}
.column-body {
  padding-top: 12px;
}
.column-summary {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 12px;
  border-radius: var(--radius-md);
  cursor: pointer;
  list-style: none;
}
.column-summary::-webkit-details-marker {
  display: none;
}
.column-summary-arrow {
  flex-shrink: 0;
  color: var(--text-secondary);
  transition: transform var(--transition-fast);
}
[open] > .column-summary .column-summary-arrow {
  transform: rotate(180deg);
}
.column-intro {
  display: inline-flex;
  gap: 8px;
  margin: 0 12px 12px;
  font-size: 12px;
  color: var(--text-secondary);
}
.chapter-list {
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.chapter-link {
  position: relative;
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 16px 8px;
  border-radius: var(--radius-md);
  color: var(--text-secondary);
  transition: color var(--transition-fast), background-color var(--transition-fast);
}
.column-contents--reading .chapter-link {
  padding: 11px 12px;
  gap: 10px;
}
.chapter-number {
  flex-shrink: 0;
  min-width: 2ch;
  font-family: var(--font-mono);
  font-size: 12px;
  line-height: 22px;
  font-variant-numeric: tabular-nums;
}
.chapter-title {
  flex: 1;
  min-width: 0;
  font-size: 14px;
  line-height: 22px;
  overflow-wrap: anywhere;
}
.chapter-lock {
  flex-shrink: 0;
  margin-top: 4px;
  color: var(--text-secondary);
}
.chapter-link:hover,
.column-summary:hover {
  background: var(--bg-secondary);
  color: var(--text-primary);
}
.chapter-link:active {
  background: var(--bg-tertiary);
}
.chapter-link--current,
.chapter-link--current:hover {
  color: var(--accent);
  background: rgba(var(--accent-rgb), 0.08);
}
.chapter-link--current .chapter-title {
  font-weight: 600;
}
.chapter-link--current::before {
  content: '';
  position: absolute;
  left: 0;
  top: 12px;
  bottom: 12px;
  width: 3px;
  border-radius: var(--radius-full);
  background: var(--accent);
}
.column-title:hover,
.column-intro:hover {
  color: var(--accent);
}
.chapter-link:focus-visible,
.column-title:focus-visible,
.column-intro:focus-visible,
.column-summary:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: -2px;
}
@media (any-pointer: coarse) {
  .column-intro {
    min-height: 44px;
    display: inline-flex;
    align-items: center;
    padding-inline: 8px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .chapter-link,
  .column-summary-arrow {
    transition: none;
  }
}
</style>
