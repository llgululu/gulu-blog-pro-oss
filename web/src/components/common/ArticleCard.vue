<script setup lang="ts">
import AppIcon from '@/components/common/AppIcon.vue'
import { RouterLink } from 'vue-router'
import type { ArticleListItem } from '@/types/article'
import { compactNumber, formatDate } from '@/utils/format'
import ImageWithLazy from './ImageWithLazy.vue'

withDefaults(
  defineProps<{ article: ArticleListItem; layout?: 'grid' | 'list'; index?: number; newTab?: boolean }>(),
  { layout: 'grid', index: 0 },
)

// 列表内按序号交错进场；总延迟封顶避免长列表末尾等待
function revealDelay(index: number): number {
  return Math.min(index * 70, 490)
}
</script>

<template>
  <RouterLink
    :to="`/article/${article.slug}`"
    :target="newTab ? '_blank' : undefined"
    :rel="newTab ? 'noopener noreferrer' : undefined"
    v-reveal="revealDelay(index)"
    class="blog-article-card card card-hover group block overflow-hidden"
    :class="layout === 'list' ? 'sm:flex sm:items-stretch' : ''"
  >
    <!-- cover -->
    <div
      class="relative shrink-0 overflow-hidden aspect-video"
      :class="layout === 'list' ? 'sm:aspect-auto sm:w-64 sm:min-h-40 sm:self-stretch' : ''"
    >
      <ImageWithLazy
        v-if="article.cover"
        :src="article.cover"
        :alt="article.title"
        ratio="auto"
        class="article-card-cover-media"
        :rounded="false"
      />
      <div
        v-else
        class="article-card-cover-media flex items-center justify-center"
        style="background: var(--bg-tertiary)"
      >
        <span class="font-display text-3xl opacity-30 text-grad">{{ article.title.slice(0, 1) }}</span>
      </div>
      <span
        v-if="article.is_top"
        class="absolute top-3 left-3 tag-chip"
        style="background: var(--accent); color: var(--on-accent)"
      >
        置顶
      </span>
      <span
        v-if="article.is_encrypted"
        class="absolute top-3 right-3 text-sm opacity-60"
        title="加密文章"
      ><AppIcon name="lock" /><span class="sr-only">加密文章</span></span>
    </div>

    <!-- body -->
    <div class="p-5 flex flex-col gap-2 flex-1 min-w-0">
      <div class="flex items-center gap-3">
        <span v-if="article.category" class="kicker">{{ article.category.name }}</span>
        <span class="meta-mono">{{ formatDate(article.created_at) }}</span>
      </div>

      <h3
        class="font-display text-xl leading-snug truncate-2 transition-colors group-hover:text-[var(--accent)]"
        style="color: var(--text-primary)"
      >
        {{ article.title }}
      </h3>

      <p class="text-sm truncate-2" style="color: var(--text-secondary)">
        {{ article.summary }}
      </p>

      <div class="flex items-center justify-between mt-auto pt-3">
        <div class="flex gap-1.5 flex-wrap min-w-0">
          <span v-for="t in article.tags.slice(0, 3)" :key="t.id" class="tag-chip">#{{ t.name }}</span>
        </div>
        <div class="flex items-center gap-3 shrink-0 meta-mono">
          <span class="inline-flex items-center gap-1" title="阅读"><AppIcon name="eye" /><span class="sr-only">阅读：</span>{{ compactNumber(article.view_count) }}</span>
          <span class="inline-flex items-center gap-1" title="点赞"><AppIcon name="heart" /><span class="sr-only">点赞：</span>{{ compactNumber(article.like_count) }}</span>
        </div>
      </div>
    </div>
  </RouterLink>
</template>

<style scoped>
/* The cover region owns its dimensions; media fills it without setting row height. */
.article-card-cover-media {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
}

.truncate-2 {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

/* 悬停光晕：在 card-hover 的上浮基础上叠加主题色柔光 */
.blog-article-card {
  position: relative;
  transition: transform var(--transition-normal), box-shadow var(--transition-normal),
    border-color var(--transition-normal);
}
.blog-article-card:hover {
  box-shadow:
    0 4px 14px rgba(var(--accent-rgb), 0.14),
    0 12px 34px rgba(0, 0, 0, 0.16);
}
.blog-article-card::after {
  content: '';
  position: absolute;
  inset: 0;
  border-radius: inherit;
  pointer-events: none;
  opacity: 0;
  transition: opacity var(--transition-normal);
  box-shadow: inset 0 0 0 1px rgba(var(--accent-rgb), 0.35);
}
.blog-article-card:hover::after {
  opacity: 1;
}
</style>
