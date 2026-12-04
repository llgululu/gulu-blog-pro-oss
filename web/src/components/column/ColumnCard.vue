<script setup lang="ts">
import { ref } from 'vue'
import type { ColumnPublic } from '@/types/column'
withDefaults(defineProps<{ column: ColumnPublic; layout?: 'grid' | 'list' }>(), { layout: 'grid' })
const broken = ref(false)
</script>

<template>
  <RouterLink
    :to="`/columns/${column.slug}`"
    target="_blank"
    rel="noopener noreferrer"
    class="card card-hover overflow-hidden flex group"
    :class="layout === 'list' ? 'flex-col sm:flex-row' : 'flex-col'"
  >
    <div
      class="overflow-hidden shrink-0"
      :class="layout === 'list' ? 'aspect-[16/10] sm:w-64' : 'aspect-video'"
      style="background: var(--bg-tertiary)"
    >
      <img
        v-if="column.cover && !broken"
        :src="column.cover"
        alt=""
        loading="lazy"
        decoding="async"
        class="w-full h-full object-cover"
        @error="broken = true"
      />
      <div v-else class="h-full flex items-center justify-center relative overflow-hidden">
        <span class="absolute inset-0 opacity-10" style="background: var(--display-grad)" />
        <span aria-hidden="true" class="font-display text-3xl opacity-20">
          {{ column.kind === 'tutorial' ? '循序而进' : '聚而成篇' }}
        </span>
      </div>
    </div>

    <div class="p-5 flex flex-col flex-1 min-w-0">
      <div class="flex flex-wrap gap-2 items-center">
        <span v-if="column.is_top" class="tag-chip" style="background: var(--accent); color: var(--on-accent)">置顶</span>
        <span class="tag-chip">{{ column.kind === 'tutorial' ? '系列教程' : '主题合集' }}</span>
        <span v-if="column.kind === 'tutorial'" class="text-xs" style="color: var(--text-secondary)">
          {{ column.progress === 'completed' ? '已完结' : '连载中' }}
        </span>
      </div>
      <h2 class="font-display text-xl mt-4 break-words group-hover:text-[var(--accent)]">{{ column.name }}</h2>
      <p class="text-sm mt-2 line-clamp-3 flex-1" style="color: var(--text-secondary)">
        {{ column.summary?.trim() || '打开目录，开始阅读。' }}
      </p>
      <div class="flex justify-between items-center text-sm mt-5 pt-4 border-t">
        <span style="color: var(--text-secondary)">{{ column.article_count }} 篇文章</span>
        <span style="color: var(--accent)">查看目录 →</span>
      </div>
    </div>
  </RouterLink>
</template>
