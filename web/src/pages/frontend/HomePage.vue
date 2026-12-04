<script setup lang="ts">
import AppIcon from '@/components/common/AppIcon.vue'
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { getArticles } from '@/api/article'
import { useSiteConfigStore } from '@/stores/siteConfig'
import ExternalLinks from '@/components/common/ExternalLinks.vue'
import { useSeo } from '@/composables/useSeo'
import type { ArticleListItem } from '@/types/article'
import ArticleCarousel from '@/components/common/ArticleCarousel.vue'
import ArticleCard from '@/components/common/ArticleCard.vue'
import ArticleCardSkeleton from '@/components/common/ArticleCardSkeleton.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import { compactNumber } from '@/utils/format'

const site = useSiteConfigStore()

useSeo({
  description: () => site.siteDescription,
  jsonLd: () => {
    const base = (site.config?.site_url || '').replace(/\/$/, '')
    return {
      '@context': 'https://schema.org',
      '@type': 'WebSite',
      name: site.siteName,
      ...(base ? { url: base } : {}),
      description: site.siteDescription,
      ...(base
        ? {
            potentialAction: {
              '@type': 'SearchAction',
              target: `${base}/search?q={search_term_string}`,
              'query-input': 'required name=search_term_string',
            },
          }
        : {}),
    }
  },
})

const latest = ref<ArticleListItem[]>([])
const hot = ref<ArticleListItem[]>([])
const loading = ref(true)

const featured = computed(() => latest.value.slice(0, 4))


onMounted(async () => {
  try {
    const [l, h] = await Promise.all([
      getArticles({ page: 1, page_size: 7, sort: 'newest' }),
      getArticles({ page: 1, page_size: 5, sort: 'popular' }),
    ])
    latest.value = l.list
    hot.value = h.list
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div>
    <!-- HERO -->
    <section class="relative overflow-hidden border-b" style="border-color: var(--border)">

      <div class="relative max-w-6xl mx-auto px-4 sm:px-6 py-10 sm:py-16 lg:py-24 grid grid-cols-1 lg:grid-cols-[1.1fr_0.9fr] gap-6 sm:gap-10 items-center">
        <!-- profile / intro -->
        <div class="min-w-0">
          <span class="kicker mb-3 sm:mb-5 truncate block">{{ site.siteName }}</span>
          <h1 class="font-display text-3xl sm:text-5xl lg:text-6xl leading-[1.05] mt-4">
            <span class="text-grad">{{ site.authorName || '你好' }}</span> 的<br />技术博客
          </h1>
          <p class="mt-4 sm:mt-5 text-sm sm:text-base sm:text-lg max-w-xl line-clamp-3 sm:line-clamp-none" style="color: var(--text-secondary)">
            {{ site.authorBio || site.siteDescription }}
          </p>
          <div class="flex flex-wrap items-center gap-2 sm:gap-3 mt-5 sm:mt-7">
            <RouterLink to="/articles" class="btn btn-primary text-sm sm:text-base">浏览全部文章 <AppIcon name="arrow-right" /></RouterLink>
          </div>
        </div>

        <!-- featured carousel -->
        <div class="min-w-0 h-48 sm:h-72 lg:h-80">
          <div v-if="loading" class="card h-full skeleton" />
          <ArticleCarousel v-else-if="featured.length" :items="featured" />
          <div v-else class="card h-full flex items-center justify-center text-center px-6">
            <div>
              <div class="flex justify-center opacity-30 mb-2" style="color: var(--accent)"><AppIcon name="inbox" :size="32" /></div>
              <p class="meta-mono">还没有文章</p>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- MAIN CONTENT -->
    <div class="max-w-6xl mx-auto px-4 sm:px-6 py-12 grid grid-cols-1 lg:grid-cols-[1fr_300px] gap-10">
      <!-- latest -->
      <section>
        <div class="section-label mb-6">
          <h2 class="section-title">最新文章</h2>
          <span class="line" />
          <RouterLink to="/articles" class="meta-mono inline-flex items-center gap-1 hover:text-[var(--accent)]">全部 <AppIcon name="arrow-right" /></RouterLink>
        </div>

        <div v-if="loading" class="grid sm:grid-cols-2 gap-5">
          <ArticleCardSkeleton v-for="i in 4" :key="i" />
        </div>
        <div v-else-if="latest.length" class="grid sm:grid-cols-2 gap-5">
          <ArticleCard v-for="(a, i) in latest" :key="a.id" :article="a" :index="i" />
        </div>
        <EmptyState
          v-else
          title="还没有发布文章"
          description="发布第一篇文章后，它会出现在这里。"
        />
      </section>

      <!-- sidebar: author card + hot ranking -->
      <aside class="flex flex-col gap-8">
        <div class="card p-5 text-center">
          <div class="author-avatar-ring mx-auto mb-4">
            <div class="author-avatar-inner">
              <img
                v-if="site.authorAvatar"
                :src="site.authorAvatar"
                :alt="site.authorName || '作者'"
                class="w-full h-full rounded-full object-cover"
              />
              <div v-else class="w-full h-full rounded-full flex items-center justify-center font-display text-2xl text-grad">
                {{ (site.authorName || 'B').slice(0, 1) }}
              </div>
            </div>
          </div>
          <div class="font-display text-lg" style="color: var(--text-primary)">{{ site.authorName || '博主' }}</div>
          <p class="text-sm mt-2 line-clamp-4" style="color: var(--text-secondary)">
            {{ site.authorBio || site.siteDescription }}
          </p>
          <div v-if="site.authorTags.length" class="flex flex-wrap justify-center gap-1.5 mt-4">
            <span v-for="tag in site.authorTags" :key="tag" class="tag-chip">{{ tag }}</span>
          </div>
          <ExternalLinks :links="site.externalLinks" class="justify-center mt-4" />
          <RouterLink to="/about" class="btn btn-ghost w-full mt-4 text-sm">了解更多</RouterLink>
        </div>

        <div class="card p-5">
          <div class="kicker mb-4">热门排行</div>
          <ol class="flex flex-col gap-4">
            <li v-for="(a, i) in hot" :key="a.id">
              <RouterLink :to="`/article/${a.slug}`" class="flex gap-3 group">
                <span
                  class="font-display text-lg w-6 shrink-0"
                  :style="{ color: i < 3 ? 'var(--accent)' : 'var(--text-secondary)' }"
                >
                  {{ String(i + 1).padStart(2, '0') }}
                </span>
                <div class="min-w-0">
                  <div class="text-sm leading-snug group-hover:text-[var(--accent)] transition line-clamp-2" style="color: var(--text-primary)">
                    {{ a.title }}
                  </div>
                  <div class="meta-mono mt-1 flex items-center gap-1" title="阅读"><AppIcon name="eye" :size="14" /><span class="sr-only">阅读：</span>{{ compactNumber(a.view_count) }}</div>
                </div>
              </RouterLink>
            </li>
          </ol>
          <div v-if="!loading && !hot.length" class="meta-mono">暂无数据</div>
        </div>
      </aside>
    </div>
  </div>
</template>

<style scoped>
/* 头像光环：缓慢旋转的双主题色渐变环，悬停加速、放大并泛光 */
@property --ring-angle {
  syntax: '<angle>';
  initial-value: 0deg;
  inherits: false;
}

.author-avatar-ring {
  position: relative;
  width: 80px;
  height: 80px;
  padding: 3px;
  border-radius: 50%;
  background: conic-gradient(from var(--ring-angle), var(--accent), var(--accent-2, #a78bfa), var(--accent));
  animation: ring-rotate 9s linear infinite;
  transition: transform 0.45s cubic-bezier(0.22, 1, 0.36, 1), box-shadow 0.45s ease;
  cursor: default;
}
@keyframes ring-rotate {
  to { --ring-angle: 360deg; }
}
.author-avatar-ring:hover {
  transform: scale(1.1) rotate(4deg);
  animation-duration: 1.4s;
  box-shadow:
    0 0 22px rgba(var(--accent-rgb), 0.5),
    0 0 56px rgba(var(--accent-rgb), 0.2);
}
.author-avatar-inner {
  width: 100%;
  height: 100%;
  border-radius: 50%;
  overflow: hidden;
  background: var(--bg-secondary);
  transition: transform 0.45s cubic-bezier(0.22, 1, 0.36, 1);
}
.author-avatar-ring:hover .author-avatar-inner {
  transform: scale(0.94); /* 环放大时内容微缩，凸显光环 */
}
</style>
