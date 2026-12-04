<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, shallowRef, ref, useId, watch } from 'vue'
import { Annotation, Compartment, EditorState, Prec, Transaction } from '@codemirror/state'
import { EditorView, keymap, placeholder as cmPlaceholder } from '@codemirror/view'
import { history, historyKeymap, defaultKeymap, undo, redo, undoDepth, redoDepth, isolateHistory } from '@codemirror/commands'
import { markdown } from '@codemirror/lang-markdown'
import { defaultHighlightStyle, HighlightStyle, syntaxHighlighting } from '@codemirror/language'
import { tags } from '@lezer/highlight'
import { aiEditingField, setAIEditing, type AIEditorDecoration } from '@/utils/ai-editor-extension'
import type { MarkdownEditorPort } from '@/utils/markdown-editor-port'
import AppIcon from '@/components/common/AppIcon.vue'
import MarkdownRenderer from '@/components/common/MarkdownRenderer.vue'
import { useMarkdownEditor } from '@/composables/useMarkdownEditor'
import { useToast } from '@/composables/useToast'
import { uploadMedia } from '@/api/upload'
import ModalDialog from '@/components/common/ModalDialog.vue'
import { VIDEO_ACCEPT, isVideoFile, mediaValidationError, videoMarkdown, uploadLimitMB } from '@/utils/media'
import { useUploadPolicy } from '@/composables/useUploadPolicy'

const props = withDefaults(defineProps<{
  modelValue: string
  label?: string
  placeholder?: string
  disabled?: boolean
  maxlength?: number
  format?: 'text' | 'markdown'
  previewVisible?: boolean
  historyEpoch?: number
  streaming?: boolean
  fill?: boolean
}>(), {
  label: '文章正文',
  placeholder: '开始写作（支持 Markdown、代码块、$LaTeX$ 公式）…',
  format: 'markdown',
  previewVisible: true,
})
const emit = defineEmits<{ 'update:modelValue': [value: string]; 'uploading-change': [value: boolean] }>()
const port = shallowRef<MarkdownEditorPort | null>(null)
const content = computed({ get: () => props.modelValue, set: value => { if (port.value) port.value.setText(value); else emit('update:modelValue', value) } })
const inputID = useId()
const host = ref<HTMLElement | null>(null)
const editor = shallowRef<HTMLElement | null>(null)
let view: EditorView | null = null
let aiBefore: string | null = null
const historyScope = new Compartment()
let escapeTabUntil = 0
const editable = new Compartment()
const language = new Compartment()
const attributes = new Compartment()
const internalChange = Annotation.define<boolean>()
// Default URL highlighting is a fixed dark purple. Theme tokens keep links and
// image destinations readable in both themes, including live theme switches.
const editorHighlightStyle = HighlightStyle.define([
  ...defaultHighlightStyle.specs,
  { tag: tags.link, color: 'var(--accent)', textDecoration: 'underline' },
  { tag: tags.url, color: 'var(--accent)' },
])
let lastAIState: AIEditorDecoration | null = null
const followMeasureKey = {}
const preview = ref<HTMLDivElement | null>(null)
const scrollFollow = ref(true)
// Native scroll events arrive asynchronously, including those caused by us.
const expectedScroll = new WeakMap<HTMLElement, number>()

function syncScroll(source: HTMLElement | null) {
  const target = source === editor.value ? preview.value : editor.value
  if (!scrollFollow.value || props.format === 'text' || !source || !target) return
  // A hidden preview has no scroll viewport and must not move the editor.
  if (!source.clientHeight || !target.clientHeight) return
  const sourceRange = source.scrollHeight - source.clientHeight
  const targetRange = target.scrollHeight - target.clientHeight
  if (sourceRange <= 0 || targetRange <= 0) return
  const ratio = Math.max(0, Math.min(1, source.scrollTop / sourceRange))
  const nextTop = ratio * targetRange
  if (Math.abs(target.scrollTop - nextTop) < 1) return
  target.scrollTop = nextTop
  // Store the browser's rounded/clamped position to avoid feedback drift.
  expectedScroll.set(target, target.scrollTop)
}

function onPaneScroll(event: Event) {
  const source = event.currentTarget as HTMLElement
  const expected = expectedScroll.get(source)
  expectedScroll.delete(source)
  if (expected !== undefined && Math.abs(source.scrollTop - expected) < 1) return
  if (!props.streaming) syncScroll(source)
}

function toggleScrollFollow() {
  scrollFollow.value = !scrollFollow.value
  if (editor.value) expectedScroll.delete(editor.value)
  if (preview.value) expectedScroll.delete(preview.value)
  if (scrollFollow.value) syncScroll(editor.value)
}

const imageInput = ref<HTMLInputElement | null>(null)
const uploading = ref(false)
const videoDialog = ref(false)
const { policy: uploadPolicy } = useUploadPolicy(videoDialog)
const videoURL = ref('')
const videoError = ref('')
const videoInput = ref<HTMLInputElement | null>(null)
const uploadProgress = ref<number | null>(null)
let uploadController: AbortController | null = null
const videoInputID = useId()
function openVideoDialog() { videoURL.value = ''; videoError.value = ''; videoDialog.value = true }
function insertVideoURL() {
  if (!canEditMarkdown() || uploading.value) return
  try { insertAtCursor(videoMarkdown(videoURL.value.trim())); videoDialog.value = false }
  catch (error) { videoError.value = (error as Error).message }
}
function selectVideo(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (file) void uploadAndInsert(file)
}
const toast = useToast()
const {
  wrap, onTab, insertAtCursor,
  showEmoji, emojiTab, emojiData,
  activeDropdown, toggleDropdown,
  toolbar, onKeyDown, icons,
} = useMarkdownEditor(content, port)

const streamFollow = ref(true)
const hasAIWritten = ref(false)
const aiOutOfView = ref(false)
const visibilityMeasureKey = {}
watch(() => props.streaming, value => { if (value) { streamFollow.value = true; hasAIWritten.value = false } })

let disposed = false
onBeforeUnmount(() => {
  disposed = true
  uploadController?.abort()
  editor.value?.removeEventListener('scroll', onEditorScroll)
  view?.destroy(); view = null; port.value = null
  if (uploading.value) emit('uploading-change', false)
})

const canEditMarkdown = () => !props.disabled && props.format !== 'text'
async function uploadAndInsert(file: File) {
  if (!canEditMarkdown() || uploading.value) return
  const validation = mediaValidationError(file)
  if (validation) { if (videoDialog.value) videoError.value = validation; else toast.error(validation); return }
  const video = isVideoFile(file)
  videoError.value = ''
  uploadProgress.value = null
  uploadController = new AbortController()
  uploading.value = true
  emit('uploading-change', true)
  try {
    const { url } = await uploadMedia(file, {
      signal: uploadController.signal,
      onUploadProgress(event) { uploadProgress.value = event.total ? Math.round(event.loaded / event.total * 100) : null },
    })
    if (!disposed && canEditMarkdown()) {
      // Use the current selection so typing during upload is preserved.
      insertAtCursor(video ? videoMarkdown(url) : `\n![${file.name.replace(/[\[\]\\]/g, '\\$&')}](${url})\n`)
      if (video) videoDialog.value = false
    }
  } catch (error) {
    if (!disposed && !uploadController?.signal.aborted) {
      const message = (error as Error).message || '上传失败'
      if (videoDialog.value) videoError.value = message
      else toast.error(message)
    }
  } finally {
    uploadController = null
    uploading.value = false
    if (!disposed) emit('uploading-change', false)
  }
}
function insertImage(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (file) void uploadAndInsert(file)
}
function onPaste(event: ClipboardEvent) {
  if (props.disabled || props.format === 'text') return
  const item = Array.from(event.clipboardData?.items || []).find(item => item.type.startsWith('image/') || ['video/mp4', 'video/webm'].includes(item.type))
  const file = item?.getAsFile()
  if (!file) return
  event.preventDefault()
  void uploadAndInsert(file)
}

function onEditorScroll(event: Event) {
  onPaneScroll(event)
  updateAIVisibility()
}

function updateAIVisibility() {
  if (!view || !lastAIState) { aiOutOfView.value = false; return }
  const current = view
  current.requestMeasure({
    key: visibilityMeasureKey,
    read() {
      if (view !== current || !lastAIState || !current.scrollDOM.clientHeight) return false
      const point = current.coordsAtPos(Math.min(lastAIState.to, current.state.doc.length))
      if (!point) return true
      const rect = current.scrollDOM.getBoundingClientRect()
      return point.bottom < rect.top || point.top > rect.bottom
    },
    write(away) { aiOutOfView.value = !!lastAIState && away },
  })
}
function pauseStreamFollow() { if (props.streaming) streamFollow.value = false }
function followAIPosition() {
  if (!view || !lastAIState || !streamFollow.value) return
  const current = view, position = Math.min(lastAIState.to, current.state.doc.length)
  current.requestMeasure({
    key: followMeasureKey,
    read() {
      if (view !== current || !streamFollow.value || !lastAIState) return null
      const rect = current.scrollDOM.getBoundingClientRect()
      const coords = current.coordsAtPos(position)
      const line = current.lineBlockAt(position)
      const top = coords?.top ?? current.documentTop + line.top
      const bottom = coords?.bottom ?? current.documentTop + line.bottom
      return bottom > rect.bottom - 36 ? bottom - rect.bottom + 36 : top < rect.top + 24 ? top - rect.top - 24 : 0
    },
    write(delta) {
      if (delta === null || !streamFollow.value || view !== current) return
      // Scroll only this pane; scrollIntoView would also move its ancestors.
      current.scrollDOM.scrollTop += delta
      if (scrollFollow.value) syncScroll(current.scrollDOM)
    },
  })
}
function resumeStreamFollow() { streamFollow.value = true; followAIPosition() }
function onPreviewLayout() { if (props.streaming && streamFollow.value && scrollFollow.value) syncScroll(editor.value) }

function replaceText(text: string, origin: 'user' | 'ai' = 'user') {
  if (!view || text === view.state.doc.toString()) return
  const old = view.state.doc.toString()
  let from = 0, endOld = old.length, endNew = text.length
  while (from < endOld && from < endNew && old[from] === text[from]) from++
  while (endOld > from && endNew > from && old[endOld - 1] === text[endNew - 1]) { endOld--; endNew-- }
  view.dispatch({ changes: { from, to: endOld, insert: text.slice(from, endNew) }, annotations: [internalChange.of(true), ...(origin === 'ai' ? [Transaction.userEvent.of('input.type.ai')] : [])] })
}
function editConfig() { return [EditorState.readOnly.of(!!props.disabled), EditorView.editable.of(!props.disabled)] }
function accessibility() { return EditorView.contentAttributes.of({ id: inputID, 'aria-label': props.label, spellcheck: 'false' }) }
onMounted(() => {
  if (!host.value) return
  view = new EditorView({ parent: host.value, state: EditorState.create({ doc: props.modelValue, extensions: [
    historyScope.of(history()), keymap.of([...historyKeymap, ...defaultKeymap]), EditorView.lineWrapping, EditorState.lineSeparator.of('\n'),
    syntaxHighlighting(editorHighlightStyle), language.of(props.format === 'text' ? [] : markdown()),
    editable.of(editConfig()), attributes.of(accessibility()), cmPlaceholder(props.placeholder), aiEditingField,
    EditorState.transactionFilter.of(tr => {
      if (!tr.docChanged) return tr
      if (props.disabled && !tr.annotation(internalChange)) return []
      return props.maxlength && [...tr.newDoc.toString()].length > props.maxlength ? [] : tr
    }),
    Prec.high(EditorView.domEventHandlers({
      keydown(event, current) {
        if (event.key === 'Escape') { current.setTabFocusMode(2000); escapeTabUntil = Date.now() + 2000 }
        if (event.key === 'Tab' && Date.now() < escapeTabUntil) return false
        if (!props.disabled && props.format !== 'text') { if (event.key === 'Tab' && !current.state.facet(EditorState.readOnly)) onTab(event); else onKeyDown(event) }
        return event.defaultPrevented
      },
      paste(event) { onPaste(event); return event.defaultPrevented },
      drop(event) { const image = Array.from(event.dataTransfer?.files || []).find(file => file.type.startsWith('image/') || isVideoFile(file)); if (!image || !canEditMarkdown()) return false; event.preventDefault(); void uploadAndInsert(image); return true },
      blur() { showEmoji.value = false; return false },
    })),
    EditorView.updateListener.of(update => { if (update.docChanged) emit('update:modelValue', update.state.doc.toString()) }),
    EditorView.theme({ '&': { height: '100%', color: 'var(--text-primary)', backgroundColor: 'transparent' }, '.cm-scroller': { overflow: 'auto', scrollbarGutter: 'stable', overflowAnchor: 'none', overscrollBehavior: 'contain', fontFamily: 'var(--font-mono)', lineHeight: '1.75' }, '.cm-content': { padding: '16px', minHeight: '18rem', caretColor: 'var(--accent)', cursor: 'var(--editor-text-cursor)' }, '&.cm-focused': { outline: 'none' }, '.cm-cursor': { borderLeftColor: 'var(--accent)' }, '.cm-ai-range': { backgroundColor: 'color-mix(in srgb, var(--accent) 12%, transparent)' }, '.cm-ai-caret': { borderLeft: '2px solid var(--accent)', color: 'var(--accent)', fontSize: '11px', padding: '2px 6px', marginLeft: '2px', whiteSpace: 'nowrap' } }),
  ] }) })
  editor.value = view.scrollDOM
  editor.value.addEventListener('scroll', onEditorScroll, { passive: true })
  port.value = {
    getText: () => view?.state.doc.toString() || '',
    getSelection: () => ({ from: view?.state.selection.main.from || 0, to: view?.state.selection.main.to || 0 }),
    replaceRange(from, to, text, origin = 'user') { if (!view) return; if (origin === 'ai' && text.trim() && view.state.doc.sliceString(from, to) !== text) hasAIWritten.value = true; view.dispatch({ changes: { from, to, insert: text }, annotations: [internalChange.of(true), ...(origin === 'ai' ? [Transaction.userEvent.of('input.type.ai')] : [])] }) },
    setText: replaceText,
    setSelection(from, to) { if (view) view.dispatch({ selection: { anchor: Math.min(from, view.state.doc.length), head: Math.min(to, view.state.doc.length) } }) },
    focus: () => view?.focus(), undo: () => { if (view && !props.disabled) undo(view) }, redo: () => { if (view && !props.disabled) redo(view) },
    canUndo: () => !!view && undoDepth(view.state) > 0, canRedo: () => !!view && redoDepth(view.state) > 0,
    setAIState(state) {
      lastAIState = state
      updateAIVisibility()
      if (view) view.dispatch({ effects: setAIEditing.of(state) })
      followAIPosition()
    },
    beginAI() {
      if (view && aiBefore === null) {
        hasAIWritten.value = false
        aiBefore = view.state.doc.toString()
        view.dispatch({ effects: historyScope.reconfigure(history({ newGroupDelay: 300001, joinToEvent: () => true })), annotations: isolateHistory.of('full') })
      }
    },
    endAI() {
      if (!view || aiBefore === null) return
      aiBefore = null; lastAIState = null
      view.dispatch({ effects: [setAIEditing.of(null), historyScope.reconfigure(history())], annotations: isolateHistory.of('full') })
    },
  }
})
watch(() => props.modelValue, value => { if (view && value !== view.state.doc.toString()) replaceText(value, props.streaming ? 'ai' : 'user') })
watch(() => props.disabled, () => view?.dispatch({ effects: editable.reconfigure(editConfig()) }))
watch(() => props.format, value => view?.dispatch({ effects: language.reconfigure(value === 'text' ? [] : markdown()) }))
watch(() => props.label, () => view?.dispatch({ effects: attributes.reconfigure(accessibility()) }))
defineExpose({
  getText: () => port.value?.getText() || props.modelValue,
  getSelection: () => port.value?.getSelection() || { from: 0, to: 0 },
  replaceRange: (from: number, to: number, text: string, origin: 'user' | 'ai' = 'user') => port.value?.replaceRange(from, to, text, origin),
  setText: (text: string, origin: 'user' | 'ai' = 'user') => port.value?.setText(text, origin),
  setSelection: (from: number, to: number) => port.value?.setSelection(from, to),
  focus: () => port.value?.focus(), undo: () => port.value?.undo(), redo: () => port.value?.redo(),
  canUndo: () => port.value?.canUndo() || false, canRedo: () => port.value?.canRedo() || false,
  setAIState: (state: AIEditorDecoration | null) => port.value?.setAIState(state),
  beginAI: () => port.value?.beginAI(), endAI: () => port.value?.endAI(),
})

</script>

<template>
  <div class="card flex flex-col min-w-0 min-h-0" :class="{ 'markdown-editor--fill': fill, 'markdown-editor--single': !previewVisible }" :aria-busy="uploading">
    <ModalDialog v-model="videoDialog" title="插入视频" :description="uploadPolicy ? `粘贴视频直链，或上传 MP4、WebM 文件（最大 ${uploadLimitMB(uploadPolicy.video_max_size)}MB）。` : '粘贴视频直链，或上传 MP4、WebM 文件。文件大小按上传设置校验。'" :dismissible="!uploading">
      <form novalidate @submit.prevent="insertVideoURL">
        <label :for="videoInputID" class="block text-sm mb-2">视频直链</label>
        <input :id="videoInputID" v-model="videoURL" type="url" class="input w-full" placeholder="https://example.com/video.mp4" :disabled="disabled || uploading" :aria-invalid="!!videoError" :aria-describedby="videoError ? `${videoInputID}-error` : undefined" @input="videoError = ''" />
        <p v-if="videoError" :id="`${videoInputID}-error`" role="alert" class="mt-2 text-sm" style="color: var(--error, #ef4444)">{{ videoError }}</p>
        <div v-if="uploading" class="mt-4" role="status" aria-live="polite">
          <p class="text-sm mb-2">{{ uploadProgress === 100 ? '上传完成，正在保存…' : `正在上传${uploadProgress === null ? '…' : ` ${uploadProgress}%`}` }}</p>
          <progress class="w-full" :value="uploadProgress ?? undefined" max="100" aria-label="视频上传进度" />
        </div>
        <div class="flex flex-wrap justify-end gap-3 mt-5">
          <button v-if="uploading" type="button" class="btn btn-ghost" @click="uploadController?.abort()">取消上传</button>
          <template v-else>
            <button type="button" class="btn btn-ghost" @click="videoDialog = false">取消</button>
            <button type="button" class="btn btn-ghost" :disabled="disabled" @click="videoInput?.click()">上传本地视频</button>
            <button type="submit" class="btn btn-primary" :disabled="disabled || !videoURL.trim()">插入视频</button>
          </template>
        </div>
        <input ref="videoInput" type="file" :accept="VIDEO_ACCEPT" class="hidden" aria-label="上传 Markdown 视频" @change="selectVideo" />
      </form>
    </ModalDialog>
    <slot name="header" :input-id="inputID" />
    <fieldset v-if="format !== 'text'" :disabled="disabled" aria-label="Markdown 格式" class="flex flex-wrap items-center gap-0.5 px-3 py-2 border-b min-w-0" style="border-color: var(--border)">
      <template v-for="(b, i) in toolbar" :key="i">
        <span v-if="'sep' in b" class="w-px h-5 mx-0.5 shrink-0" style="background: var(--border)" />
        <!-- Dropdown button -->
        <div v-else-if="'options' in b" class="relative toolbar-dropdown-wrap shrink-0">
          <button
          type="button"
            class="w-8 h-8 rounded flex items-center justify-center hover:text-[var(--accent)] transition"
            :class="{ 'text-[var(--accent)]': activeDropdown === String(i) }"
            :aria-expanded="activeDropdown === String(i)"
            :title="b.title"
            :aria-label="b.title"
            style="color: var(--text-secondary)"
            @click.stop="toggleDropdown(String(i))"
          >
            <span v-html="b.icon" />
            <svg class="w-3 h-3 ml-0.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="m6 9 6 6 6-6"/></svg>
          </button>
          <div
            v-if="activeDropdown === String(i)"
            class="absolute top-full left-0 mt-1 py-1 rounded-lg shadow-lg z-50 glass whitespace-nowrap"
            style="min-width: 140px"
          >
            <button
              type="button"
              v-for="(opt, j) in b.options"
              :key="j"
              class="flex items-center gap-2 w-full text-left px-3 py-1.5 text-sm hover:bg-[var(--bg-tertiary)] transition"
              style="color: var(--text-primary)"
              @click="opt.act()"
            >
              <AppIcon v-if="opt.icon" :name="opt.icon" />
              {{ opt.label }}
            </button>
          </div>
        </div>
        <!-- Keep image and video insertion together in the media group. -->
        <template v-else-if="b.icon === icons.image">
          <button type="button" class="w-8 h-8 rounded flex items-center justify-center hover:text-[var(--accent)] transition shrink-0" :title="uploading ? '文件上传中…' : b.title" :aria-label="b.title" :disabled="uploading" style="color: var(--text-secondary)" @click="imageInput?.click()">
            <span v-html="b.icon" />
          </button>
          <button type="button" class="w-8 h-8 rounded flex items-center justify-center hover:text-[var(--accent)] transition shrink-0" aria-label="插入视频" title="插入视频" :disabled="uploading" style="color: var(--text-secondary)" @click="openVideoDialog"><AppIcon name="play" :size="16" /></button>
        </template>
        <!-- Regular button -->
        <button
          type="button"
          v-else
          class="w-8 h-8 rounded flex items-center justify-center hover:text-[var(--accent)] transition shrink-0"
          :disabled="b.disabled?.()"
          :class="{ 'opacity-40': b.disabled?.() }"
          :title="b.title"
          :aria-label="b.title"
          style="color: var(--text-secondary)"
          @click="b.act()"
        >
          <span v-html="b.icon" />
        </button>
      </template>
      <!-- emoji button -->
      <div class="relative toolbar-dropdown-wrap shrink-0">
        <button
          type="button"
          class="w-8 h-8 rounded flex items-center justify-center text-sm hover:text-[var(--accent)] transition"
          :class="{ 'text-[var(--accent)]': showEmoji }"
          title="插入表情"
          aria-label="插入表情"
          :aria-expanded="showEmoji"
          style="color: var(--text-secondary)"
          @click.stop="showEmoji = !showEmoji; activeDropdown = null"
        >
          <AppIcon name="smile" />
        </button>
        <div
          v-if="showEmoji"
          class="absolute top-full right-0 mt-1 p-2 rounded-lg shadow-lg z-50 glass"
          style="min-width: 260px"
        >
          <div class="flex gap-1 mb-2">
            <button
              type="button"
              v-for="(emojis, tab) in emojiData"
              :key="tab"
              class="px-2 py-1 text-xs rounded transition"
              :style="{ color: emojiTab === tab ? 'var(--accent)' : 'var(--text-secondary)', background: emojiTab === tab ? 'var(--bg-tertiary)' : 'transparent' }"
              @click="emojiTab = tab as any"
            >
              {{ emojis[0] }}
            </button>
          </div>
          <div class="grid grid-cols-10 gap-0.5">
            <button
              type="button"
              v-for="e in emojiData[emojiTab]"
              :key="e"
              class="w-7 h-7 rounded flex items-center justify-center hover:bg-[var(--bg-tertiary)] transition text-base"
              @click="wrap(e, '', ''); showEmoji = false"
            >
              {{ e }}
            </button>
          </div>
        </div>
      </div>
      <span class="flex-1" />
      <button
        type="button"
        class="w-8 h-8 rounded flex items-center justify-center shrink-0 cursor-pointer transition disabled:opacity-40 disabled:cursor-not-allowed"
        :class="scrollFollow ? 'text-[var(--accent)]' : 'text-[var(--text-secondary)] hover:text-[var(--accent)]'"
        aria-label="滚动跟随"
        :aria-pressed="scrollFollow"
        :title="scrollFollow ? '关闭滚动跟随' : '开启滚动跟随'"
        @click="toggleScrollFollow"
      >
        <AppIcon name="arrow-up-down" />
      </button>
      <span v-if="uploading" class="meta-mono shrink-0">文件上传中…</span>
      <input ref="imageInput" type="file" accept="image/*" class="hidden" aria-label="上传 Markdown 图片" @change="insertImage" />
    </fieldset>
    <button v-if="streaming && hasAIWritten && !streamFollow && aiOutOfView" type="button" class="btn btn-ghost text-xs" @click="resumeStreamFollow">回到生成位置</button>
    <div class="markdown-editor-body grid md:grid-cols-2 flex-1 min-h-0 overflow-hidden">
      <div ref="host" @wheel.passive="pauseStreamFollow" @touchstart.passive="pauseStreamFollow" @keydown="['PageUp', 'PageDown', 'Home', 'End', 'ArrowUp', 'ArrowDown'].includes($event.key) && pauseStreamFollow()" class="markdown-codemirror min-w-0 min-h-0 overflow-hidden border-r" style="border-color:var(--border)" />
      <div v-if="previewVisible" ref="preview" role="region" :aria-label="`${label}预览`" class="markdown-editor-preview min-w-0 p-4 overflow-y-auto hidden md:block" @scroll.passive="onPaneScroll" @wheel.passive="pauseStreamFollow" @touchstart.passive="pauseStreamFollow">
        <p v-if="format === 'text'" class="text-sm leading-7 whitespace-pre-wrap break-words">{{ content || '预览区' }}</p>
        <MarkdownRenderer v-else :content="content || '*预览区*'" :streaming="streaming" :animate="false" @layout-change="onPreviewLayout" />
      </div>
    </div>
    <p v-if="maxlength" class="px-4 py-2 text-xs border-t text-right" style="color:var(--text-secondary);border-color:var(--border)">{{ [...content].length }} / {{ maxlength }}</p>
  </div>
</template>

<style scoped>
.markdown-codemirror { height: 100%; min-height: 0; contain: inline-size; }
.markdown-editor-preview { min-height: 0; scrollbar-gutter: stable; overflow-anchor: none; overscroll-behavior: contain; contain: inline-size; }
.markdown-editor-preview :deep(table) { display: block; max-width: 100%; overflow-x: auto; }
.markdown-editor-preview :deep(.md-code), .markdown-editor-preview :deep(.math-block) { min-width: 0; max-width: 100%; overflow-x: auto; }
.markdown-editor--single .markdown-editor-body { grid-template-columns: minmax(0, 1fr) !important; }
.markdown-editor--fill {
  container: markdown-editor / inline-size;
  height: 100%;
  min-height: 0;
  flex-shrink: 0;
}
.markdown-editor--fill > fieldset,
.markdown-editor--fill > p,
.markdown-editor--fill > :first-child:not(.markdown-editor-body) {
  flex-shrink: 0;
}
.markdown-editor--fill .markdown-editor-body {
  grid-template-columns: minmax(0, 1fr);
}
.markdown-editor--fill .markdown-editor-preview {
  display: none;
}
@container markdown-editor (min-width: 40rem) {
  .markdown-editor--fill .markdown-editor-body {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .markdown-editor--fill .markdown-editor-preview {
    display: block;
  }
}
</style>
