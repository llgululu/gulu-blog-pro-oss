import { computed, onBeforeUnmount, ref, shallowRef, watch, type Ref } from 'vue'
import { useChat } from '@ai-sdk/vue'
import { createArticleAITransport } from '@/api/ai-editor'
import { resolveEdit, type ContinuationView, type ApprovalView, type ArticleAIMessage, type ArticleDocument, type ArticleEdit, type ArticleField, type EditorChatRequest, type EditorEditEvent, type EditorPhase } from '@/types/ai-editor'
import type { MarkdownEditorPort } from '@/utils/markdown-editor-port'

export function useArticleAIChat(options: { documentKind?: 'article' | 'about'; articleKey: Ref<string>; document: Ref<ArticleDocument>; editor: Ref<MarkdownEditorPort | null>; canStart: () => boolean; prepareGeneration: () => Promise<void> }) {
  const phase = ref<EditorPhase>('idle'), modelID = ref(''), error = ref(''), instruction = ref('')
  const proposal = shallowRef<ApprovalView | null>(null), snapshot = shallowRef<Partial<ArticleDocument> | null>(null)
  const continuation = shallowRef<ContinuationView | null>(null)
  const continuationMatches = (value: ContinuationView) => Object.entries(value.expectedFields).every(([field, text]) => options.document.value[field as ArticleField] === text)
  const needsExplicitSave = ref(false)
  const lockedFields = ref<ArticleField[]>([])
  const isFieldLocked = (field: ArticleField) => lockedFields.value.includes(field)
  const fieldStatus = ref<Partial<Record<ArticleField, string>>>({}), progress = ref('')
  const busy = computed(() => ['thinking','preparing','generating'].includes(phase.value))
  let sessionID = crypto.randomUUID(), activeID = '', articleKey = options.articleKey.value, approvalDocument = '', requestDocument = ''
  let targets: ArticleEdit[] = [], generation = 0, disposed = false, timer = 0
  let ranges = new Map<string, { from: number; to: number }>()
  let current: { edit: ArticleEdit; from: number; to: number; text: string; base: string; applied: boolean } | null = null
  let completedEdits = new Set<string>()
  let executingApproval: ApprovalView | null = null
  let receivedCompletion = false
  const documentCopy = (): ArticleDocument => ({ ...options.document.value })
  const docKey = () => JSON.stringify(documentCopy())
  function setField(field: ArticleField, text: string) {
    options.document.value = { ...options.document.value, [field]: text }
  }
  function flush() {
    window.clearTimeout(timer); timer = 0
    if (!current || !current.text.trim()) return
    const value = current.base.slice(0, current.from) + current.text + current.base.slice(current.to)
    if (current.edit.field === 'content') {
      if ([...value].length > 50000) throw new Error('正文已达到 50,000 字符，请缩小修改范围')
      const editor = options.editor.value
      if (!editor) throw new Error('正文编辑器尚未就绪')
      const end = current.applied ? current.from + (editor.getText().length - current.base.length + current.to - current.from) : current.to
      editor.replaceRange(current.from, end, current.text, 'ai')
      editor.setAIState({ from: current.from, to: current.from + current.text.length, label: 'AI 正在修改' })
    } else setField(current.edit.field, value)
    current.applied = true
    needsExplicitSave.value = true
  }
  function finishEditing() {
    try { flush() } finally {
      options.editor.value?.endAI(); options.editor.value?.setAIState(null)
      current = null; fieldStatus.value = {}; lockedFields.value = []
    }
  }
  function onEdit(event: EditorEditEvent) {
    if (event.requestID !== activeID || phase.value !== 'generating' || !executingApproval || event.toolCallID !== executingApproval.toolCallID) return
    const edit = targets.find(edit => edit.id === event.editID)
    if (!edit || edit.field !== event.field || completedEdits.has(edit.id)) throw new Error('编辑事件与已确认方案不一致')
    if (event.stage === 'start') {
      if (current) throw new Error('上一次范围修改尚未结束')
      if (!event.edit || JSON.stringify(event.edit) !== JSON.stringify(edit)) throw new Error('编辑目标已变化')
      const range = ranges.get(edit.id); if (!range) throw new Error('编辑目标已失效')
      current = { edit, ...range, text: '', base: options.document.value[edit.field], applied: false }
      fieldStatus.value = { ...fieldStatus.value, [edit.field]: 'AI 正在修改' }
      progress.value = `正在修改${({ title: '标题', summary: '摘要', content: '正文' })[edit.field]}`
      if (edit.field === 'content') options.editor.value?.setAIState({ ...range, label: 'AI 正在修改' })
    } else {
      if (!current || current.edit.id !== edit.id) throw new Error('缺少编辑开始事件')
      if (event.stage === 'delta') {
        current.text += event.text || ''
        if (!timer) timer = window.setTimeout(() => { try { flush() } catch (cause) { error.value = (cause as Error).message; stop(); phase.value = 'failed' } }, 40)
      } else if (event.stage === 'end') {
        flush(); if (!current.applied) throw new Error('模型没有返回有效修改')
        completedEdits.add(edit.id); current = null; fieldStatus.value = {}; options.editor.value?.setAIState(null)
      } else if (event.stage === 'pause') {
        flush(); if (!current.applied) throw new Error('尚无可继续的正文')
        current = null; fieldStatus.value = {}; options.editor.value?.setAIState(null)
      } else { flush(); throw new Error(event.text || '本次修改未完整结束') }
    }
  }
  const chat = useChat<ArticleAIMessage>({
    transport: createArticleAITransport({ endpoint: '/api/admin/ai/chat', onAuthLost: () => stop() }),
    onData(part) {
      if (disposed || !activeID) return
      if (part.type === 'data-ai-complete' && part.data.requestID === activeID) receivedCompletion = true
      else if (part.type === 'data-ai-continuation' && part.data.requestID === activeID) {
        if (!continuationMatches(part.data)) throw new Error('续写内容与当前文档不一致，请重新协商')
        continuation.value = part.data
      }
      else if (part.type === 'data-ai-edit') onEdit(part.data)
      else if (part.type === 'data-ai-proposal' && part.data.requestID === activeID) {
        if (docKey() !== requestDocument) { error.value = '文章在分析期间已变化，请重新协商'; return }
        proposal.value = part.data; approvalDocument = requestDocument
      }
    },
    onError(cause) { if (!activeID) return; error.value = cause.message; phase.value = 'failed' },
  })
  const messages = chat.messages
  async function request(action: EditorChatRequest['action']) {
    if (busy.value || !options.canStart() || !modelID.value || disposed) return
    const resume = continuation.value
    const modifying = action === 'approve' || action === 'continue'
    const approved: ApprovalView | null = action === 'continue' && resume ? { requestID: resume.requestID, approvalID: '', toolCallID: resume.toolCallID, documentHash: '', proposal: { summary: '继续已确认修改', edits: resume.edits.map(item => item.edit) } } : proposal.value
    if (action === 'continue' && (!resume || !continuationMatches(resume))) { continuation.value = null; error.value = '续写内容已变化，请重新协商'; return }
    if ((action === 'approve' || action === 'reject') && (!approved || docKey() !== approvalDocument)) { proposal.value = null; error.value = '文章已变化，请重新协商'; return }
    if (action === 'message' && !instruction.value.trim()) return
    chat.clearError(); error.value = ''; const ticket = ++generation
    receivedCompletion = false
    activeID = crypto.randomUUID(); articleKey = options.articleKey.value
    const text = action === 'message' ? instruction.value.trim() : action === 'continue' ? '继续生成剩余内容。' : action === 'approve' ? '确认此方案，开始修改。' : '取消此方案。'
    if (modifying) lockedFields.value = [...new Set(approved!.proposal.edits.map(edit => edit.field))]
    phase.value = modifying ? 'preparing' : 'thinking'
    try {
      if (modifying) {
        await options.prepareGeneration()
        if (ticket !== generation || disposed) return
        if (!options.canStart() || (action === 'approve' ? docKey() !== approvalDocument : !resume || !continuationMatches(resume))) throw new Error('文章状态已变化，请重新协商')
        targets = approved!.proposal.edits
        ranges = action === 'continue' ? new Map(resume!.edits.map(item => [item.edit.id, { from: item.from, to: item.to }])) : new Map(targets.map(edit => [edit.id, resolveEdit(options.document.value[edit.field], edit)]))
        completedEdits = new Set(); if (action === 'approve') snapshot.value = Object.fromEntries([...new Set(targets.map(edit => edit.field))].map(field => [field, options.document.value[field]]))
        executingApproval = approved; needsExplicitSave.value = true
        if (isFieldLocked('content')) options.editor.value?.beginAI()
        phase.value = 'generating'
      }
      proposal.value = null; continuation.value = null
      requestDocument = docKey()
      const selection = options.editor.value?.getSelection()
      const body: EditorChatRequest = { documentKind: options.documentKind, action, sessionID, articleKey, requestID: activeID, modelID: modelID.value, document: documentCopy(), instruction: action === 'message' ? text : '', approvalID: approved?.approvalID || '', continuationID: action === 'continue' ? resume!.id : '', selection: selection && selection.to > selection.from ? { ...selection, text: options.document.value.content.slice(selection.from, selection.to) } : null }
      if (action === 'message') instruction.value = ''
      await chat.sendMessage({ text }, { body: { ...body } })
      if (ticket !== generation || disposed) return
      const failed = !!chat.error.value || (phase.value as EditorPhase) === 'failed'
      if (!receivedCompletion && !failed) throw new Error('连接在完成前结束；已保留现有内容，请检查后重试')
      if (!failed) phase.value = continuation.value ? 'paused' : modifying ? (completedEdits.size === targets.length ? 'completed' : 'failed') : 'idle'
      if (modifying && phase.value === 'failed' && !error.value) error.value = '连接结束，修改尚未全部完成；已保留现有内容'
    } catch (cause) {
      if (ticket === generation) { error.value = (cause as Error).message; phase.value = 'failed' }
    } finally {
      if (ticket === generation) {
        try { finishEditing() } catch (cause) { error.value = (cause as Error).message; phase.value = 'failed' }
        activeID = ''; executingApproval = null
      }
    }
  }
  function stop() {
    if (!busy.value && !activeID) return
    ++generation
    void chat.stop()
    phase.value = 'stopped'
    try { finishEditing() } catch (cause) { error.value = (cause as Error).message }
    activeID = ''; executingApproval = null; progress.value = '已停止，现有修改已保留'
  }
  async function applyUndoSnapshot(values: Partial<ArticleDocument>): Promise<void> {
    if (busy.value || !options.canStart()) return
    lockedFields.value = Object.keys(values) as ArticleField[]
    const ticket = ++generation; phase.value = 'preparing'
    try {
      await options.prepareGeneration()
      if (ticket !== generation || disposed) return
      if (!options.canStart()) throw new Error('文章状态已变化，请稍后撤销')
      if (values.content !== undefined && !options.editor.value) throw new Error('正文编辑器尚未就绪，请重试')
      for (const field of Object.keys(values) as ArticleField[]) {
        if (field === 'content') options.editor.value!.setText(values[field]!, 'user')
        else setField(field, values[field]!)
      }
      needsExplicitSave.value = true; phase.value = 'stopped'
    } catch (cause) { error.value = (cause as Error).message; phase.value = 'failed' }
    finally { if (ticket === generation) lockedFields.value = [] }
  }
  async function undo() { if (snapshot.value) { continuation.value = null; await applyUndoSnapshot(snapshot.value) } }
  function markSaved() { needsExplicitSave.value = false }
  function clearConversation() { if (busy.value) return; sessionID = crypto.randomUUID(); messages.value = []; proposal.value = null; continuation.value = null; instruction.value = ''; error.value = '' }
  function reset() { stop(); clearConversation(); phase.value = 'idle'; snapshot.value = null; needsExplicitSave.value = false; disposed = false }
  function dispose() { stop(); disposed = true; window.clearTimeout(timer); window.removeEventListener('beforeunload', stop) }
  watch(options.document, () => {
    if (!busy.value && continuation.value && !continuationMatches(continuation.value)) { continuation.value = null; error.value = '待续写内容已修改，请重新提出要求' }
    if (!busy.value && proposal.value && docKey() !== approvalDocument) { proposal.value = null; error.value = '文章已修改，原方案已失效，请补充要求重新协商' }
  }, { deep: true, flush: 'sync' })
  watch(modelID, () => { proposal.value = null; continuation.value = null })
  watch(options.articleKey, () => { stop(); clearConversation() })
  window.addEventListener('beforeunload', stop); onBeforeUnmount(dispose)
  return { phase, modelID, error, instruction, proposal, continuation, snapshot, needsExplicitSave, lockedFields, isFieldLocked, fieldStatus, progress, messages, busy, send: () => request('message'), approve: () => request('approve'), reject: () => request('reject'), continueGeneration: () => request('continue'), stop, undo, markSaved, clearConversation, reset, dispose }
}
