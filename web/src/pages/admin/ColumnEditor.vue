<script setup lang="ts">
import FieldHelp from '@/components/common/FieldHelp.vue'
import { computed, nextTick, onBeforeUnmount, ref, useId, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { createColumn, getAdminColumn, getAdminColumnArticles, updateColumn } from '@/api/column'
import { uploadImage } from '@/api/upload'
import type { ColumnArticleEntry, ColumnInput, ColumnStatus } from '@/types/column'
import { ApiError } from '@/utils/request'
import { createColumnRequestGuard } from '@/utils/column-context'
import { createRandomSlug, isValidSlug, SLUG_CHARACTERS_HINT } from '@/utils/slug'
import { useConfirm } from '@/composables/useConfirm'
import { useToast } from '@/composables/useToast'
import { useTitle } from '@/composables/useTitle'
import { useUnsavedChanges } from '@/composables/useUnsavedChanges'
import ColumnArticleTransfer from '@/components/admin/ColumnArticleTransfer.vue'
import ColumnDescriptionEditor from '@/components/admin/ColumnDescriptionEditor.vue'
import AdminTabs from '@/components/admin/AdminTabs.vue'
import SlugInput from '@/components/common/SlugInput.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

const route = useRoute(), router = useRouter(), toast = useToast(), { confirm } = useConfirm()
const createdID = ref(''), pendingCreateSlug = ref('')
const id = computed(() => (route.params.id as string | undefined) || createdID.value || undefined)
const defaults = (): ColumnInput => ({ name: '', slug: '', cover: '', summary: '', description: '', description_format: 'markdown', kind: 'tutorial', status: 'draft', progress: 'ongoing', is_top: false, sort_order: 0 })
const form = ref<ColumnInput>(defaults()), metadataSnapshot = ref(JSON.stringify(form.value))
const loading = ref(false), loadError = ref(''), saveError = ref(''), nameError = ref(''), savingMeta = ref(false), uploading = ref(false)
const descriptionUploading = ref(false)
const savingAction = ref<ColumnStatus | null>(null)
const showProperties = ref(false)
const propertiesID = useId()
const summaryInput = ref<HTMLTextAreaElement | null>(null)
const summaryLength = computed(() => [...form.value.summary.trim()].length)
const summaryError = computed(() => summaryLength.value > 200 ? '摘要不能超过 200 个字符' : '')
const directoryBlocked = ref(false)
const directoryLoading = ref(false), directoryError = ref('')
const ids = ref<string[]>([]), baseIDs = ref('[]'), revision = ref(1), metadata = ref<Record<string, ColumnArticleEntry>>({})
const nameInput = ref<HTMLInputElement | null>(null), fileInput = ref<HTMLInputElement | null>(null)
const loadingText = ref('读取目录…'), moving = ref(false)
const guard = createColumnRequestGuard(), directoryGuard = createColumnRequestGuard()
const metadataDirty = computed(() => metadataSnapshot.value !== JSON.stringify(form.value))
const directoryDirty = computed(() => baseIDs.value !== JSON.stringify(ids.value))
const busy = computed(() => savingMeta.value || uploading.value || descriptionUploading.value)
const dirty = computed(() => !moving.value && !loading.value && (metadataDirty.value || directoryDirty.value))
useUnsavedChanges(dirty)

// 介绍与目录保留各自的修改标记，统一通过顶部存草稿／发布保存。
const TAB_KEYS = ['intro', 'directory'] as const
const activeTab = ref(typeof route.query.tab === 'string' && (TAB_KEYS as readonly string[]).includes(route.query.tab) ? route.query.tab : 'intro')
watch(activeTab, (key) => {
  if (route.query.tab !== key) void router.replace({ query: { ...route.query, tab: key } })
})
const descriptionDirty = computed(() => {
  if (loading.value || loadError.value) return false
  const saved = JSON.parse(metadataSnapshot.value) as ColumnInput
  return form.value.description !== saved.description || form.value.description_format !== saved.description_format
})
const tabItems = computed(() => [
  { key: 'intro', label: '专栏介绍', dirty: descriptionDirty.value },
  { key: 'directory', label: '文章目录', dirty: !loading.value && !loadError.value && directoryDirty.value },
])
function acceptMetadata(c: ColumnInput) {
  form.value = { name: c.name, slug: c.slug, cover: c.cover, summary: c.summary || '', description: c.description, description_format: c.description_format || 'text', kind: c.kind, status: c.status, progress: c.progress, is_top: c.is_top ?? false, sort_order: c.sort_order }
  metadataSnapshot.value = JSON.stringify(form.value)
}
async function loadDirectory(ask = false) {
  if (!id.value || directoryLoading.value || (ask && busy.value)) return
  if (ask && directoryDirty.value && !await confirm({ title: '重新加载目录', message: '重新加载会放弃尚未保存的目录修改。', confirmText: '重新加载', cancelText: '保留修改' })) return
  const columnID = id.value, token = directoryGuard.next()
  directoryLoading.value = true; directoryBlocked.value = false; directoryError.value = ''; loadingText.value = '读取目录…'
  try {
    const first = await getAdminColumnArticles(columnID, 1)
    const cached: Record<string, ColumnArticleEntry> = {}
    for (const entry of first.list) cached[entry.id] = entry
    const pages = Math.ceil(first.total / first.page_size)
    for (let p = 2; p <= pages; p++) {
      if (!directoryGuard.isCurrent(token)) return
      loadingText.value = `读取目录 ${p}/${pages}…`
      const next = await getAdminColumnArticles(columnID, p)
      if (next.revision !== first.revision) throw new Error('读取期间目录已变化，请重新加载。')
      for (const entry of next.list) cached[entry.id] = entry
    }
    if (!directoryGuard.isCurrent(token)) return
    metadata.value = cached; ids.value = [...first.article_ids]; baseIDs.value = JSON.stringify(ids.value); revision.value = first.revision
  } catch (e) { if (directoryGuard.isCurrent(token)) { directoryBlocked.value = true; directoryError.value = (e as Error).message || '目录读取失败' } }
  finally { if (directoryGuard.isCurrent(token)) directoryLoading.value = false }
}
async function load() {
  const token = guard.next(); moving.value = false; savingMeta.value = false; savingAction.value = null; saveError.value = ''; directoryGuard.invalidate(); directoryLoading.value = false; directoryBlocked.value = false; directoryError.value = ''; loadError.value = ''; loading.value = true
  useTitle().setTitle(id.value ? '编辑专栏' : '新建专栏')
  if (!id.value) { form.value = defaults(); metadataSnapshot.value = JSON.stringify(form.value); ids.value = []; baseIDs.value = '[]'; metadata.value = {}; loading.value = false; return }
  try { const c = await getAdminColumn(id.value); if (!guard.isCurrent(token)) return; acceptMetadata(c); await loadDirectory() }
  catch (e) { if (guard.isCurrent(token)) loadError.value = (e as Error).message || '专栏读取失败' }
  finally { if (guard.isCurrent(token)) loading.value = false }
}
async function saveColumn(status: ColumnStatus) {
  if (busy.value || loading.value || loadError.value) return
  nameError.value = ''; saveError.value = ''
  if (id.value && (directoryLoading.value || directoryBlocked.value)) {
    showProperties.value = false; activeTab.value = 'directory'
    saveError.value = '请先重新加载文章目录，再保存专栏。'
    return
  }
  if (!form.value.name.trim() || [...form.value.name.trim()].length > 120) { nameError.value = '请输入 1 至 120 个字符的专栏名称'; nameInput.value?.focus(); return }
  if (summaryError.value) { showProperties.value = true; await nextTick(); summaryInput.value?.focus(); return }
  if (!id.value && !isValidSlug(form.value.slug || '')) { saveError.value = SLUG_CHARACTERS_HINT; return }
  const existingID = id.value, submittedIDs = [...ids.value], token = guard.next()
  savingMeta.value = true; savingAction.value = status
  try {
    const { name, cover, summary, description, description_format, kind, progress, is_top } = form.value
    const payload = { name, cover, summary, description, description_format, kind, status, progress, is_top, article_ids: submittedIDs }
    if (!existingID && !form.value.slug?.trim() && !pendingCreateSlug.value) pendingCreateSlug.value = createRandomSlug()
    const saved = existingID
      ? await updateColumn(existingID, { ...payload, revision: revision.value })
      : await createColumn({ ...payload, sort_order: 0, slug: form.value.slug?.trim() || pendingCreateSlug.value })
    if (!guard.isCurrent(token)) return
    if (!existingID) createdID.value = saved.id
    acceptMetadata(saved)
    ids.value = submittedIDs; baseIDs.value = JSON.stringify(submittedIDs); revision.value = saved.revision
    directoryError.value = ''; directoryBlocked.value = false
    toast.success(status === 'draft' ? '专栏草稿及目录已保存' : '专栏及目录已发布')
    if (!existingID) {
      moving.value = true
      try { await router.push('/admin/columns') }
      catch { if (guard.isCurrent(token)) saveError.value = '专栏已保存，请通过顶部导航返回专栏管理。' }
    }
  } catch (e) {
    if (!guard.isCurrent(token)) return
    if (existingID && e instanceof ApiError && e.code === 40900) {
      directoryBlocked.value = true
      directoryError.value = '目录已被其他操作修改，本次专栏信息和目录均未保存。请重新加载目录后再保存。'
      showProperties.value = false; activeTab.value = 'directory'
    } else saveError.value = (e as Error).message || '专栏保存失败，修改已保留，请重试。'
  } finally {
    if (guard.isCurrent(token)) { moving.value = false; savingMeta.value = false; savingAction.value = null }
  }
}
function cacheArticles(entries: ColumnArticleEntry[]) { for (const item of entries) metadata.value[item.id] = item }
function setDirectory(next: string[]) { ids.value = next }
async function upload(event: Event) { const input = event.target as HTMLInputElement, file = input.files?.[0]; if (!file) return; uploading.value = true; try { form.value.cover = (await uploadImage(file)).url } catch (e) { saveError.value = (e as Error).message } finally { uploading.value = false; input.value = '' } }
watch(() => route.params.id, () => { createdID.value = ''; pendingCreateSlug.value = ''; void load() }, { immediate: true })
onBeforeUnmount(() => { guard.invalidate(); directoryGuard.invalidate() })
</script>

<template>
  <div class="flex flex-col gap-4 column-form min-h-0 flex-1" :class="{ 'column-form--properties': showProperties }">
    <LoadingSpinner v-if="loading" />
    <div v-else-if="loadError" class="card p-6 overflow-y-auto" role="alert"><p>{{ loadError }}</p><button type="button" class="btn btn-ghost mt-3" @click="load">重新读取</button></div>
    <template v-else>
      <form class="column-save-bar flex flex-wrap items-start gap-3 shrink-0" novalidate @submit.prevent="saveColumn('published')">
        <div class="flex-1 min-w-0 basis-full sm:basis-auto">
          <label for="column-name" class="sr-only">专栏名称</label>
          <input id="column-name" ref="nameInput" v-model="form.name" :readonly="busy" class="w-full min-w-0 bg-transparent outline-none font-display text-2xl py-2" style="color:var(--text-primary)" maxlength="120" placeholder="专栏名称…" @input="nameError = ''" :aria-invalid="!!nameError" :aria-describedby="nameError ? 'column-name-error' : undefined" />
          <p v-if="nameError" id="column-name-error" class="text-sm mt-1" role="alert">{{ nameError }}</p>
        </div>
        <button type="button" class="column-properties-toggle btn btn-ghost min-h-10 self-center" :aria-expanded="showProperties" :aria-controls="propertiesID" @click="showProperties = !showProperties">{{ showProperties ? '返回编辑' : '专栏属性' }}</button>
        <button type="button" class="btn btn-ghost min-h-10 shrink-0 self-center" :disabled="busy || directoryLoading || directoryBlocked" @click="saveColumn('draft')">{{ savingAction === 'draft' ? '保存中…' : '存草稿' }}</button>
        <button type="submit" class="btn btn-primary min-h-10 shrink-0 self-center" :disabled="busy || directoryLoading || directoryBlocked">{{ savingAction === 'published' ? '发布中…' : '发布' }}</button>
      </form>
      <p v-if="saveError" role="alert" class="text-sm shrink-0 max-h-20 overflow-y-auto break-words">{{ saveError }}</p>
      <div v-if="directoryBlocked && (activeTab !== 'directory' || showProperties)" role="alert" class="flex flex-wrap items-center gap-2 text-sm shrink-0">
        <span>文章目录尚未准备好，暂时无法保存专栏。</span>
        <button type="button" class="btn btn-ghost text-xs" @click="showProperties = false; activeTab = 'directory'">查看目录问题</button>
      </div>
      <div class="column-workspace">
        <AdminTabs v-model="activeTab" bare fill label="专栏编辑分区" id-prefix="column" :tabs="tabItems" class="column-content-tabs min-w-0">
          <template #intro>
            <ColumnDescriptionEditor v-model="form.description" :format="form.description_format" :disabled="savingMeta || uploading" @uploading-change="descriptionUploading = $event" @update:format="form.description_format = $event" />
          </template>
          <template #directory>
            <section class="column-directory-panel card p-4 sm:p-5 min-w-0" aria-labelledby="column-directory-heading">
              <div class="flex flex-wrap justify-between items-center gap-3 mb-4"><h2 id="column-directory-heading" class="font-display text-lg">文章目录</h2><p class="text-sm" style="color:var(--text-secondary)">已选 {{ ids.length }} 篇</p></div>
              <div v-if="directoryError" role="alert" class="border rounded-lg p-4 mb-4"><p class="text-sm">{{ directoryError }}</p><button type="button" class="btn btn-ghost mt-2" :disabled="busy || directoryLoading" @click="loadDirectory(true)">重新加载目录</button></div>
              <p v-if="directoryLoading" class="text-sm mb-3" role="status">{{ loadingText }}</p>
              <ColumnArticleTransfer fill :model-value="ids" :entries="metadata" :disabled="busy || directoryLoading || directoryBlocked" :directory-loading="directoryLoading" @update:model-value="setDirectory" @cache="cacheArticles" />
            </section>
          </template>
        </AdminTabs>
        <aside :id="propertiesID" aria-label="专栏属性" class="column-properties min-w-0">
          <fieldset :disabled="busy" class="flex flex-col gap-4 min-w-0">
            <legend class="sr-only">专栏属性</legend>
            <div class="card p-4">
              <label for="column-cover" class="block meta-mono mb-2">封面图</label>
              <button type="button" class="relative w-full aspect-video rounded-md overflow-hidden border border-dashed flex items-center justify-center" style="border-color:var(--border)" :aria-label="form.cover ? '更换专栏封面' : '上传专栏封面'" @click="fileInput?.click()">
                <img v-if="form.cover" :src="form.cover" alt="专栏封面预览" class="w-full h-full object-cover" />
                <span v-else class="meta-mono">{{ uploading ? '上传中…' : '点击上传封面' }}</span>
              </button>
              <input ref="fileInput" type="file" accept="image/*" class="hidden" aria-label="选择专栏封面" @change="upload" />
              <div class="flex items-center gap-2 mt-2"><input id="column-cover" v-model="form.cover" class="input text-xs font-mono min-w-0 flex-1" maxlength="2048" placeholder="输入图片 URL 或上传" /><button v-if="form.cover" type="button" class="btn btn-ghost text-xs shrink-0 px-2" @click="form.cover = ''">移除</button></div>
            </div>
            <div class="card p-4"><SlugInput v-model="form.slug!" :readonly="!!id" resource-label="专栏" /></div>
            <div class="card p-4">
              <div class="flex items-center justify-between gap-3 mb-2">
                <div class="flex items-center gap-1"><label for="column-summary" class="meta-mono">摘要</label><FieldHelp label="摘要" description-id="column-summary-help" text="用于专栏卡片和搜索摘要，可留空，不会自动截取介绍。" /></div>
                <span class="text-xs tabular-nums" style="color:var(--text-secondary)">{{ summaryLength }} / 200</span>
              </div>
              <textarea id="column-summary" ref="summaryInput" v-model="form.summary" rows="4" class="input text-sm resize-none" placeholder="简要说明专栏主题与适合的读者…" :aria-invalid="!!summaryError" :aria-describedby="summaryError ? 'column-summary-help column-summary-error' : 'column-summary-help'" />
              <p v-if="summaryError" id="column-summary-error" role="alert" class="text-xs mt-2">{{ summaryError }}</p>
            </div>
            <div class="card p-4 space-y-3">
              <div><label for="column-kind" class="block meta-mono mb-2">专栏类型</label><select id="column-kind" v-model="form.kind" class="input text-sm"><option value="tutorial">系列教程</option><option value="collection">主题合集</option></select></div>
              <div v-if="form.kind === 'tutorial'"><label for="column-progress" class="block meta-mono mb-2">连载状态</label><select id="column-progress" v-model="form.progress" class="input text-sm"><option value="ongoing">连载中</option><option value="completed">已完结</option></select></div>
            </div>
            <div class="card p-4 flex flex-col gap-3">
              <label class="flex items-center justify-between gap-3 text-sm">
                <span class="meta-mono">置顶</span>
                <input v-model="form.is_top" type="checkbox" class="accent-[var(--accent)]" />
              </label>
              <div class="flex items-center justify-between gap-3 text-sm">
                <span class="meta-mono">状态</span>
                <span class="tag-chip">{{ form.status === 'published' ? '已发布' : '草稿' }}</span>
              </div>
            </div>
          </fieldset>
        </aside>
      </div>
    </template>
  </div>
</template>

<style scoped>
.column-form {
  container: column-workspace / inline-size;
  overflow: hidden;
}
.column-save-bar {
  max-height: 35%;
  overflow-y: auto;
  padding: 2px;
}
.column-workspace {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  grid-template-rows: minmax(0, 1fr);
  gap: 16px;
  flex: 1;
  min-height: 0;
  overflow: hidden;
}
.column-content-tabs {
  --admin-tabs-height: 100%;
}
.column-properties {
  display: none;
  min-height: 0;
  overflow-y: auto;
  scrollbar-gutter: stable;
  padding: 3px;
}
.column-form--properties .column-content-tabs {
  display: none;
}
.column-form--properties .column-properties {
  display: block;
}
.column-directory-panel {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 28rem;
}
.column-directory-panel > :not(.column-transfer) {
  flex-shrink: 0;
}
@container column-workspace (min-width: 60rem) {
  .column-workspace {
    grid-template-columns: minmax(0, 1fr) 300px;
    grid-template-rows: minmax(0, 1fr);
    align-content: stretch;
    overflow: hidden;
  }
  .column-content-tabs,
  .column-form--properties .column-content-tabs {
    display: flex;
  }
  .column-properties {
    display: block;
  }
  .column-properties-toggle {
    display: none;
  }
}
</style>
