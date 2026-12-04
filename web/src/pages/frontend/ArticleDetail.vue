<script setup lang="ts">
import AppIcon from '@/components/common/AppIcon.vue'
import { computed, nextTick, onMounted, onBeforeUnmount, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { getArticleBySlug, likeArticle, verifyArticlePassword } from '@/api/article'
import { getComments, postComment } from '@/api/comment'
import { extractToc, type TocHeading } from '@/utils/markdown'
import { compactNumber, formatDate, readingMinutes } from '@/utils/format'
import { renderIconSvg } from '@/utils/icons'
import { getFingerprint } from '@/utils/fingerprint'
import { useSeo } from '@/composables/useSeo'
import { useSiteConfigStore } from '@/stores/siteConfig'
import { useToast } from '@/composables/useToast'
import type { ArticleDetail } from '@/types/article'
import type { Comment } from '@/types/comment'
import ProgressBar from '@/components/article/ProgressBar.vue'
import TableOfContents from '@/components/article/TableOfContents.vue'
import MarkdownRenderer from '@/components/common/MarkdownRenderer.vue'
import CommentItem from '@/components/article/CommentItem.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import ImageWithLazy from '@/components/common/ImageWithLazy.vue'
import { useColumnContext } from '@/composables/useColumnContext'
import { createColumnRequestGuard } from '@/utils/column-context'
import ColumnContents from '@/components/column/ColumnContents.vue'
import ColumnReaderNav from '@/components/column/ColumnReaderNav.vue'

const route = useRoute()
const site = useSiteConfigStore()
const toast = useToast()

const article = ref<ArticleDetail | null>(null)
const articleRequestGuard = createColumnRequestGuard()
let currentArticleRequest = 0
const columns = useColumnContext(computed(() => article.value?.id))
const headings = ref<TocHeading[]>([])
const loading = ref(true)
const unlocked = ref(false)
const pwdInput = ref('')
const unlockedPassword = ref<string | undefined>(undefined)
const pwdError = ref('')
const pwdSubmitting = ref(false)

// ---- SEO: per-article meta + BlogPosting structured data ------------------
function absoluteUrl(): string {
  const base = (site.config?.site_url || '').replace(/\/$/, '')
  return base ? base + route.path : route.path
}

useSeo({
  type: 'article',
  title: () => article.value?.title,
  description: () => article.value?.summary,
  image: () => article.value?.cover,
  keywords: () => article.value?.tags?.map((t) => t.name).join(','),
  publishedTime: () => article.value?.created_at,
  modifiedTime: () => article.value?.updated_at,
  jsonLd: () => {
    const a = article.value
    if (!a) return null
    return {
      '@context': 'https://schema.org',
      '@type': 'BlogPosting',
      headline: a.title,
      description: a.summary,
      ...(a.cover ? { image: [a.cover] } : {}),
      datePublished: a.created_at,
      dateModified: a.updated_at,
      author: { '@type': 'Person', name: site.authorName || site.siteName },
      publisher: {
        '@type': 'Organization',
        name: site.siteName,
        ...(site.config?.logo ? { logo: { '@type': 'ImageObject', url: site.config.logo } } : {}),
      },
      mainEntityOfPage: { '@type': 'WebPage', '@id': absoluteUrl() },
      ...(a.category ? { articleSection: a.category.name } : {}),
      keywords: a.tags?.map((t) => t.name).join(',') ?? '',
    }
  },
})

const minutes = computed(() => (article.value ? readingMinutes(article.value.content) : 1))
const tagsExpanded = ref(false)
const visibleTags = computed(() => {
  const tags = article.value?.tags ?? []
  return tagsExpanded.value ? tags : tags.slice(0, 3)
})
const canExpandTags = computed(() => {
  const tags = article.value?.tags ?? []
  return tags.length > 3 || tags.some(tag => tag.name.length > 10)
})
watch(() => route.params.slug, () => { tagsExpanded.value = false })

const isEncrypted = computed(() => article.value?.is_encrypted && !unlocked.value)
const showArticleToc = computed(() => !isEncrypted.value && headings.value.length > 0)
const readingLayout = computed(() => {
  if (columns.navigation.value) {
    return showArticleToc.value
      ? 'max-w-[1440px] lg:grid-cols-[minmax(0,1fr)_220px] xl:grid-cols-[260px_minmax(0,1fr)_220px]'
      : 'max-w-6xl xl:grid-cols-[260px_minmax(0,1fr)]'
  }
  return showArticleToc.value ? 'max-w-6xl lg:grid-cols-[minmax(0,1fr)_220px]' : 'max-w-6xl'
})

async function verifyPassword() {
  if (!article.value || !pwdInput.value.trim()) return
  const target = article.value, requestToken = currentArticleRequest, password = pwdInput.value
  pwdSubmitting.value = true
  pwdError.value = ''
  try {
    const data = await verifyArticlePassword(target.slug, password)
    if (!articleRequestGuard.isCurrent(requestToken)) return
    if (data.id !== target.id) throw new Error('文章信息已变化，请重新验证')
    article.value = data
    unlocked.value = true
    unlockedPassword.value = password
    headings.value = extractToc(data.content)
    void loadComments(data.id, password, requestToken)
  } catch (e) {
    if (articleRequestGuard.isCurrent(requestToken)) pwdError.value = (e as Error).message || '密码错误'
  } finally {
    if (articleRequestGuard.isCurrent(requestToken)) pwdSubmitting.value = false
  }
}

// ---- like (with particle explosion) ---------------------------------------
const likeBtn = ref<HTMLButtonElement | null>(null)
const liking = ref(false)

async function toggleLike() {
  if (!article.value || liking.value) return
  liking.value = true
  try {
    const res = await likeArticle(article.value.slug, getFingerprint())
    article.value.is_liked = res.liked
    article.value.like_count = res.like_count
    if (res.liked) burst()
  } catch {
    toast.error('操作失败，请重试')
  } finally {
    liking.value = false
  }
}

function burst() {
  const btn = likeBtn.value
  if (!btn) return
  const rect = btn.getBoundingClientRect()
  const cx = rect.left + rect.width / 2
  const cy = rect.top + rect.height / 2
  const shapes = ['circle', 'heart']
  const colors = [
    '#ef4444', '#f97316', '#f59e0b', '#eab308',
    '#22c55e', '#06b6d4', '#8b5cf6', '#ec4899',
    '#f43f5e', '#fb923c', '#facc15', '#34d399',
  ]
  for (let i = 0; i < 24; i++) {
    const p = document.createElement('span')
    p.className = 'like-particle'
    p.setAttribute('aria-hidden', 'true')
    const size = 8 + Math.random() * 10
    p.style.left = `${cx}px`
    p.style.top = `${cy}px`
    p.style.position = 'fixed'
    p.style.width = `${size}px`
    p.style.height = `${size}px`
    p.style.background = colors[i % colors.length]
    p.style.zIndex = '9999'
    // Randomly make some particles heart-shaped
    if (shapes[i % 2] === 'heart') {
      p.style.background = 'transparent'
      p.style.borderRadius = '0'
      p.style.width = `${size * 1.2}px`
      p.style.height = `${size * 1.2}px`
      p.innerHTML = renderIconSvg('heart', size * 1.2, true)
      p.style.fontSize = `${size * 1.2}px`
      p.style.lineHeight = '1'
      p.style.color = colors[i % colors.length]
    }
    document.body.appendChild(p)
    const angle = (Math.PI * 2 * i) / 24 + (Math.random() - 0.5) * 0.4
    const dist = 60 + Math.random() * 80
    const dx = Math.cos(angle) * dist
    const dy = Math.sin(angle) * dist - 20 - Math.random() * 30 // bias upward
    p.animate(
      [
        { transform: 'translate(-50%,-50%) scale(0) rotate(0deg)', opacity: 1 },
        { transform: `translate(calc(-50% + ${dx}px), calc(-50% + ${dy}px)) scale(1) rotate(${Math.random() * 360}deg)`, opacity: 1, offset: 0.4 },
        { transform: `translate(calc(-50% + ${dx * 1.2}px), calc(-50% + ${dy * 1.5}px)) scale(0.3) rotate(${Math.random() * 720}deg)`, opacity: 0 },
      ],
      { duration: 800 + Math.random() * 400, easing: 'cubic-bezier(0.22,1,0.36,1)' },
    ).onfinish = () => p.remove()
  }
}

// ---- comments -------------------------------------------------------------
const comments = ref<Comment[]>([])
const form = ref({ nickname: '', content: '' })
const submitting = ref(false)

// Restore saved nickname
;(function restoreUser() {
  try {
    const saved = localStorage.getItem('comment_user')
    if (saved) {
      const { nickname } = JSON.parse(saved)
      form.value.nickname = nickname || ''
    }
  } catch { /* ignore */ }
})()

async function loadComments(id: string, password?: string, token = currentArticleRequest) {
  try {
    const data = await getComments(id, password)
    if (articleRequestGuard.isCurrent(token) && article.value?.id === id) comments.value = data.list ?? []
  } catch {
    if (articleRequestGuard.isCurrent(token) && article.value?.id === id) comments.value = []
  }
}

function setReply() {
  // no-op: inline reply form in CommentItem handles this now
}

async function submitComment() {
  if (!article.value) return
  if (!form.value.nickname.trim() || !form.value.content.trim()) {
    toast.warning('请填写昵称和评论内容')
    return
  }
  submitting.value = true
  try {
    // Persist nickname for inline reply forms
    localStorage.setItem('comment_user', JSON.stringify({
      nickname: form.value.nickname.trim(),
    }))
    await postComment({
      article_id: article.value.id,
      nickname: form.value.nickname.trim(),
      email: '',
      content: form.value.content.trim(),
      reply_to: null,
    }, unlockedPassword.value)
    toast.success('评论提交成功，等待审核')
    form.value.content = ''
  } catch (e) {
    toast.error((e as Error).message || '提交失败')
  } finally {
    submitting.value = false
  }
}

async function submitInlineReply(data: { reply_to: string; nickname: string; content: string }) {
  if (!article.value) return
  try {
    await postComment({
      article_id: article.value.id,
      nickname: data.nickname,
      email: '',
      content: data.content,
      reply_to: data.reply_to,
    }, unlockedPassword.value)
    toast.success('回复提交成功，等待审核')
  } catch (e) {
    toast.error((e as Error).message || '提交失败')
  }
}

// ---- load -----------------------------------------------------------------
async function load(slug: string) {
  const requestToken = articleRequestGuard.next()
  currentArticleRequest = requestToken
  pwdError.value = ''; pwdInput.value = ''; pwdSubmitting.value = false
  unlockedPassword.value = undefined; comments.value = []
  loading.value = true
  article.value = null
  unlocked.value = false
  try {
    const data = await getArticleBySlug(slug)
    if (!articleRequestGuard.isCurrent(requestToken)) return
    article.value = data
    if (!data.is_encrypted) {
      headings.value = extractToc(data.content)
      await nextTick()
      loadComments(data.id)
    } else {
      headings.value = []
    }
  } catch {
    if (articleRequestGuard.isCurrent(requestToken)) toast.error('文章加载失败')
  } finally {
    if (articleRequestGuard.isCurrent(requestToken)) loading.value = false
  }
}

watch(() => route.params.slug, (s) => s && load(s as string))
onMounted(() => load(route.params.slug as string))
onBeforeUnmount(() => articleRequestGuard.invalidate())
</script>

<template>
  <article>
    <ProgressBar />

    <LoadingSpinner v-if="loading" label="加载文章中" />

    <template v-else-if="article">
      <!-- header / parallax cover -->
      <header class="relative overflow-hidden border-b" style="border-color: var(--border)">
        <div v-if="article.cover" class="absolute inset-0 opacity-25">
          <ImageWithLazy :src="article.cover" :alt="article.title" ratio="auto" :rounded="false" class="w-full h-full" />
        </div>
        <div class="relative max-w-3xl mx-auto px-4 sm:px-6 pt-8 pb-12 sm:pt-10 sm:pb-16 text-center article-head">
          <h1 class="article-title font-display text-3xl sm:text-5xl leading-tight break-words">{{ article.title }}</h1>
          <div class="article-meta mt-6">
            <RouterLink
              v-if="article.category"
              :to="{ path: '/articles', query: { category: article.category.id } }"
              class="article-category"
              :title="article.category.name"
            >
              <span class="article-category-label">分类</span>
              <span class="article-category-name">{{ article.category.name }}</span>
            </RouterLink>
            <time :datetime="article.created_at">{{ formatDate(article.created_at) }}</time>
            <span>{{ minutes }} 分钟阅读</span>
            <span class="inline-flex items-center gap-1" title="阅读"><AppIcon name="eye" :size="14" /><span class="sr-only">阅读：</span>{{ compactNumber(article.view_count) }}</span>
            <span class="inline-flex items-center gap-1" title="点赞"><AppIcon name="heart" :size="14" /><span class="sr-only">点赞：</span>{{ compactNumber(article.like_count) }}</span>
          </div>
          <nav v-if="article.tags?.length" aria-label="文章标签" class="article-tags" :class="{ 'article-tags--expanded': tagsExpanded }">
            <RouterLink
              v-for="tag in visibleTags"
              :key="tag.id"
              :to="{ path: '/articles', query: { tag: tag.id } }"
              :title="tag.name"
              class="article-tag"
            >
              <span class="article-tag-hash" aria-hidden="true">#</span>
              <span class="article-tag-name">{{ tag.name }}</span>
            </RouterLink>
            <button
              v-if="canExpandTags"
              type="button"
              class="article-tags-toggle"
              :aria-expanded="tagsExpanded"
              @click="tagsExpanded = !tagsExpanded"
            >
              {{ tagsExpanded ? '收起标签' : article.tags.length > 3 ? `+ ${article.tags.length - 3} 个标签` : '展开标签' }}
            </button>
          </nav>
        </div>
      </header>

      <!-- 专栏导航、正文与文章目录按可用宽度分栏 -->
      <div class="mx-auto px-4 sm:px-6 py-12 grid grid-cols-1 gap-8 items-start" :class="readingLayout">
        <aside v-if="columns.navigation.value" aria-label="专栏目录" class="hidden xl:block min-w-0 self-stretch">
          <div class="sticky top-24 max-h-[calc(100dvh-8rem)] overflow-y-auto">
            <ColumnContents
              variant="reading"
              :column="columns.navigation.value.column"
              :directory="columns.directory.value"
              :current-article-id="article.id"
              :loading="columns.directoryLoading.value"
              :error="columns.directoryError.value"
              @page="columns.loadDirectory"
              @retry="columns.loadDirectory()"
            />
          </div>
        </aside>
        <div class="min-w-0 max-w-3xl mx-auto w-full">
          <div v-if="columns.navigationError.value" role="alert" class="card p-4 mb-6 text-sm">
            <p>{{ columns.navigationError.value }}</p>
            <button type="button" class="btn btn-ghost mt-2" @click="columns.loadNavigation">重试导航</button>
          </div>
          <ColumnContents v-if="columns.navigation.value" variant="reading" class="mb-6 xl:hidden" :column="columns.navigation.value.column" :directory="columns.directory.value" :current-article-id="article.id" :loading="columns.directoryLoading.value" :error="columns.directoryError.value" collapsible @page="columns.loadDirectory" @retry="columns.loadDirectory()" />
          <!-- encrypted password card -->
          <div v-if="isEncrypted" class="card p-8 text-center">
            <div class="flex justify-center mb-4"><AppIcon name="lock" :size="36" /></div>
            <h2 class="font-display text-xl mb-2">该文章已加密</h2>
            <p class="text-sm mb-6" style="color: var(--text-secondary)">请输入密码查看文章内容</p>
            <div class="max-w-xs mx-auto flex flex-col gap-3">
              <input
                v-model="pwdInput"
                type="password"
                class="input text-center"
                placeholder="输入文章密码"
                @keydown.enter="verifyPassword"
              />
              <p v-if="pwdError" class="text-sm" style="color: #f87171">{{ pwdError }}</p>
              <button
                class="btn btn-primary"
                :disabled="pwdSubmitting"
                @click="verifyPassword"
              >
                {{ pwdSubmitting ? '验证中…' : '解锁文章' }}
              </button>
            </div>
          </div>

          <!-- normal content -->
          <template v-else>
            <MarkdownRenderer :content="article.content" />

          <!-- like -->
          <div class="flex justify-center my-12">
            <button
              ref="likeBtn"
              class="relative flex items-center gap-2 px-6 py-3 rounded-full transition-all"
              :class="liking ? 'like-pop' : ''"
              :style="{
                background: article.is_liked ? 'var(--accent)' : 'var(--bg-secondary)',
                color: article.is_liked ? 'var(--on-accent)' : 'var(--text-primary)',
                border: '1px solid var(--border)',
              }"
              :aria-label="article.is_liked ? '取消点赞' : '点赞'"
              :aria-pressed="article.is_liked"
              @click="toggleLike"
            >
              <AppIcon name="heart" :size="20" :filled="article.is_liked" />
              <span class="font-medium">{{ article.like_count }}</span>
            </button>
          </div>

          <!-- prev / next -->
          <ColumnReaderNav v-if="columns.navigation.value" :navigation="columns.navigation.value" />
          <nav v-else class="grid sm:grid-cols-2 gap-4 my-10">
            <RouterLink
              v-if="article.prev_article"
              :to="`/article/${article.prev_article.slug}`"
              class="card card-hover p-4"
            >
              <span class="meta-mono inline-flex items-center gap-1"><AppIcon name="arrow-left" />上一篇</span>
              <div class="font-display mt-1 line-clamp-1">{{ article.prev_article.title }}</div>
            </RouterLink>
            <span v-else />
            <RouterLink
              v-if="article.next_article"
              :to="`/article/${article.next_article.slug}`"
              class="card card-hover p-4 sm:text-right"
            >
              <span class="meta-mono inline-flex items-center gap-1">下一篇<AppIcon name="arrow-right" /></span>
              <div class="font-display mt-1 line-clamp-1">{{ article.next_article.title }}</div>
            </RouterLink>
          </nav>

          <!-- comments -->
          <section v-if="site.commentEnabled" class="mt-14">
            <div class="section-label mb-6">
              <h2 class="section-title">评论 ({{ comments?.length ?? 0 }})</h2>
              <span class="line" />
            </div>

            <!-- form -->
            <div id="comment-form" class="card p-5 mb-8">
              <input v-model="form.nickname" class="input mb-3" placeholder="昵称 *" />
              <textarea v-model="form.content" rows="4" class="input resize-y" placeholder="写下你的评论…" />
              <div class="flex justify-end mt-3">
                <button class="btn btn-primary" :disabled="submitting" @click="submitComment">
                  {{ submitting ? '提交中…' : '发表评论' }}
                </button>
              </div>
            </div>

            <!-- list -->
            <div v-if="comments.length" class="flex flex-col gap-6">
              <CommentItem v-for="c in comments" :key="c.id" :comment="c" @submit-reply="submitInlineReply" @reply="setReply" />
            </div>
            <p v-else class="meta-mono text-center py-6">还没有评论，来抢沙发吧</p>
          </section>
          </template>
        </div>

        <aside v-if="showArticleToc" aria-label="文章目录" class="hidden lg:block min-w-0 self-stretch">
          <div class="sticky top-24 max-h-[calc(100dvh-8rem)] overflow-y-auto">
            <TableOfContents :headings="headings" />
          </div>
        </aside>
      </div>
    </template>
  </article>
</template>

<style scoped>
.article-title {
  overflow-wrap: anywhere;
}
.article-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  gap: 10px 20px;
  color: var(--text-secondary);
  font-size: 12px;
  line-height: 20px;
}
.article-meta > * {
  white-space: nowrap;
}
.article-category {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 100%;
  min-width: 0;
  border-radius: var(--radius-sm);
  color: var(--accent);
}
.article-category-label {
  flex-shrink: 0;
  color: var(--text-secondary);
}
.article-category-name {
  min-width: 0;
  max-width: 12em;
  overflow: hidden;
  text-overflow: ellipsis;
}
.article-category:hover .article-category-name {
  text-decoration: underline;
  text-underline-offset: 3px;
}
.article-tags {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  align-items: flex-start;
  gap: 8px;
  margin-top: 18px;
}
.article-tag,
.article-tags-toggle {
  max-width: min(10rem, calc(50% - 4px));
  min-width: 0;
  padding: 5px 10px;
  border-radius: var(--radius-md);
  font-size: 12px;
  line-height: 20px;
  cursor: pointer;
  transition: color var(--transition-fast), background-color var(--transition-fast);
}
.article-tag {
  display: inline-flex;
  align-items: baseline;
  gap: 4px;
  background: var(--bg-secondary);
  color: var(--text-secondary);
  text-align: left;
}
.article-tag-hash {
  flex-shrink: 0;
  color: var(--accent);
}
.article-tag-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.article-tags-toggle {
  color: var(--text-secondary);
  white-space: nowrap;
}
.article-tags--expanded .article-tag {
  max-width: 100%;
}
.article-tags--expanded .article-tag-name {
  white-space: normal;
  overflow-wrap: anywhere;
}
.article-tag:hover,
.article-tags-toggle:hover,
.article-tags-toggle[aria-expanded='true'] {
  background: rgba(var(--accent-rgb), 0.08);
  color: var(--accent);
}
.article-tag:active,
.article-tags-toggle:active {
  background: rgba(var(--accent-rgb), 0.14);
}
.article-category:focus-visible,
.article-tag:focus-visible,
.article-tags-toggle:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 3px;
}
@media (any-pointer: coarse) {
  .article-category,
  .article-tag,
  .article-tags-toggle {
    min-height: 44px;
  }
  .article-tag,
  .article-tags-toggle {
    padding-block: 12px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .article-tag,
  .article-tags-toggle {
    transition: none;
  }
}
/* 文章头部进场：标题区随加载渐现下移 */
.article-head {
  animation: head-enter 0.6s cubic-bezier(0.22, 1, 0.36, 1) both;
}
@keyframes head-enter {
  from { opacity: 0; transform: translateY(14px); }
  to { opacity: 1; transform: none; }
}
@media (prefers-reduced-motion: reduce) {
  .article-head { animation: none; }
}
</style>
