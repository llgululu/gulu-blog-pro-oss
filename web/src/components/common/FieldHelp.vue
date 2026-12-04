<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ElTooltip } from 'element-plus'
import 'element-plus/es/components/tooltip/style/css'

defineProps<{ label: string; text: string; descriptionId?: string }>()
const visible = ref(false)
const trigger = ref<HTMLButtonElement | null>(null)
const content = ref<HTMLElement | null>(null)
const appendTo = ref<HTMLElement | string>('body')
let timer: ReturnType<typeof setTimeout> | undefined
let focused = false
let pinned = false
let pointerFocus = false

function cancelTimer() { clearTimeout(timer) }
function close() {
  cancelTimer()
  visible.value = false
  pinned = false
}
function enter(event: PointerEvent) {
  if (event.pointerType === 'touch') return
  cancelTimer()
  timer = setTimeout(() => { visible.value = true }, 250)
}
function leave() {
  cancelTimer()
  if (!focused && !pinned) timer = setTimeout(close, 120)
}
function focus() {
  if (pointerFocus) return
  focused = true
  cancelTimer()
  visible.value = true
}
function blur() {
  focused = false
  pointerFocus = false
  close()
}
function toggle() {
  pointerFocus = false
  cancelTimer()
  pinned = !pinned
  visible.value = pinned
}
function insideContent(target: EventTarget | null) {
  return target instanceof Node && !!content.value?.closest('.field-help-popper')?.contains(target)
}
function outside(event: PointerEvent) {
  if (!trigger.value?.contains(event.target as Node) && !insideContent(event.target)) close()
}
function escape(event: KeyboardEvent) {
  if (event.key !== 'Escape') return
  event.preventDefault()
  event.stopPropagation()
  focused = false
  close()
}
function scroll(event: Event) {
  if (!insideContent(event.target)) close()
}
function removeListeners() {
  document.removeEventListener('pointerdown', outside, true)
  document.removeEventListener('keydown', escape, true)
  document.removeEventListener('scroll', scroll, true)
}
watch(visible, open => {
  removeListeners()
  if (!open) return
  document.addEventListener('pointerdown', outside, true)
  document.addEventListener('keydown', escape, true)
  document.addEventListener('scroll', scroll, true)
})
onMounted(() => {
  // Native dialogs use the browser top layer; their help must stay in that layer.
  appendTo.value = trigger.value?.closest('dialog') || 'body'
})
onBeforeUnmount(() => { cancelTimer(); removeListeners() })
</script>

<template>
  <span class="field-help">
    <ElTooltip
      :visible="visible"
      :trigger-keys="[]"
      :append-to="appendTo"
      :teleported="true"
      :persistent="false"
      placement="top-start"
      strategy="fixed"
      effect="light"
      :offset="8"
      :popper-options="{ modifiers: [{ name: 'preventOverflow', options: { padding: 12 } }] }"
      :popper-style="{ zIndex: 'var(--z-field-help)' }"
      popper-class="field-help-popper"
    >
      <button
        ref="trigger"
        type="button"
        class="field-help-trigger"
        :aria-label="`${label}说明`"
        @pointerenter="enter"
        @pointerleave="leave"
        @pointerdown="pointerFocus = true"
        @pointercancel="pointerFocus = false"
        @focus="focus"
        @blur="blur"
        @click.stop="toggle"
      ><span aria-hidden="true">?</span></button>
      <template #content>
        <div ref="content" class="field-help-content" @pointerenter="cancelTimer" @pointerleave="leave">{{ text }}</div>
      </template>
    </ElTooltip>
    <span v-if="descriptionId" :id="descriptionId" class="sr-only">{{ text }}</span>
  </span>
</template>

<style>
.field-help {
  display: inline-flex;
  flex-shrink: 0;
  vertical-align: middle;
}
.field-help-trigger {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  padding: 0;
  border-radius: var(--radius-full);
  color: var(--text-secondary);
  cursor: pointer;
  font-family: var(--font-sans);
  letter-spacing: normal;
}
.field-help-trigger > span {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 15px;
  height: 15px;
  border: 1px solid currentColor;
  border-radius: var(--radius-full);
  font-size: 11px;
  font-weight: 600;
  line-height: 1;
}
.field-help-trigger:hover,
.field-help-trigger:active {
  color: var(--accent);
  background: rgba(var(--accent-rgb), 0.08);
}
.field-help-trigger:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}
.field-help-popper.el-popper.is-light {
  max-width: min(20rem, calc(100vw - 24px));
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  background: var(--bg-primary);
  color: var(--text-primary);
  box-shadow: var(--glass-shadow);
  font-family: var(--font-sans);
  font-size: 12px;
  line-height: 1.7;
  text-align: left;
  letter-spacing: normal;
  text-transform: none;
}
.field-help-popper.el-popper.is-light .el-popper__arrow::before {
  background: var(--bg-primary);
  border-color: var(--border);
}
.field-help-content {
  max-height: 50vh;
  max-height: 50dvh;
  overflow-y: auto;
  overflow-wrap: anywhere;
  white-space: pre-line;
}
@media (any-pointer: coarse) {
  .field-help-trigger { width: 44px; height: 44px; }
}
@media (prefers-reduced-motion: reduce) {
  .field-help-popper { transition: none; animation: none; }
}
</style>
