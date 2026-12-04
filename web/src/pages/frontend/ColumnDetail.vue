<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getColumn, getColumnArticles } from '@/api/column'
import type { ColumnArticleEntry, ColumnDirectory, ColumnPublic } from '@/types/column'
import { articleColumnLocation, createColumnRequestGuard } from '@/utils/column-context'
import { useSeo } from '@/composables/useSeo'
import { useSiteConfigStore } from '@/stores/siteConfig'
import { ApiError } from '@/utils/request'
import MarkdownRenderer from '@/components/common/MarkdownRenderer.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import ColumnContents from '@/components/column/ColumnContents.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
const route = useRoute(), router = useRouter(), site = useSiteConfigStore()
const column = ref<ColumnPublic | null>(null), directory = ref<ColumnDirectory | null>(null), first = ref<ColumnArticleEntry | null>(null)
const loading = ref(true), error = ref(''), notFound = ref(false), broken = ref(false)
const page = computed(() => Math.max(1, Number(route.query.page) || 1))
const guard = createColumnRequestGuard()
const absolute = (path: string) => (site.config?.site_url || '').replace(/\/$/, '') + path
useSeo({ title: () => column.value?.name || '专栏', description: () => column.value?.summary || '', image: () => column.value?.cover, noindex: () => notFound.value,
  jsonLd: () => column.value && directory.value ? { '@context': 'https://schema.org', '@type': 'CollectionPage', name: column.value.name, description: column.value.summary || '', url: absolute(route.path), mainEntity: { '@type': 'ItemList', numberOfItems: directory.value.list.length, itemListElement: directory.value.list.map(entry => ({ '@type': 'ListItem', position: entry.position, name: entry.title, url: absolute(articleColumnLocation(entry.slug).path) })) } } : null,
})
async function load() {
  const slug = route.params.slug as string, token = guard.next(); loading.value = true; error.value = ''; notFound.value = false
  try {
    const [meta, data] = await Promise.all([getColumn(slug), getColumnArticles(slug, page.value)])
    const start = page.value === 1 ? data : await getColumnArticles(slug, 1)
    if (!guard.isCurrent(token)) return
    column.value = meta; directory.value = data; first.value = start.list[0] || null
    if (page.value > Math.max(1, Math.ceil(data.total / 30))) await goPage(1)
  } catch (e) { if (guard.isCurrent(token)) { notFound.value = e instanceof ApiError && e.code === 40400; error.value = notFound.value ? '这个专栏不存在或尚未公开。' : '专栏加载失败，请重试。'; column.value = null } }
  finally { if (guard.isCurrent(token)) loading.value = false }
}
async function goPage(p: number) { await router.replace({ query: { ...route.query, page: p > 1 ? p : undefined } }) }
watch(() => route.params.slug, () => { broken.value = false })
watch([() => route.params.slug, page], load, { immediate: true })
onBeforeUnmount(() => guard.invalidate())
</script>

<template>
  <div>
    <header class="border-b" style="border-color: var(--border)">
      <div class="max-w-6xl mx-auto px-4 sm:px-6 pt-6 pb-8 sm:pb-10">
        <div :class="column?.cover && !broken ? 'grid md:grid-cols-[minmax(0,1fr)_280px] lg:grid-cols-[minmax(0,1fr)_360px] gap-8 items-center' : ''">
          <div class="min-w-0">
            <span class="kicker">Collection</span>
            <h1 class="font-display text-3xl sm:text-4xl leading-tight break-words mt-3">
              {{ column?.name || '专栏' }}
            </h1>
            <template v-if="column">
              <div class="flex flex-wrap items-center gap-3 mt-5">
                <span class="tag-chip">{{ column.kind === 'tutorial' ? '系列教程' : '主题合集' }}</span>
                <span v-if="column.kind === 'tutorial'" class="text-sm" style="color: var(--text-secondary)">
                  {{ column.progress === 'completed' ? '已完结' : '连载中' }}
                </span>
                <span class="meta-mono">{{ directory?.total || 0 }} 篇文章</span>
              </div>
              <div class="flex flex-wrap items-center gap-3 mt-6">
                <RouterLink
                  v-if="first"
                  :to="articleColumnLocation(first.slug, column.slug)"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="btn btn-primary inline-flex items-center gap-2"
                >
                  开始阅读
                  <AppIcon name="arrow-right" :size="16" />
                </RouterLink>
                <button v-else type="button" disabled class="btn btn-primary">暂无公开文章</button>
                <a href="#column-directory" class="btn btn-ghost inline-flex items-center gap-2">
                  查看目录
                  <AppIcon name="arrow-down" :size="16" />
                </a>
              </div>
            </template>
          </div>
          <img
            v-if="column?.cover && !broken"
            :src="column.cover"
            alt=""
            class="aspect-video w-full object-cover rounded-lg border"
            decoding="async"
            @error="broken = true"
          />
        </div>
      </div>
    </header>

    <div class="max-w-6xl mx-auto px-4 sm:px-6 py-8">
      <LoadingSpinner v-if="loading" label="加载专栏中" />
      <div v-else-if="error" role="alert" class="card p-8 text-center">
        <h2 class="font-display text-xl">{{ notFound ? '专栏不可用' : '暂时无法加载专栏' }}</h2>
        <p class="text-sm mt-3" style="color: var(--text-secondary)">{{ error }}</p>
        <button v-if="!notFound" type="button" class="btn btn-ghost mt-5" @click="load">重试</button>
      </div>
      <div v-else-if="column" class="space-y-6">
        <section v-if="column.description" class="card p-5 sm:p-8" aria-label="专栏介绍">
          <h2 class="font-display text-xl mb-5">专栏介绍</h2>
          <MarkdownRenderer v-if="column.description_format === 'markdown'" :content="column.description" />
          <p v-else class="text-sm leading-7 whitespace-pre-wrap break-words">{{ column.description }}</p>
        </section>
        <ColumnContents new-tab id="column-directory" class="scroll-mt-24" :column="column" :directory="directory" @page="goPage" />
      </div>
    </div>
  </div>
</template>
