<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { basicSetup } from 'codemirror'
import { Compartment, EditorState } from '@codemirror/state'
import { EditorView, keymap } from '@codemirror/view'
import { indentWithTab, redo, undo } from '@codemirror/commands'
import { openSearchPanel } from '@codemirror/search'
import { linter, lintGutter, lintKeymap, openLintPanel } from '@codemirror/lint'
import { HighlightStyle, syntaxHighlighting } from '@codemirror/language'
import { html } from '@codemirror/lang-html'
import { css } from '@codemirror/lang-css'
import { javascript } from '@codemirror/lang-javascript'
import { tags } from '@lezer/highlight'
import type { CustomizationLanguage } from '@/types/customization'
import { lintCustomizationCode } from '@/utils/code-lint'

const props = withDefaults(defineProps<{
  modelValue: string
  language: CustomizationLanguage
  label: string
  disabled?: boolean
  error?: string
}>(), { disabled: false, error: '' })
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
const host = ref<HTMLElement | null>(null)
const editable = new Compartment()
const accessibility = new Compartment()
let view: EditorView | null = null

function accessibilityAttributes() {
  return EditorView.contentAttributes.of({
    'aria-label': props.label,
    'aria-invalid': String(!!props.error),
    'aria-describedby': `customization-${props.language}-help`,
  })
}

function editingExtensions() {
  return [EditorState.readOnly.of(props.disabled), EditorView.editable.of(!props.disabled)]
}

function run(command: (editor: EditorView) => boolean) {
  if (!view) return
  command(view)
  view.focus()
}

function focus() {
  view?.focus()
}

defineExpose({ focus })

onMounted(() => {
  if (!host.value) return
  const language = props.language === 'html' ? html()
    : props.language === 'css' ? css() : javascript()
  view = new EditorView({
    parent: host.value,
    state: EditorState.create({
      doc: props.modelValue,
      extensions: [
        basicSetup,
        language,
        keymap.of([indentWithTab, ...lintKeymap]),
        linter((view) => lintCustomizationCode(props.language, view.state.doc.toString())),
        lintGutter(),
        editable.of(editingExtensions()),
        accessibility.of(accessibilityAttributes()),
        EditorState.phrases.of({
          'Search': '查找', 'Replace': '替换', 'next': '下一个', 'previous': '上一个',
          'all': '全部', 'match case': '区分大小写', 'by word': '全词匹配',
          'regexp': '正则表达式', 'replace': '替换', 'replace all': '全部替换',
          'close': '关闭', 'Go to line': '跳转到行', 'go': '跳转',
          'No diagnostics': '没有诊断信息', 'Completions': '代码补全',
          'Diagnostics': '语法诊断',
        }),
        EditorView.domEventHandlers({
          keydown(event, editor) {
            // Escape then Tab leaves the editor; Tab alone still indents code.
            if (event.key === 'Escape') editor.setTabFocusMode(2000)
            return false
          },
        }),
        EditorView.updateListener.of((update) => {
          if (update.docChanged) emit('update:modelValue', update.state.doc.toString())
        }),
        EditorView.theme({
          '&': { height: '100%', color: 'var(--text-primary)', backgroundColor: 'var(--bg-primary)' },
          '&.cm-focused': { outline: 'none' },
          '.cm-scroller': { fontFamily: 'var(--font-mono)', fontSize: '13px', lineHeight: '1.8' },
          '.cm-content': { padding: '14px 0', caretColor: 'var(--accent)' },
          '.cm-line': { padding: '0 14px' },
          '.cm-gutters': {
            backgroundColor: 'var(--bg-secondary)', color: 'var(--text-secondary)',
            borderRight: '1px solid var(--border)',
          },
          '.cm-activeLine, .cm-activeLineGutter': { backgroundColor: 'rgba(var(--accent-rgb), 0.06)' },
          '&.cm-focused .cm-selectionBackground, .cm-selectionBackground, ::selection': {
            backgroundColor: 'rgba(var(--accent-rgb), 0.18)',
          },
          '.cm-cursor': { borderLeftColor: 'var(--accent)' },
          '.cm-panels, .cm-tooltip': {
            backgroundColor: 'var(--bg-secondary)', color: 'var(--text-primary)',
            borderColor: 'var(--border)',
          },
          '.cm-tooltip-autocomplete > ul > li[aria-selected]': {
            backgroundColor: 'var(--accent)', color: 'var(--on-accent)',
          },
          '.cm-searchMatch': { backgroundColor: 'rgba(var(--accent-rgb), 0.15)' },
          '.cm-searchMatch-selected': { backgroundColor: 'rgba(var(--accent-rgb), 0.3)' },
          '.cm-textfield': {
            color: 'var(--text-primary)', backgroundColor: 'var(--bg-primary)',
            border: '1px solid var(--border)',
          },
          '.cm-button': {
            color: 'var(--text-primary)', background: 'var(--bg-tertiary)',
            border: '1px solid var(--border)', cursor: 'pointer',
          },
        }),
        syntaxHighlighting(HighlightStyle.define([
          { tag: [tags.keyword, tags.operator], color: 'var(--accent)' },
          { tag: [tags.string, tags.attributeValue], color: 'var(--accent-2)' },
          { tag: [tags.number, tags.bool, tags.null], color: 'var(--accent)' },
          { tag: tags.comment, color: 'var(--text-secondary)', fontStyle: 'italic' },
          { tag: [tags.tagName, tags.typeName, tags.attributeName], color: 'var(--accent)' },
        ])),
      ],
    }),
  })
})

watch(() => props.modelValue, (value) => {
  if (!view || view.state.doc.toString() === value) return
  view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: value } })
})

watch(() => props.disabled, () => {
  view?.dispatch({ effects: editable.reconfigure(editingExtensions()) })
})

watch(() => [props.label, props.error], () => {
  view?.dispatch({ effects: accessibility.reconfigure(accessibilityAttributes()) })
})

onBeforeUnmount(() => { view?.destroy(); view = null })
</script>

<template>
  <div class="code-editor" :class="{ 'code-editor-invalid': !!error }">
    <div class="editor-toolbar">
      <span class="meta-mono">{{ language === 'js' ? 'JAVASCRIPT' : language.toUpperCase() }}</span>
      <div class="flex flex-wrap items-center gap-1">
        <button type="button" class="editor-action" :disabled="disabled" @click="run(undo)">撤销</button>
        <button type="button" class="editor-action" :disabled="disabled" @click="run(redo)">重做</button>
        <button type="button" class="editor-action" @click="run(openSearchPanel)">查找 / 替换</button>
        <button type="button" class="editor-action" @click="run(openLintPanel)">语法检查</button>
      </div>
    </div>
    <div ref="host" class="editor-host" />
  </div>
</template>

<style scoped>
.code-editor {
  display: flex; flex-direction: column; height: 100%; min-height: 0;
  overflow: hidden; border: 1px solid var(--border); border-radius: var(--radius-md);
}
.code-editor:focus-within { border-color: var(--accent); }
.code-editor-invalid { border-color: var(--accent); }
.editor-toolbar {
  display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center;
  gap: 8px; padding: 10px 14px; background: var(--bg-secondary); border-bottom: 1px solid var(--border);
}
.editor-action {
  padding: 5px 8px; border-radius: var(--radius-sm); color: var(--text-secondary);
  font-size: 12px; cursor: pointer; transition: background var(--transition-fast);
}
.editor-action:hover { background: var(--bg-tertiary); color: var(--text-primary); }
.editor-action:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.editor-action:disabled { opacity: .45; cursor: not-allowed; }
.editor-host { flex: 1; min-height: 0; min-width: 0; }
</style>
