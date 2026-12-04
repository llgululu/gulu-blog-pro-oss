<script setup lang="ts">
import type { ColumnNavigation } from '@/types/column'
import { articleColumnLocation } from '@/utils/column-context'
import AppIcon from '@/components/common/AppIcon.vue'
defineProps<{ navigation: ColumnNavigation }>()
</script>

<template>
  <nav aria-label="专栏阅读导航" class="reader-nav my-10">
    <div class="reader-header">
      <div class="min-w-0 flex-1">
        <p class="kicker mb-2">专栏阅读</p>
        <RouterLink
          :to="`/columns/${navigation.column.slug}`"
          :title="navigation.column.name"
          class="reader-column reader-title"
        >{{ navigation.column.name }}</RouterLink>
      </div>
      <div class="reader-meta">
        <span class="tabular-nums">{{ navigation.position }} / {{ navigation.total }} 篇</span>
      </div>
    </div>

    <div class="reader-links reader-links--paired">
      <RouterLink
        v-if="navigation.prev_article"
        :to="articleColumnLocation(navigation.prev_article.slug, navigation.column.slug)"
        :title="navigation.prev_article.title"
        class="reader-link"
      >
        <span class="reader-direction">
          <AppIcon name="arrow-left" :size="16" />
          {{ navigation.column.kind === 'tutorial' ? '上一章' : '上一篇' }}
        </span>
        <span class="reader-article-title reader-title">{{ navigation.prev_article.title }}</span>
      </RouterLink>
      <div v-else class="reader-link reader-link--disabled" aria-disabled="true">
        <span class="reader-direction">
          <AppIcon name="arrow-left" :size="16" />
          {{ navigation.column.kind === 'tutorial' ? '上一章' : '上一篇' }}
        </span>
        <span class="reader-article-title reader-title">已是第一篇</span>
      </div>

      <RouterLink
        v-if="navigation.next_article"
        :to="articleColumnLocation(navigation.next_article.slug, navigation.column.slug)"
        :title="navigation.next_article.title"
        class="reader-link reader-link--next"
      >
        <span class="reader-direction">
          {{ navigation.column.kind === 'tutorial' ? '下一章' : '下一篇' }}
          <AppIcon name="arrow-right" :size="16" />
        </span>
        <span class="reader-article-title reader-title">{{ navigation.next_article.title }}</span>
      </RouterLink>
      <div v-else class="reader-link reader-link--next reader-link--disabled" aria-disabled="true">
        <span class="reader-direction">
          {{ navigation.column.kind === 'tutorial' ? '下一章' : '下一篇' }}
          <AppIcon name="arrow-right" :size="16" />
        </span>
        <span class="reader-article-title reader-title">已是最后一篇</span>
      </div>
    </div>
  </nav>
</template>

<style scoped>
.reader-nav {
  container: reader-navigation / inline-size;
  min-width: 0;
  padding-top: 24px;
  border-top: 1px solid var(--border);
}
.reader-header {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 20px;
}
.reader-header > :first-child {
  flex: 1 1 10rem;
}
.reader-column {
  color: var(--text-primary);
  font-size: 14px;
  font-weight: 600;
  line-height: 22px;
}
.reader-meta {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
  flex-shrink: 0;
  color: var(--text-secondary);
  font-size: 12px;
  line-height: 20px;
  white-space: nowrap;
}
.reader-links {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 12px;
  margin-top: 16px;
}
.reader-link {
  display: block;
  min-width: 0;
  padding: 18px 20px;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  background: var(--bg-secondary);
  color: var(--text-primary);
  cursor: pointer;
  transition: border-color var(--transition-fast), background-color var(--transition-fast);
}
.reader-direction {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--text-secondary);
  font-size: 12px;
  line-height: 20px;
  white-space: nowrap;
}
.reader-link--next {
  text-align: right;
}
.reader-link--next .reader-direction {
  justify-content: flex-end;
}
.reader-article-title {
  display: block;
  min-height: 44px;
  margin-top: 10px;
  font-size: 14px;
  font-weight: 500;
  line-height: 22px;
}
.reader-title {
  overflow-wrap: anywhere;
}
.reader-nav .reader-title {
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  overflow: hidden;
}
.reader-link:not(.reader-link--disabled):hover {
  border-color: var(--accent);
  background: rgba(var(--accent-rgb), 0.06);
}
.reader-link:not(.reader-link--disabled):active {
  background: rgba(var(--accent-rgb), 0.12);
}
.reader-link:not(.reader-link--disabled):hover .reader-direction,
.reader-column:hover {
  color: var(--accent);
}
.reader-link:focus-visible,
.reader-column:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 3px;
}
.reader-link--disabled {
  color: var(--text-secondary);
  cursor: default;
  opacity: 0.65;
}
@container reader-navigation (min-width: 28rem) {
  .reader-links--paired {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 16px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .reader-link {
    transition: none;
  }
}
</style>
