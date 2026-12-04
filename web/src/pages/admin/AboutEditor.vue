<script setup lang="ts">
import AIWritingPanel from '@/components/admin/AIWritingPanel.vue'
import FloatingAssistant from '@/components/common/FloatingAssistant.vue'
import { useArticleAIChat } from '@/composables/useArticleAIChat'
import { useArticleSaveBarrier } from '@/composables/useArticleSaveBarrier'
import { useConfirm } from '@/composables/useConfirm'
import { getAIModels } from '@/api/ai'
import type { AIModelOption } from '@/types/ai'
import type { MarkdownEditorPort } from '@/utils/markdown-editor-port'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import MarkdownEditor from '@/components/common/MarkdownEditor.vue'
import { getAdminSiteConfig } from '@/api/site-config'
import { useAuthStore } from '@/stores/auth'
import { useSiteConfigStore } from '@/stores/siteConfig'
import { useTitle } from '@/composables/useTitle'
import { useToast } from '@/composables/useToast'
import { useUnsavedChanges } from '@/composables/useUnsavedChanges'

const site = useSiteConfigStore()
const auth = useAuthStore()
const toast = useToast()
const { setTitle } = useTitle()
const content = ref('')
const savedContent = ref('')
const loading = ref(true)
const saving = ref(false)
const uploading = ref(false)
const loadError = ref('')
const saveError = ref('')
const savedAt = ref('')
const draftKey = 'blog-draft-about'
const dirty = computed(() => auth.isLoggedIn && !loading.value && !loadError.value && content.value !== savedContent.value)
const pending = computed(() => auth.isLoggedIn && (saving.value || uploading.value))
const { confirm } = useConfirm()
const aiOpen = ref(false)
const markdownEditor = ref<MarkdownEditorPort | null>(null)
const aiModels = ref<AIModelOption[]>([])
const aiAvailable = ref(false)
const saveBarrier = useArticleSaveBarrier()
const ai = useArticleAIChat({
  documentKind: 'about',
  articleKey: ref('site-about'),
  document: computed({ get: () => ({ title: '', summary: '', content: content.value }), set: value => { content.value = value.content } }),
  editor: markdownEditor,
  canStart: () => auth.isLoggedIn && !loading.value && !loadError.value && !saving.value && !uploading.value,
  prepareGeneration: async () => { clearTimers(); await saveBarrier.prepareGeneration() },
})
const aiLocked = computed(() => ai.isFieldLocked('content'))
const aiGenerating = computed(() => aiLocked.value && ['preparing', 'generating'].includes(ai.phase.value))
useUnsavedChanges(computed(() => dirty.value || ai.busy.value || ai.needsExplicitSave.value), pending)
let disposed = false
let modelsRequest = 0
watch(aiOpen, async open => {
  if (!open) return
  const request = ++modelsRequest
  try {
    const result = await getAIModels()
    if (disposed || request !== modelsRequest) return
    aiModels.value = result.models || []
    aiAvailable.value = result.enabled && aiModels.value.length > 0
    if (!ai.modelID.value && aiAvailable.value) ai.modelID.value = result.default_model_id
    else if (!ai.busy.value && !aiModels.value.some(model => model.id === ai.modelID.value)) ai.modelID.value = ''
  } catch { if (!disposed && request === modelsRequest) aiAvailable.value = false }
})
async function clearAIConversation() {
  if (await confirm({ title: '开始新对话', message: '清空对话和待确认方案，保留关于页内容与本次修改快照。', confirmText: '开始新对话' })) ai.clearConversation()
}
async function undoAI() {
  if (await confirm({ title: '撤销本次 AI 修改', message: '恢复修改前的关于页正文，后续手动修改也会被覆盖。', confirmText: '恢复原文' })) await ai.undo()
}
let draftTimer = 0
let serverTimer = 0

function clearTimers() {
  window.clearTimeout(draftTimer)
  window.clearTimeout(serverTimer)
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const config = await getAdminSiteConfig()
    content.value = config.about_content || ''
    savedContent.value = content.value
  } catch (error) {
    loadError.value = (error as Error).message || '关于页读取失败，请重试'
  } finally {
    loading.value = false
  }
}

async function save(automatic = false) {
  if (loading.value || saving.value || uploading.value || loadError.value || !auth.isLoggedIn || aiLocked.value || (automatic && saveBarrier.blockAutomaticSave.value)) return
  clearTimers()
  saving.value = true
  saveError.value = ''
  const snapshot = content.value
  // Keep recovery data even when an immediate manual save cancels the draft debounce.
  try { localStorage.setItem(draftKey, JSON.stringify({ about_content: snapshot })) }
  catch { /* The unsaved-change guard still protects edits if storage is unavailable. */ }
  try {
    // This page owns only the about content; profile fields are saved in the personal center.
    await saveBarrier.trackSave(site.updateConfig({ about_content: snapshot }))
    savedContent.value = snapshot
    savedAt.value = new Date().toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
    if (content.value === snapshot) {
      try { localStorage.removeItem(draftKey) }
      catch { /* The server save has already succeeded. */ }
    }
    if (!automatic) {
      ai.markSaved()
      saveBarrier.markExplicitSaveSucceeded()
      toast.success('关于页已保存')
    }
  } catch (error) {
    saveError.value = (error as Error).message || '保存失败，请重试'
    if (!automatic) toast.error(saveError.value)
  } finally {
    saving.value = false
  }
}

watch([content, uploading, aiLocked, saveBarrier.blockAutomaticSave], () => {
  clearTimers()
  if (!dirty.value || aiLocked.value) return
  draftTimer = window.setTimeout(() => {
    try { localStorage.setItem(draftKey, JSON.stringify({ about_content: content.value })) }
    catch { /* Server saving and the unsaved-change guard remain available. */ }
  }, 1000)
  if (!uploading.value && !saveBarrier.blockAutomaticSave.value) serverTimer = window.setTimeout(() => { void save(true) }, 30000)
})

function onGlobalSave(event: KeyboardEvent) {
  if (!event.isComposing && (event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 's') {
    event.preventDefault()
    void save()
  }
}

onMounted(() => {
  setTitle('关于页')
  void load()
  window.addEventListener('keydown', onGlobalSave)
})
onBeforeUnmount(() => {
  disposed = true
  clearTimers()
  window.removeEventListener('keydown', onGlobalSave)
})
</script>

<template>
  <div class="about-form flex flex-col gap-4 min-w-0 min-h-0 flex-1 overflow-hidden">
    <AdminToolbar class="about-save-bar shrink-0" label="关于页编辑操作">
      <p class="text-sm" style="color: var(--text-secondary)" role="status">
        {{ loading ? '正在读取关于页…' : loadError ? '关于页读取失败' : uploading ? '文件上传中…' : saveError ? '保存失败，请重试' : dirty ? (saveBarrier.blockAutomaticSave.value ? '有未保存修改' : '有未保存修改，将自动保存') : savedAt ? `已保存 ${savedAt}` : '所有修改已保存' }}
      </p>
      <template #actions>
        <button type="button" class="btn btn-primary relative" :disabled="loading || saving || uploading || !!loadError || aiLocked" :aria-busy="saving" @click="save()">
          <span :class="{ invisible: saving }">保存</span>
          <span v-if="saving" class="absolute inset-0 flex items-center justify-center">保存中…</span>
        </button>
      </template>
    </AdminToolbar>
    <LoadingSpinner v-if="loading" />
    <section v-else-if="loadError" class="card p-5 min-h-0 overflow-y-auto" role="alert">
      <p>{{ loadError }}</p>
      <button type="button" class="btn btn-ghost mt-3" @click="load">重新加载</button>
    </section>
    <template v-else>
      <p v-if="saveError" class="about-save-error card p-4 text-sm shrink-0 overflow-y-auto" role="alert">{{ saveError }}</p>
      <div class="flex-1 min-w-0 min-h-0 overflow-hidden">
        <MarkdownEditor ref="markdownEditor" fill v-model="content" label="关于页内容" placeholder="使用 Markdown 编写关于页面的详细内容…" :disabled="saving || aiLocked" :streaming="aiGenerating" @uploading-change="uploading = $event" />
      </div>
    </template>
    <FloatingAssistant v-model="aiOpen" title="AI 创作" :busy="ai.busy.value" @stop="ai.stop">
      <LoadingSpinner v-if="loading" label="读取关于页中" />
      <div v-else-if="loadError" class="p-4 text-sm" role="alert">关于页尚未读取成功，请先重新加载。</div>
      <div v-else class="h-full min-h-0" :inert="saving">
        <AIWritingPanel document-kind="about" :active="aiOpen" :models="aiModels" :model-i-d="ai.modelID.value" :phase="ai.phase.value" :instruction="ai.instruction.value" :messages="ai.messages.value" :proposal="ai.proposal.value" :error="ai.error.value" :can-undo="ai.snapshot.value !== null" :available="aiAvailable" :progress="ai.progress.value" :can-continue="!!ai.continuation.value"
          @select-model="ai.modelID.value = $event" @edit-instruction="ai.instruction.value = $event" @send="ai.send" @approve="ai.approve" @reject="ai.reject" @continue="ai.continueGeneration" @clear="clearAIConversation" @stop="ai.stop" @undo="undoAI" />
      </div>
    </FloatingAssistant>
  </div>
</template>

<style scoped>
.about-save-bar { max-height: 35%; overflow-y: auto; }
.about-save-error { max-height: 25%; }
</style>
