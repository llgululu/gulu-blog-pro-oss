<script setup lang="ts">
import AIWritingPanel from '@/components/admin/AIWritingPanel.vue'
import FloatingAssistant from '@/components/common/FloatingAssistant.vue'
import { useArticleAIChat } from '@/composables/useArticleAIChat'
import type { MarkdownEditorPort } from '@/utils/markdown-editor-port'
import { useArticleSaveBarrier } from '@/composables/useArticleSaveBarrier'
import { getAIModels } from '@/api/ai'
import type { AIModelOption } from '@/types/ai'
import FieldHelp from '@/components/common/FieldHelp.vue'
import { computed, nextTick, onMounted, onUnmounted, ref, useId, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  createArticle,
  getAdminArticle,
  updateArticle,
} from '@/api/article'
import { getCategories } from '@/api/category'
import { getAllAdminTags } from '@/api/tag'
import { uploadImage } from '@/api/upload'
import { useTitle } from '@/composables/useTitle'
import { useToast } from '@/composables/useToast'
import { useConfirm } from '@/composables/useConfirm'
import { createColumnRequestGuard } from '@/utils/column-context'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { isValidSlug, SLUG_CHARACTERS_HINT } from '@/utils/slug'
import type { ArticleStatus, RefItem } from '@/types/article'
import type { Category } from '@/types/category'
import type { Tag } from '@/types/tag'
import MarkdownEditor from '@/components/common/MarkdownEditor.vue'
import TagSelect from '@/components/admin/TagSelect.vue'
import SlugInput from '@/components/common/SlugInput.vue'
import ColumnMembershipSelect from '@/components/admin/ColumnMembershipSelect.vue'
import { useColumnMembership } from '@/composables/useColumnMembership'
import { useUnsavedChanges } from '@/composables/useUnsavedChanges'
import { persistArticleWithMembership } from '@/utils/column-membership'

const route = useRoute()
const router = useRouter()
const { setTitle } = useTitle()
const toast = useToast()
const { confirm } = useConfirm()
const showProperties = ref(false)
const aiOpen = ref(false)
const propertiesID = useId()
const articleGuard = createColumnRequestGuard()
let articleVersion = 0
let retainedCreatedID: string | undefined

const id = computed(() => route.params.id as string | undefined)
const isEdit = computed(() => !!id.value)
const draftKey = computed(() => `blog-draft-${id.value || 'new'}`)
const membership = useColumnMembership(id)
const relocating = ref(false)

const emptyForm = () => ({
  title: '',
  slug: '',
  summary: '',
  content: '',
  cover: '',
  category: '',
  tags: [] as string[],
  status: 'draft' as ArticleStatus,
  is_top: false,
  password: '',
})
type ArticleForm = ReturnType<typeof emptyForm>
const form = ref<ArticleForm>(emptyForm())
const formSnapshot = ref(JSON.stringify(form.value))
const pendingDraft = ref<ArticleForm | null>(null)
let pendingDraftRaw: string | null = null
const loadError = ref('')
const formDirty = computed(() => JSON.stringify(form.value) !== formSnapshot.value)

const categories = ref<Category[]>([])
const allTags = ref<Tag[]>([])
const articleTags = ref<RefItem[]>([])
const tagsLoading = ref(false)
const tagsError = ref('')
const showPassword = ref(false)
const hydrating = ref(true)
const saving = ref(false)
const editorUploading = ref(false)
const savedAt = ref('')
const savedAtServer = ref(false)
const editingEncrypted = ref(false)
const saveBarrier = useArticleSaveBarrier()
const aiModels = ref<AIModelOption[]>([])
const aiAvailable = ref(false)
let aiModelInitialized = false
const draftAIKey = `draft-${crypto.randomUUID()}`
const markdownEditor = ref<MarkdownEditorPort | null>(null)
const aiKey = computed(() => id.value || draftAIKey)
const ai = useArticleAIChat({
  articleKey: aiKey,
  document: computed({ get: () => ({ title: form.value.title, summary: form.value.summary, content: form.value.content }), set: value => { form.value = { ...form.value, ...value } } }),
  editor: markdownEditor,
  canStart: () => !hydrating.value && !loadError.value && !saving.value && !membership.saving.value && !editorUploading.value && !uploading.value,
  prepareGeneration: async () => {
    window.clearTimeout(serverSaveTimer); window.clearTimeout(autosaveTimer)
    await saveBarrier.prepareGeneration()
  },
})
const aiGenerating = computed(() => ['preparing', 'generating'].includes(ai.phase.value))
const aiEditingLocked = computed(() => ai.lockedFields.value.length > 0)
async function loadAIModels() {
  const token = articleVersion
  try {
    const result = await getAIModels()
    if (token !== articleVersion) return
    aiModels.value = result.models || []; aiAvailable.value = result.enabled && !!aiModels.value.length
    if (!aiModelInitialized && aiAvailable.value) { ai.modelID.value = result.default_model_id; aiModelInitialized = true }
    else if (!ai.busy.value && ai.modelID.value && !aiModels.value.some(model => model.id === ai.modelID.value)) {
      ai.modelID.value = ''; ai.error.value = '原先选择的模型已不可用，请重新选择'
    }
  } catch { if (token === articleVersion) aiAvailable.value = false }
}
watch(aiOpen, open => { if (open) void loadAIModels() })
async function resetAIOutline() {
  if (await confirm({ title: '开始新对话', message: '清空对话记录和待确认方案，保留文章内容与本次修改快照。', confirmText: '开始新对话' })) ai.clearConversation()
}
async function undoAI() {
  if (!await confirm({ title: '撤销本次 AI 修改', message: '恢复本次修改涉及字段的原值；这些字段中的后续手动修改也会被覆盖。', confirmText: '恢复原文' })) return
  await ai.undo()
}

useUnsavedChanges(
  computed(() => !relocating.value && !hydrating.value && (formDirty.value || membership.dirty.value || ai.needsExplicitSave.value || ai.busy.value)),
  computed(() => !relocating.value && (saving.value || membership.saving.value)),
)
// Article references keep selected labels available if the tag request fails.
const tagOptions = computed(() => {
  const options = new Map<string, RefItem>()
  for (const tag of [...articleTags.value, ...allTags.value]) options.set(tag.id, tag)
  return [...options.values()]
})
const tagNames = computed(() => form.value.tags.map(id =>
  tagOptions.value.find(tag => tag.id === id)?.name || id,
))

// ---- tags -----------------------------------------------------------------
async function loadTags() {
  if (tagsLoading.value) return
  tagsLoading.value = true
  tagsError.value = ''
  try {
    allTags.value = await getAllAdminTags()
  } catch (error) {
    tagsError.value = (error as Error).message || '标签加载失败，请重试'
  } finally {
    tagsLoading.value = false
  }
}

// ---- cover upload ---------------------------------------------------------
const uploading = ref(false)
async function doUpload(file: File): Promise<string | null> {
  if (saving.value || uploading.value) return null
  const token = articleVersion
  uploading.value = true
  try {
    const res = await uploadImage(file)
    return articleGuard.isCurrent(token) ? res.url : null
  } catch (e) {
    if (articleGuard.isCurrent(token)) toast.error((e as Error).message || '上传失败')
    return null
  } finally {
    if (articleGuard.isCurrent(token)) uploading.value = false
  }
}
async function onCoverFile(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (file) {
    const url = await doUpload(file)
    if (url) form.value.cover = url
  }
}
async function onCoverDrop(e: DragEvent) {
  const file = e.dataTransfer?.files?.[0]
  if (file) {
    const url = await doUpload(file)
    if (url) form.value.cover = url
  }
}
// ---- persistence ----------------------------------------------------------
let autosaveTimer = 0
let serverSaveTimer = 0

watch(form, () => {
  if (hydrating.value || saving.value || aiEditingLocked.value) return
  const targetKey = draftKey.value, targetID = id.value, token = articleVersion
  window.clearTimeout(autosaveTimer)
  autosaveTimer = window.setTimeout(() => {
    if (!articleGuard.isCurrent(token)) return
    try { localStorage.setItem(targetKey, JSON.stringify({ ...form.value, password: '' })) }
    catch { return }
    const d = new Date()
    savedAt.value = `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
    savedAtServer.value = false
  }, 1000)

  // Server auto-save for existing articles (30s debounce)
  if (targetID && !saveBarrier.blockAutomaticSave.value) {
    window.clearTimeout(serverSaveTimer)
    serverSaveTimer = window.setTimeout(async () => {
      try {
        if (!articleGuard.isCurrent(token) || saveBarrier.blockAutomaticSave.value || aiEditingLocked.value) return
        await saveBarrier.trackSave(updateArticle(targetID, {
          title: form.value.title,
          content: form.value.content,
          summary: form.value.summary,
        }))
        if (!articleGuard.isCurrent(token)) return
        const d = new Date()
        savedAt.value = `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
        savedAtServer.value = true
      } catch {
        // silently fail — localStorage is the fallback
      }
    }, 30000)
  }
}, { deep: true })

async function save(publish?: boolean) {
  if (hydrating.value || loadError.value || saving.value || membership.saving.value || aiEditingLocked.value) return
  if (editorUploading.value || uploading.value) return toast.warning('文件上传中，请稍后保存')
  if (!form.value.title.trim()) return toast.warning('请填写标题')
  if (!isEdit.value && !isValidSlug(form.value.slug)) return toast.warning(`Slug ${SLUG_CHARACTERS_HINT}`)
  if (!form.value.content.trim()) return toast.warning('请填写正文')
  const status = publish === undefined ? form.value.status : publish ? 'published' : 'draft'
  saving.value = true
  window.clearTimeout(serverSaveTimer)
  window.clearTimeout(autosaveTimer)
  const previousDraftKey = draftKey.value, token = articleVersion
  try {
    const payload = {
      title: form.value.title, slug: form.value.slug, summary: form.value.summary,
      content: form.value.content, cover: form.value.cover, category_id: form.value.category,
      tags: tagNames.value, status, password: editingEncrypted.value && !form.value.password ? undefined : form.value.password, is_top: form.value.is_top,
    }
    let complete = true
    if (membership.ready.value) {
      const result = await persistArticleWithMembership(membership.state, payload, {
        create: createArticle, update: updateArticle, write: membership.write,
      })
      membership.failures.value = result.failed
      complete = result.complete
      membership.persistLocal()
    } else if (id.value) await updateArticle(id.value, payload)
    else { const created = await createArticle(payload); membership.state.articleID = created.id; membership.state.slug = created.slug }

    if (!articleGuard.isCurrent(token)) return
    form.value.status = status
    if (!id.value && membership.state.slug) form.value.slug = membership.state.slug
    formSnapshot.value = JSON.stringify(form.value)
    ai.markSaved(); saveBarrier.markExplicitSaveSucceeded()
    pendingDraft.value = null; pendingDraftRaw = null
    if (!id.value && membership.state.articleID) {
      const createdID = membership.state.articleID
      try {
        localStorage.setItem(`blog-draft-${createdID}`, JSON.stringify({ ...form.value, password: '' }))
        if (membership.dirty.value) localStorage.setItem(`blog-column-draft-${createdID}`, JSON.stringify({ column_ids: membership.state.selected }))
        localStorage.removeItem(previousDraftKey); localStorage.removeItem('blog-column-draft-new')
      } catch { /* The confirmed server ID remains in memory even if storage is unavailable. */ }
      retainedCreatedID = createdID
      relocating.value = true
      await router.replace(`/admin/articles/${createdID}/edit`)
      relocating.value = false
    }
    if (!complete) {
      toast.warning(`文章已保存，${membership.failures.value.length} 个专栏更新失败，请重试关联`)
      return
    }
    if (membership.ready.value) membership.discardDraft()
    try { localStorage.removeItem(previousDraftKey); localStorage.removeItem(draftKey.value) } catch { /* Server save succeeded. */ }
    if (!membership.ready.value) toast.warning('文章已保存，专栏关联未处理，可稍后重试读取')
    else toast.success(publish === undefined ? '已保存' : publish ? '已发布' : '草稿已保存')
    if (publish === undefined) return
    relocating.value = true
    await router.push('/admin/articles')
  } catch (e) { if (articleGuard.isCurrent(token)) toast.error((e as Error).message || '保存失败') }
  finally { if (articleGuard.isCurrent(token)) { relocating.value = false; saving.value = false } }
}

async function retryColumns() {
  if (await membership.retry()) toast.success('专栏关联已保存')
  else toast.warning('部分专栏仍未更新，请保留页面并稍后重试')
}

// ---- keyboard shortcuts ---------------------------------------------------

function onGlobalSave(e: KeyboardEvent) {
  if (!e.isComposing && (e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') {
    e.preventDefault()
    save()
  }
}

function parseDraft(raw: string): ArticleForm | null {
  const data: unknown = JSON.parse(raw)
  if (!data || typeof data !== 'object' || Array.isArray(data)) return null
  const source = data as Record<string, unknown>, draft = emptyForm()
  for (const key of ['title', 'slug', 'summary', 'content', 'cover', 'category'] as const) {
    const value = source[key]
    if (typeof value === 'string') draft[key] = value
  }
  if (Array.isArray(source.tags)) draft.tags = [...new Set(source.tags.filter((tag): tag is string => typeof tag === 'string' && !!tag))]
  draft.is_top = source.is_top === true
  // Restoring a new article never restores a password or a published status.
  return draft.title || draft.content || draft.summary || draft.cover || draft.tags.length ? draft : null
}
async function restoreDraft() {
  if (!pendingDraft.value || saving.value || aiEditingLocked.value) return
  if (formDirty.value && !await confirm({ title: '恢复本地草稿', message: '恢复草稿会替换当前未保存的输入。', confirmText: '恢复草稿', cancelText: '保留当前输入' })) return
  if (!pendingDraft.value || saving.value || aiEditingLocked.value) return
  form.value = { ...pendingDraft.value, tags: [...pendingDraft.value.tags] }
  pendingDraft.value = null; pendingDraftRaw = null; showProperties.value = false
}
function ignoreDraft() {
  try {
    // A newer autosave may already exist; ignore only the draft originally offered.
    if (localStorage.getItem(draftKey.value) === pendingDraftRaw) localStorage.removeItem(draftKey.value)
  } catch { /* Ignoring the prompt does not block editing. */ }
  pendingDraft.value = null; pendingDraftRaw = null
}
async function loadArticle() {
  ai.reset(); aiModelInitialized = false; ai.modelID.value = ''; saveBarrier.markExplicitSaveSucceeded()
  const token = articleGuard.next(), targetID = id.value
  articleVersion = token
  window.clearTimeout(autosaveTimer); window.clearTimeout(serverSaveTimer)
  hydrating.value = true; loadError.value = ''; uploading.value = false
  showProperties.value = false; editingEncrypted.value = false; showPassword.value = false
  savedAt.value = ''; savedAtServer.value = false; articleTags.value = []
  pendingDraft.value = null; pendingDraftRaw = null; form.value = emptyForm()
  formSnapshot.value = JSON.stringify(form.value)
  setTitle(targetID ? '编辑文章' : '新建文章')
  try {
    if (targetID) {
      const a = await getAdminArticle(targetID)
      if (!articleGuard.isCurrent(token)) return
      articleTags.value = a.tags || []
      form.value = {
        title: a.title, slug: a.slug, summary: a.summary || '', content: a.content || '',
        cover: a.cover || '', category: a.category?.id || '', tags: a.tags?.map(tag => tag.id) || [],
        status: a.status === 'published' ? 'published' : 'draft', is_top: a.is_top || false, password: '',
      }
      editingEncrypted.value = !!a.is_encrypted
    } else {
      try {
        const raw = localStorage.getItem('blog-draft-new')
        if (raw) { pendingDraft.value = parseDraft(raw); pendingDraftRaw = raw }
      } catch { /* Missing or invalid local drafts leave a clean new article. */ }
    }
    formSnapshot.value = JSON.stringify(form.value)
  } catch (e) {
    if (articleGuard.isCurrent(token)) loadError.value = (e as Error).message || '文章加载失败'
  } finally {
    await nextTick()
    if (articleGuard.isCurrent(token)) { hydrating.value = false; void loadAIModels() }
  }
}
watch(id, () => {
  // A newly created article may still be retrying column membership writes.
  if (id.value && id.value === retainedCreatedID) { retainedCreatedID = undefined; return }
  void loadArticle()
}, { immediate: true })
onMounted(() => {
  void loadTags()
  void getCategories().then(result => { categories.value = result }).catch(error => {
    toast.error((error as Error).message || '分类加载失败')
  })
  window.addEventListener('keydown', onGlobalSave)
  window.addEventListener('focus', loadAIModels)
})

onUnmounted(() => {
  articleGuard.invalidate()
  window.clearTimeout(autosaveTimer)
  window.clearTimeout(serverSaveTimer)
  window.removeEventListener('keydown', onGlobalSave)
  window.removeEventListener('focus', loadAIModels)
  ai.dispose()
})
</script>

<template>
  <div class="article-form flex flex-col gap-4 min-h-0 flex-1" :class="{ 'article-form--properties': showProperties }">
    <LoadingSpinner v-if="hydrating" label="读取文章中" />
    <div v-else-if="loadError" class="card p-6 overflow-y-auto" role="alert"><p>{{ loadError }}</p><button type="button" class="btn btn-ghost mt-3" @click="loadArticle">重新读取</button></div>
    <template v-else>
    <!-- top bar -->
    <div class="article-save-bar flex flex-wrap items-center gap-3 shrink-0">
      <input
        v-model="form.title"
        aria-label="文章标题"
        :readonly="saving || ai.isFieldLocked('title')"
        class="min-w-0 basis-full sm:basis-auto flex-1 bg-transparent outline-none font-display text-2xl"
        style="color: var(--text-primary)"
        placeholder="文章标题…"
      />
      <span v-if="ai.fieldStatus.value.title" class="meta-mono" role="status">{{ ai.fieldStatus.value.title }} · 标题</span>
      <button v-if="ai.fieldStatus.value.summary" type="button" class="btn btn-ghost text-xs" @click="showProperties = true">AI 正在修改摘要 · 查看</button>
      <span v-if="savedAt" class="meta-mono">已自动保存 {{ savedAt }}{{ savedAtServer ? ' (服务器)' : '' }}</span>
      <button type="button" class="article-properties-toggle btn btn-ghost" :aria-expanded="showProperties" :aria-controls="propertiesID" @click="showProperties = !showProperties">{{ showProperties ? '返回编辑' : '文章属性' }}</button>
      <button type="button" class="btn btn-ghost" :disabled="saving || editorUploading || uploading || aiEditingLocked" @click="save(false)">存草稿</button>
      <button type="button" class="btn btn-primary" :disabled="saving || editorUploading || uploading || aiEditingLocked" @click="save(true)">发布</button>
    </div>

    <div v-if="pendingDraft" class="article-draft-notice flex flex-wrap items-center gap-2 text-sm" role="status">
      <span>有未完成的本地草稿。</span>
      <button type="button" class="btn btn-ghost text-xs" :disabled="saving || aiEditingLocked" @click="restoreDraft">恢复草稿</button>
      <button type="button" class="btn btn-ghost text-xs" :disabled="saving" @click="ignoreDraft">忽略草稿</button>
    </div>
    <div class="article-workspace" :inert="saving">
      <div class="article-writing">
        <MarkdownEditor ref="markdownEditor" fill :key="id || 'new'" v-model="form.content" :disabled="saving || ai.isFieldLocked('content')" :streaming="aiGenerating && ai.isFieldLocked('content')" @uploading-change="editorUploading = $event" />
      </div>

      <!-- sidebar -->
      <aside :id="propertiesID" aria-label="文章属性" class="article-properties flex-col gap-4">
        <!-- cover -->
        <div class="card p-4">
          <div class="meta-mono mb-2">封面图</div>
          <div
            class="relative rounded-md overflow-hidden border border-dashed flex items-center justify-center text-center"
            style="border-color: var(--border); aspect-ratio: 16/9"
            @dragover.prevent
            @drop.prevent="onCoverDrop"
          >
            <img v-if="form.cover" :src="form.cover" class="w-full h-full object-cover" alt="cover" />
            <label v-else class="cursor-pointer p-4 meta-mono">
              {{ uploading ? '上传中…' : '拖拽或点击上传' }}
              <input type="file" accept="image/*" class="hidden" @change="onCoverFile" />
            </label>
          </div>
          <div class="flex items-center gap-2 mt-2">
            <input
              v-model="form.cover"
              class="input text-xs font-mono flex-1 min-w-0"
              placeholder="输入图片 URL 或上传"
            />
            <button v-if="form.cover" class="text-xs shrink-0" style="color: #f87171" @click="form.cover = ''">移除</button>
          </div>
        </div>

        <!-- slug + summary -->
        <div class="card p-4 flex flex-col gap-3">
          <SlugInput v-model="form.slug" :readonly="isEdit" />
          <div>
            <div class="flex items-center gap-1 mb-1"><label for="article-summary" class="meta-mono">摘要</label><FieldHelp label="文章摘要" description-id="article-summary-help" text="手填摘要优先；留空时提取正文纯文本前 200 个字符，加密文章不会自动生成公开摘要。" /></div>
            <span v-if="ai.fieldStatus.value.summary" class="meta-mono mb-1 block" role="status">{{ ai.fieldStatus.value.summary }}</span>
            <textarea :readonly="saving || ai.isFieldLocked('summary')" id="article-summary" v-model="form.summary" rows="3" class="input text-sm resize-none" placeholder="填写文章摘要…" aria-describedby="article-summary-help" />
          </div>
        </div>

        <!-- category -->
        <div class="card p-4">
          <div class="meta-mono mb-2">分类</div>
          <select v-model="form.category" class="input text-sm">
            <option value="">未分类</option>
            <option v-for="c in categories" :key="c.id" :value="c.id">{{ c.name }}</option>
          </select>
        </div>

        <!-- tags -->
        <div class="card p-4">
          <TagSelect
            v-model="form.tags"
            :options="tagOptions"
            :loading="tagsLoading"
            :disabled="saving"
            :error="tagsError"
            @retry="loadTags"
          />
        </div>

        <!-- encryption -->
        <div class="card p-4 flex flex-col gap-3">
          <div class="flex items-center gap-1"><label for="article-password" class="meta-mono">文章加密</label><FieldHelp label="文章加密" description-id="article-password-help" :text="editingEncrypted ? '已设密码，留空则保留现有密码。填写新密码后保存可修改密码。' : '设置密码后，访客需输入密码才能查看文章内容。'" /></div>
          <div class="relative">
            <input
              id="article-password"
              aria-describedby="article-password-help"
              v-model="form.password"
              :type="showPassword ? 'text' : 'password'"
              class="input text-sm pr-10"
              aria-label="文章加密密码"
              autocomplete="new-password"
              :placeholder="editingEncrypted ? '留空则不修改密码' : '设置访问密码'"
            />
            <button
              type="button"
              class="absolute right-1 top-1/2 -translate-y-1/2 w-8 h-8 flex items-center justify-center rounded text-[var(--text-secondary)] hover:text-[var(--accent)] focus-visible:outline focus-visible:outline-2 focus-visible:outline-[var(--accent)]"
              :aria-label="showPassword ? '隐藏密码' : '显示密码'"
              :title="showPassword ? '隐藏密码' : '显示密码'"
              :aria-pressed="showPassword"
              @click="showPassword = !showPassword"
            >
              <svg v-if="showPassword" class="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <path d="m3 3 18 18M10.6 10.6a2 2 0 0 0 2.8 2.8M9.9 4.2A11.5 11.5 0 0 1 12 4c7 0 10 8 10 8a17 17 0 0 1-3.2 4.5M6.3 6.3A17 17 0 0 0 2 12s3 8 10 8a11 11 0 0 0 5.7-1.7" />
              </svg>
              <svg v-else class="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <path d="M2 12s3-8 10-8 10 8 10 8-3 8-10 8S2 12 2 12Z" />
                <circle cx="12" cy="12" r="3" />
              </svg>
            </button>
          </div>
        </div>

        <section class="card p-4 space-y-3" aria-labelledby="article-columns-heading">
          <div class="flex items-center gap-1"><h2 id="article-columns-heading" class="meta-mono">所属专栏</h2><FieldHelp label="所属专栏" text="可加入多个专栏，新收录的文章会排在目录末尾。" /></div>
          <p v-if="membership.loading.value" class="text-sm" role="status">读取专栏关联…</p>
          <div v-if="membership.error.value" role="alert" class="text-sm"><p>{{ membership.error.value }}；文章仍可保存。</p><button type="button" class="btn btn-ghost" :disabled="saving" @click="membership.load">重试关联读取</button></div>
          <div v-if="membership.draft.value && membership.ready.value" class="border rounded-lg p-3 text-sm"><p>有未完成的专栏选择。</p><div class="flex gap-2 mt-2"><button type="button" class="btn btn-ghost" @click="membership.restoreDraft">恢复选择</button><button type="button" class="btn btn-ghost" @click="membership.discardDraft">忽略草稿</button></div></div>
          <ColumnMembershipSelect :model-value="membership.state.selected" :memberships="membership.memberships.value" :disabled="!membership.ready.value || saving || membership.saving.value" @update:model-value="membership.setSelected" />
          <p v-if="membership.localWarning.value" role="status" class="text-xs">{{ membership.localWarning.value }}</p>
          <div v-if="membership.failures.value.length" role="alert" class="border rounded-lg p-3 text-sm"><p>文章已保存，{{ membership.failures.value.length }} 个专栏尚未更新。</p><ul class="text-xs mt-2 space-y-1"><li v-for="failure in membership.failures.value" :key="failure.columnID">{{ failure.message }}</li></ul><button type="button" class="btn btn-ghost mt-2" :disabled="membership.saving.value || saving" @click="retryColumns">{{ membership.saving.value ? '重试中…' : '重试专栏关联' }}</button></div>
        </section>

        <!-- publish controls -->
        <div class="card p-4 flex flex-col gap-3">
          <label class="flex items-center justify-between text-sm">
            <span class="meta-mono">置顶</span>
            <input v-model="form.is_top" type="checkbox" class="accent-[var(--accent)]" />
          </label>
          <div class="flex items-center justify-between text-sm">
            <span class="meta-mono">状态</span>
            <span class="tag-chip">{{ form.status === 'published' ? '已发布' : '草稿' }}</span>
          </div>
        </div>
      </aside>
    </div>
    </template>
    <FloatingAssistant v-model="aiOpen" title="AI 创作" :busy="ai.busy.value" @stop="ai.stop">
      <LoadingSpinner v-if="hydrating" label="读取文章中" />
      <div v-else-if="loadError" class="p-4 text-sm" role="alert">文章尚未读取成功，请先在编辑页重新读取。</div>
      <div v-else class="h-full min-h-0" :inert="saving">
      <AIWritingPanel :active="aiOpen" :models="aiModels" :model-i-d="ai.modelID.value" :phase="ai.phase.value" :instruction="ai.instruction.value" :messages="ai.messages.value" :proposal="ai.proposal.value" :error="ai.error.value" :can-undo="ai.snapshot.value !== null" :available="aiAvailable" :progress="ai.progress.value" :can-continue="!!ai.continuation.value"
        @select-model="ai.modelID.value = $event" @edit-instruction="ai.instruction.value = $event" @send="ai.send" @approve="ai.approve" @reject="ai.reject" @continue="ai.continueGeneration" @clear="resetAIOutline" @stop="ai.stop" @undo="undoAI" />
      </div>
    </FloatingAssistant>
  </div>
</template>

<style scoped>
.article-form {
  container: article-workspace / inline-size;
  overflow: hidden;
}
.article-save-bar {
  max-height: 35%;
  overflow-y: auto;
  padding: 2px;
}
.article-draft-notice {
  flex-shrink: 0;
  max-height: 25%;
  overflow-y: auto;
}
.article-workspace {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  grid-template-rows: minmax(0, 1fr);
  gap: 16px;
  flex: 1;
  min-height: 0;
  overflow: hidden;
}
.article-writing,
.article-properties {
  min-width: 0;
  min-height: 0;
  overflow-y: auto;
  scrollbar-gutter: stable;
}
.article-writing { overflow: hidden; }
.article-properties {
  display: none;
  padding: 3px;
}
.article-properties > * {
  flex-shrink: 0;
}
.article-form--properties .article-writing {
  display: none;
}
.article-form--properties .article-properties {
  display: flex;
}
@container article-workspace (min-width: 60rem) {
  .article-workspace {
    grid-template-columns: minmax(0, 1fr) 300px;
  }
  .article-writing,
  .article-form--properties .article-writing {
    display: block;
  }
  .article-properties { display: flex; }
  .article-properties-toggle { display: none; }
}
</style>
