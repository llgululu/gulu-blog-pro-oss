<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { AIModelOption } from '@/types/ai'
import type { ApprovalView, ArticleAIMessage, ArticleField, EditorPhase } from '@/types/ai-editor'
const props = defineProps<{ models: AIModelOption[]; modelID: string; phase: EditorPhase; instruction: string; messages: ArticleAIMessage[]; proposal: ApprovalView | null; error: string; canUndo: boolean; available: boolean; progress: string; canContinue: boolean; active?: boolean; documentKind?: 'article' | 'about' }>()
const emit = defineEmits<{ 'select-model': [value: string]; 'edit-instruction': [value: string]; send: []; approve: []; reject: []; continue: []; stop: []; undo: []; clear: [] }>()
const busy = computed(() => ['thinking','preparing','generating'].includes(props.phase))
const log = ref<HTMLElement | null>(null), follow = ref(true)
const fields: Record<ArticleField, string> = { title: '标题', summary: '摘要', content: '正文' }
const status = computed(() => ({ idle: '有什么想法？', thinking: '正在理解你的要求…', preparing: '正在准备修改…', generating: props.progress || '正在修改文章…', completed: '修改完成，等待你保存', paused: '本次生成达到长度限制，可继续生成', stopped: '已停止，修改已保留', failed: '本次请求未完整完成' })[props.phase])
function visibleParts(message: ArticleAIMessage): string[] {
  return message.parts.flatMap(part => {
    if (part.type === 'text') return [part.text]
    if ((part.type === 'tool-ask_clarifying_question' || (part.type === 'dynamic-tool' && part.toolName === 'ask_clarifying_question')) && part.state === 'output-available') {
      const output = part.output as { question?: string }; return output?.question ? [output.question] : []
    }
    return []
  })
}
// Hidden reasoning, user messages and progress labels are not new replies.
const assistantSignature = computed(() => JSON.stringify({
  replies: props.messages.filter(message => message.role === 'assistant').flatMap(message => {
    const text = visibleParts(message).filter(part => part.trim())
    return text.length ? [{ id: message.id, text }] : []
  }),
  proposal: props.proposal,
}))
const seenAssistantSignature = ref(assistantSignature.value)
const awayFromLatest = ref(false)
const hasUnseenReply = computed(() => !follow.value && awayFromLatest.value && assistantSignature.value !== seenAssistantSignature.value)
function isLogVisible() { return props.active !== false && !!log.value?.clientHeight }
function updateLatestPosition() {
  const el = log.value; if (!el || !isLogVisible()) return
  awayFromLatest.value = el.scrollHeight - el.scrollTop - el.clientHeight >= 64
  if (!awayFromLatest.value) seenAssistantSignature.value = assistantSignature.value
}
let scrollFrame = 0, lastVisibleTop = 0
let userScrollPending = false, draggingScrollbar = false, reopening = false
let resizeObserver: ResizeObserver | undefined
function scrollToLatest() {
  follow.value = true
  if (!log.value || !isLogVisible()) return
  log.value.scrollTop = log.value.scrollHeight
  lastVisibleTop = log.value.scrollTop
  awayFromLatest.value = false; seenAssistantSignature.value = assistantSignature.value
}
function scheduleScrollSync() {
  // Coalesce stream chunks into one frame instead of repeatedly cancelling it.
  if (scrollFrame || reopening || !isLogVisible()) return
  scrollFrame = requestAnimationFrame(() => {
    scrollFrame = 0
    if (!isLogVisible() || reopening) return
    if (follow.value) scrollToLatest()
    else updateLatestPosition()
  })
}
function onLogScroll() {
  const el = log.value; if (!el || !isLogVisible() || reopening) return
  updateLatestPosition()
  if (userScrollPending || draggingScrollbar) follow.value = !awayFromLatest.value
  else if (!awayFromLatest.value) follow.value = true
  // Layout changes and programmatic scrolling never switch follow off.
  userScrollPending = false
  lastVisibleTop = el.scrollTop
}
function onLogWheel(event: WheelEvent) {
  const el = log.value; if (!el || !event.deltaY) return
  userScrollPending = event.deltaY < 0 ? el.scrollTop > 0 : el.scrollTop + el.clientHeight < el.scrollHeight
  if (userScrollPending && event.deltaY < 0) follow.value = false
}
function onLogKeydown(event: KeyboardEvent) {
  if (['ArrowUp', 'ArrowDown', 'PageUp', 'PageDown', 'Home', 'End', ' '].includes(event.key)) userScrollPending = true
  if (['ArrowUp', 'PageUp', 'Home'].includes(event.key) || (event.key === ' ' && event.shiftKey)) follow.value = false
}
function onLogTouchMove() { userScrollPending = true; follow.value = false }
function onLogPointerDown(event: PointerEvent) {
  if (event.button === 0 && event.target === event.currentTarget) draggingScrollbar = true
}
function endScrollbarDrag() { draggingScrollbar = false; userScrollPending = false }
watch(() => [props.messages, props.proposal, props.progress, props.phase, props.error, props.canContinue], async () => {
  await nextTick()
  scheduleScrollSync()
}, { deep: true })
// Sending a new request or starting a fresh conversation reattaches follow.
watch(() => {
  const users = props.messages.filter(message => message.role === 'user')
  return users[users.length - 1]?.id
}, () => { follow.value = true; userScrollPending = false; scheduleScrollSync() })
watch(() => props.active, async active => {
  userScrollPending = false; draggingScrollbar = false
  if (active === false) return
  reopening = true
  await nextTick()
  if (log.value && isLogVisible()) {
    if (follow.value) scrollToLatest()
    else { log.value.scrollTop = lastVisibleTop; updateLatestPosition() }
  }
  reopening = false
  scheduleScrollSync()
})
onMounted(() => {
  resizeObserver = new ResizeObserver(scheduleScrollSync)
  if (log.value) resizeObserver.observe(log.value)
  window.addEventListener('pointerup', endScrollbarDrag)
  window.addEventListener('pointercancel', endScrollbarDrag)
  scheduleScrollSync()
})
onBeforeUnmount(() => {
  cancelAnimationFrame(scrollFrame)
  resizeObserver?.disconnect()
  window.removeEventListener('pointerup', endScrollbarDrag)
  window.removeEventListener('pointercancel', endScrollbarDrag)
})
</script>
<template>
  <section class="ai-panel" aria-label="AI 创作对话">
    <header class="ai-panel-toolbar">
      <select class="ai-model-select" aria-label="创作模型" :value="modelID" :disabled="busy || !available" @change="emit('select-model', ($event.target as HTMLSelectElement).value)">
        <option value="" disabled>请选择模型</option><option v-for="model in models" :key="model.id" :value="model.id">{{ model.name }} · {{ model.model }}</option>
      </select>
      <button type="button" class="btn btn-ghost text-xs shrink-0" :disabled="busy || !messages.length" @click="emit('clear')">新对话</button>
    </header>
    <div ref="log" class="ai-panel-log" role="log" aria-label="对话记录" tabindex="0" @scroll.passive="onLogScroll" @wheel.passive="onLogWheel" @touchmove.passive="onLogTouchMove" @pointerdown="onLogPointerDown" @keydown="onLogKeydown">
      <div v-if="!messages.length" class="ai-welcome">
        <span class="meta-mono">写作搭档</span><h3 class="font-display text-lg mt-2">从你的想法开始</h3>
        <p class="mt-2 text-sm leading-7">告诉我你想调整哪里。需要时我会先提问，确认方案后，在{{ documentKind === 'about' ? '关于页' : '文章' }}对应位置修改。</p>
        <button type="button" class="ai-example" :disabled="!available" @click="emit('edit-instruction', documentKind === 'about' ? '帮我看看关于页的内容和结构，先给出改进建议，缺少个人信息时请先询问。' : '帮我看看这篇文章的结构，先给出改进建议。')">{{ documentKind === 'about' ? '帮我完善关于页' : '帮我看看文章结构' }} <span aria-hidden="true">↗</span></button>
      </div>
      <template v-for="message in messages" :key="message.id">
        <article v-if="visibleParts(message).length" class="ai-turn" :class="{ 'ai-turn--user': message.role === 'user' }" :aria-label="message.role === 'user' ? '你的消息' : '助手回复'">
          <span v-if="message.role !== 'user'" class="ai-avatar" aria-hidden="true"><svg viewBox="0 0 24 24" fill="currentColor"><path d="M12 2c0 6-4 10-10 10 6 0 10 4 10 10 0-6 4-10 10-10-6 0-10-4-10-10Z" /></svg></span>
          <div class="ai-bubble"><p v-for="(text, index) in visibleParts(message)" :key="index" class="ai-bubble-text">{{ text }}</p></div>
        </article>
      </template>
      <div v-if="proposal" class="ai-proposal">
        <span class="meta-mono">待你确认</span><p class="text-sm leading-7 mt-2">{{ proposal.proposal.summary }}</p>
        <ul class="space-y-2 mt-3"><li v-for="edit in proposal.proposal.edits" :key="edit.id" class="text-sm"><strong class="font-medium">{{ fields[edit.field] }}{{ edit.action === 'replace_field' ? ' · 整字段改写' : edit.action === 'append' ? ' · 末尾补充' : ' · 局部修改' }}</strong><p class="mt-1 break-words" style="color:var(--text-secondary)">{{ edit.instruction }}</p></li></ul>
        <div class="flex flex-wrap gap-2 mt-4"><button type="button" class="btn btn-primary text-sm" :disabled="busy" @click="emit('approve')">确认，开始修改</button><button type="button" class="btn btn-ghost text-sm" :disabled="busy" @click="emit('reject')">取消方案</button></div>
      </div>
      <div v-if="busy" class="ai-live-status" role="status"><span class="ai-status-dot" aria-hidden="true" />{{ status }}</div>
      <div v-if="canContinue && !busy" class="ai-proposal"><p class="text-sm leading-6">已保留现有内容，可以从断点继续生成。</p><button type="button" class="btn btn-primary text-sm mt-3" :disabled="!available" @click="emit('continue')">继续生成</button></div>
      <p v-if="!available" role="alert" class="text-sm leading-6">暂无可用模型，请前往 <RouterLink to="/admin/settings/ai" class="underline">AI 设置</RouterLink>配置并启用。</p>
      <p v-if="error" role="alert" class="ai-error text-sm leading-6">{{ error }}</p>
    </div>
    <div v-if="hasUnseenReply" class="ai-latest-bar"><button type="button" class="ai-latest-button" @click="scrollToLatest"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 5v14m-6-6 6 6 6-6" /></svg><span>回到最新消息</span></button></div>
    <footer class="ai-composer">
      <p class="meta-mono mb-2" role="status" aria-live="polite">{{ status }}</p>
      <form class="ai-input-box" :class="{ 'ai-input-box--busy': busy }" @submit.prevent="!busy && available && emit('send')">
        <textarea class="ai-input" rows="3" aria-label="告诉 AI 你的想法" :value="instruction" :disabled="busy" maxlength="10000" placeholder="例如：把第二节写得更适合初学者，保留代码…" @input="emit('edit-instruction', ($event.target as HTMLTextAreaElement).value)" @keydown.enter.exact="!$event.isComposing && ($event.preventDefault(), !busy && available && instruction.trim() && emit('send'))" />
        <div class="ai-input-actions"><button type="button" class="btn btn-ghost text-xs" :disabled="busy || !canUndo" @click="emit('undo')">撤销本次修改</button><button v-if="busy" type="button" class="btn btn-primary text-sm" @click="emit('stop')">停止</button><button v-else type="submit" class="btn btn-primary text-sm" :disabled="!available || !modelID || !instruction.trim()">发送 <span aria-hidden="true">↑</span></button></div>
      </form>
    </footer>
  </section>
</template>
<style scoped>
.ai-panel { height:100%; min-height:0; min-width:0; display:flex; flex-direction:column; overflow:hidden; }
.ai-panel-toolbar { display:flex; align-items:center; gap:8px; padding:8px 16px; border-bottom:1px solid var(--border); flex-shrink:0; }
.ai-model-select { min-width:0; flex:1; background:transparent; color:var(--text-secondary); font-size:12px; padding:8px 0; outline-offset:3px; text-overflow:ellipsis; }
.ai-model-select option { background:var(--bg-primary); color:var(--text-primary); }
.ai-panel-log { flex:1; min-height:0; min-width:0; overflow:auto; overscroll-behavior:contain; overflow-anchor:none; scrollbar-gutter:stable; padding:20px 16px; display:flex; flex-direction:column; gap:20px; }
.ai-panel-log > * { flex-shrink:0; }
.ai-welcome { padding:12px 4px 20px; color:var(--text-secondary); }
.ai-welcome h3 { color:var(--text-primary); }
.ai-example { display:flex; align-items:center; justify-content:space-between; gap:12px; text-align:left; margin-top:20px; padding:12px; border:1px solid var(--border); border-radius:var(--radius-md); font-size:12px; width:100%; color:var(--text-primary); }
.ai-turn { display:flex; align-items:flex-start; gap:9px; min-width:0; padding-right:12px; }
.ai-turn--user { justify-content:flex-end; padding:0 0 0 32px; }
.ai-avatar { display:flex; align-items:center; justify-content:center; width:26px; height:26px; margin-top:5px; flex-shrink:0; border-radius:9px; background:color-mix(in srgb,var(--accent) 10%,var(--bg-primary)); color:var(--accent); }
.ai-avatar svg { width:17px; height:17px; }
.ai-bubble { min-width:0; max-width:100%; padding:11px 14px; border:1px solid var(--border); border-radius:4px 16px 16px; background:var(--bg-secondary); }
.ai-turn--user .ai-bubble { border-color:color-mix(in srgb,var(--accent) 18%,var(--border)); background:color-mix(in srgb,var(--accent) 10%,var(--bg-secondary)); border-radius:16px 4px 16px 16px; }
.ai-bubble-text { margin:0; white-space:pre-wrap; overflow-wrap:anywhere; font-size:13px; line-height:1.85; }
.ai-bubble-text + .ai-bubble-text { margin-top:10px; }
.ai-proposal { margin-left:35px; min-width:0; overflow-wrap:anywhere; border:1px solid color-mix(in srgb,var(--accent) 35%,var(--border)); border-radius:4px 16px 16px; padding:14px; background:var(--bg-secondary); }
.ai-live-status { display:flex; align-items:center; gap:8px; padding-left:35px; font-size:12px; color:var(--text-secondary); }
.ai-status-dot { width:6px; height:6px; border-radius:50%; background:var(--accent); flex-shrink:0; }
.ai-latest-bar { height:0; position:relative; z-index:1; flex-shrink:0; pointer-events:none; }
.ai-latest-button { position:absolute; left:50%; bottom:12px; transform:translateX(-50%); display:inline-flex; align-items:center; justify-content:center; gap:6px; box-sizing:border-box; width:max-content; max-width:calc(100% - 24px); min-height:44px; padding:9px 14px; border:1px solid var(--border); border-radius:999px; background:var(--bg-primary); color:var(--text-primary); box-shadow:var(--glass-shadow); font-size:12px; line-height:20px; white-space:nowrap; pointer-events:auto; }
.ai-latest-button svg { width:16px; height:16px; flex-shrink:0; }
.ai-latest-button:hover { border-color:var(--accent); color:var(--accent); }
.ai-composer { flex-shrink:0; padding:10px 14px 14px; border-top:1px solid var(--border); max-height:50%; overflow:auto; }
.ai-input-box { border:1px solid var(--border); background:var(--bg-secondary); border-radius:16px; padding:10px; }
.ai-input-box:focus-within { border-color:var(--accent); }
.ai-input-box--busy { color:var(--text-secondary); }
.ai-input { display:block; box-sizing:border-box; width:100%; min-height:64px; max-height:160px; padding:2px 3px; border:0; outline:0; resize:none; background:transparent; color:var(--text-primary); font:inherit; font-size:13px; line-height:1.75; }
.ai-input::placeholder { color:var(--text-secondary); }
.ai-input:disabled { opacity:.65; cursor:not-allowed; }
.ai-input-actions { display:flex; align-items:center; justify-content:space-between; gap:8px; margin-top:8px; }
.ai-error { border-left:2px solid var(--accent); padding-left:12px; overflow-wrap:anywhere; }
button:disabled,select:disabled { opacity:.5; cursor:not-allowed; }
button:focus-visible,select:focus-visible { outline:2px solid var(--accent); outline-offset:3px; }
@media(max-width:400px) { .ai-panel-log { padding:16px 10px; } .ai-turn { padding-right:0; gap:7px; } .ai-turn--user { padding-left:24px; } .ai-proposal { margin-left:0; } }
</style>
