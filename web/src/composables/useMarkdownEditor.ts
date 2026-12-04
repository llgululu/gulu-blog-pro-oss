import { computed, onBeforeUnmount, onMounted, ref, type Ref } from 'vue'
import type { MarkdownEditorPort } from '@/utils/markdown-editor-port'
import type { AppIconName } from '@/utils/icons'

// ─── SVG Icons (Lucide-style, 24x24 viewBox, stroke currentColor) ─────────

const icons = {
  undo: `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 7v6h6"/><path d="M21 17a9 9 0 0 0-9-9 9 9 0 0 0-6 2.3L3 13"/></svg>`,
  redo: `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 7v6h-6"/><path d="M3 17a9 9 0 0 1 9-9 9 9 0 0 1 6 2.3L21 13"/></svg>`,
  heading: `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 12h8"/><path d="M4 18V6"/><path d="M12 18V6"/><path d="M17 12l3-2v8"/></svg>`,
  bold: `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 12h9a4 4 0 0 1 0 8H7a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1h7a4 4 0 0 1 0 8"/></svg>`,
  italic: `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="19" x2="10" y1="4" y2="4"/><line x1="14" x2="5" y1="20" y2="20"/><line x1="15" x2="9" y1="4" y2="20"/></svg>`,
  strikethrough: `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M16 4H9a3 3 0 0 0-3 3c0 1.5 1 2.5 2.3 3"/><line x1="2" x2="22" y1="12" y2="12"/><path d="M17.5 13c1 1 1.5 2 1.5 3a3 3 0 0 1-3 3H9"/></svg>`,
  quote: `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 21c3 0 7-1 7-8V5c0-1.25-.757-2.017-2-2H4c-1.25 0-2 .75-2 1.972V11c0 1.25.75 2 2 2 1 0 1 0 1 1v1c0 1-1 2-2 2s-1 .008-1 1.031V20c0 1 0 1 1 1z"/><path d="M15 21c3 0 7-1 7-8V5c0-1.25-.757-2.017-2-2h-4c-1.25 0-2 .75-2 1.972V11c0 1.25.75 2 2 2 1 0 1 0 1 1v1c0 1-1 2-2 2s-1 .008-1 1.031V20c0 1 0 1 1 1z"/></svg>`,
  ul: `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="8" x2="21" y1="6" y2="6"/><line x1="8" x2="21" y1="12" y2="12"/><line x1="8" x2="21" y1="18" y2="18"/><line x1="3" x2="3.01" y1="6" y2="6"/><line x1="3" x2="3.01" y1="12" y2="12"/><line x1="3" x2="3.01" y1="18" y2="18"/></svg>`,
  ol: `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="10" x2="21" y1="6" y2="6"/><line x1="10" x2="21" y1="12" y2="12"/><line x1="10" x2="21" y1="18" y2="18"/><path d="M4 6h1v4"/><path d="M4 10h2"/><path d="M6 18H4c0-1 2-2 2-3s-1-1.5-2-1"/></svg>`,
  hr: `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="2" x2="22" y1="12" y2="12"/></svg>`,
  link: `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>`,
  code: `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="16 18 22 12 16 6"/><polyline points="8 6 2 12 8 18"/></svg>`,
  image: `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="18" x="3" y="3" rx="2" ry="2"/><circle cx="9" cy="9" r="2"/><path d="m21 15-3.086-3.086a2 2 0 0 0-2.828 0L6 21"/></svg>`,
  math: `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="12" x2="12" y1="5" y2="19"/><line x1="5" x2="19" y1="12" y2="12"/></svg>`,
  container: `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="18" x="3" y="3" rx="2"/><path d="M12 8v4"/><path d="M12 16h.01"/></svg>`,
  mermaid: `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="2" width="6" height="6" rx="1"/><rect x="16" y="2" width="6" height="6" rx="1"/><rect x="9" y="16" width="6" height="6" rx="1"/><path d="M5 8v4"/><path d="M19 8v4"/><path d="M8 12h8"/><path d="M12 12v4"/></svg>`,
  table: `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="18" x="3" y="3" rx="2" ry="2"/><line x1="3" x2="21" y1="9" y2="9"/><line x1="3" x2="21" y1="15" y2="15"/><line x1="9" x2="9" y1="3" y2="21"/><line x1="15" x2="15" y1="3" y2="21"/></svg>`,
}

// ─── Dropdown definitions ─────────────────────────────────────────────────

interface DropdownOption {
  icon?: AppIconName
  label: string
  act: () => void
}

// ─── Toolbar item types ───────────────────────────────────────────────────

export interface ToolbarButton {
  icon: string
  title: string
  act: () => void
  disabled?: () => boolean
}

export interface ToolbarDropdown {
  icon: string
  title: string
  options: DropdownOption[]
}

export interface ToolbarSep {
  sep: true
}

export type ToolbarItem = ToolbarButton | ToolbarDropdown | ToolbarSep

// ─── Emoji data ───────────────────────────────────────────────────────────

export const emojiData: Record<string, string[]> = {
  smileys: ['😊','😂','🤣','😍','🥰','😘','😜','🤪','😎','🤩','😇','🥳','🙂','😉','😌','🤗','🤔','😐','😏','😴'],
  gestures: ['👍','👎','👏','🙌','🤝','✌️','🤞','👌','🤙','💪','🙏','👋','🤟','🫶','👊','✊','🫡','🫰','🤌','👆'],
  symbols: ['❤️','🔥','⭐','💫','✨','🌟','💯','🎯','📌','💡','🎉','🎊','💎','🏆','🚀','⚡','🌈','🍀','🎨','🎵'],
  nature: ['🌸','🌺','🌻','🌹','🌷','🌲','🌿','🍀','🍁','🍂','🌊','☀️','🌙','⭐','🦋','🐱','🐶','🐼','🦊','🐰'],
  food: ['🍎','🍊','🍋','🍇','🍓','🍑','🍒','🥝','🍌','🍕','🍔','🍟','🍜','🍣','🍰','🎂','☕','🍵','🍺','🥤'],
}

// ─── Composable ───────────────────────────────────────────────────────────

export function useMarkdownEditor(content: Ref<string>, editor: Ref<MarkdownEditorPort | null>) {
  const canUndo = computed(() => { content.value; return editor.value?.canUndo() ?? false })
  const canRedo = computed(() => { content.value; return editor.value?.canRedo() ?? false })
  function undo() { editor.value?.undo() }
  function redo() { editor.value?.redo() }

  // ── Emoji picker ──
  const showEmoji = ref(false)
  const emojiTab = ref<'smileys' | 'gestures' | 'symbols' | 'nature' | 'food'>('smileys')

  // ── Active dropdown ──
  const activeDropdown = ref<string | null>(null)

  function closeDropdowns() {
    activeDropdown.value = null
    showEmoji.value = false
  }

  // ── Text manipulation helpers ──

  function wrap(before: string, after = before, placeholder = '') {
    const ta = editor.value
    if (!ta) return
    const start = ta.getSelection().from
    const end = ta.getSelection().to
    const sel = content.value.slice(start, end) || placeholder
    content.value =
      content.value.slice(0, start) + before + sel + after + content.value.slice(end)
    requestAnimationFrame(() => {
      ta.focus()
      ta.setSelection(start + before.length, start + before.length + sel.length)
    })
  }

  function prefixLine(prefix: string) {
    const ta = editor.value
    if (!ta) return
    const start = ta.getSelection().from
    const lineStart = content.value.lastIndexOf('\n', start - 1) + 1
    const lineEnd = content.value.indexOf('\n', start)
    const line = content.value.slice(lineStart, lineEnd === -1 ? undefined : lineEnd)

    // Detect any existing prefix: headings, blockquote, list markers
    const existing = line.match(/^(#{1,6}\s|> |- |\* |\d+\.\s)/)
    let newLine: string
    if (existing && existing[0] === prefix) {
      // Same prefix → toggle off (remove)
      newLine = line.slice(existing[0].length)
    } else if (existing) {
      // Different prefix → replace
      newLine = prefix + line.slice(existing[0].length)
    } else {
      newLine = prefix + line
    }

    const after = lineEnd === -1 ? '' : content.value.slice(lineEnd)
    content.value = content.value.slice(0, lineStart) + newLine + after

    requestAnimationFrame(() => {
      ta.focus()
      const diff = newLine.length - line.length
      ta.setSelection(Math.max(start + diff, lineStart + newLine.length), Math.max(start + diff, lineStart + newLine.length))
    })
  }

  function insertAtCursor(text: string) {
    const ta = editor.value
    if (!ta) return
    const start = ta.getSelection().from
    content.value = content.value.slice(0, start) + text + content.value.slice(ta.getSelection().to)
    requestAnimationFrame(() => {
      ta.focus()
      ta.setSelection(start + text.length, start + text.length)
    })
  }

  function setHeading(level: number) {
    const ta = editor.value
    if (!ta) return
    const start = ta.getSelection().from
    const lineStart = content.value.lastIndexOf('\n', start - 1) + 1
    const lineEnd = content.value.indexOf('\n', start)
    const line = content.value.slice(lineStart, lineEnd === -1 ? undefined : lineEnd)
    // Remove existing heading prefix
    const cleaned = line.replace(/^#{1,6}\s*/, '')
    const prefix = level > 0 ? '#'.repeat(level) + ' ' : ''
    const newLine = prefix + cleaned
    content.value = content.value.slice(0, lineStart) + newLine + (lineEnd === -1 ? '' : content.value.slice(lineEnd))
    closeDropdowns()
  }

  function onTab(e: KeyboardEvent) {
    e.preventDefault()
    const ta = editor.value
    if (!ta) return
    const start = ta.getSelection().from
    content.value = content.value.slice(0, start) + '  ' + content.value.slice(ta.getSelection().to)
    requestAnimationFrame(() => {
      ta.setSelection(start + 2, start + 2)
    })
  }

  // ── Keyboard shortcuts ──

  function onKeyDown(e: KeyboardEvent) {
    // Undo/Redo
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'z' && !e.shiftKey) {
      e.preventDefault()
      undo()
      return
    }
    if ((e.ctrlKey || e.metaKey) && (e.key.toLowerCase() === 'y' || (e.key.toLowerCase() === 'z' && e.shiftKey))) {
      e.preventDefault()
      redo()
      return
    }

    // Enter key: list / table continuation
    if (e.key === 'Enter' && !e.shiftKey && !e.ctrlKey && !e.metaKey) {
      if (handleEnter()) {
        e.preventDefault()
        return
      }
    }

    if (!e.ctrlKey && !e.metaKey) return
    const key = e.key.toLowerCase()

    if (key === 'b') {
      e.preventDefault()
      wrap('**', '**', '粗体')
    } else if (key === 'i') {
      e.preventDefault()
      wrap('*', '*', '斜体')
    } else if (key === 'k' && !e.shiftKey) {
      e.preventDefault()
      wrap('[', '](https://)', '链接文字')
    } else if (key === 'k' && e.shiftKey) {
      e.preventDefault()
      wrap('\n```\n', '\n```\n', 'code')
    }
  }

  /** Handle Enter for list/table continuation. Returns true if handled. */
  function handleEnter(): boolean {
    const ta = editor.value
    if (!ta) return false
    const pos = ta.getSelection().from
    const val = content.value

    const lineStart = val.lastIndexOf('\n', pos - 1) + 1
    const lineEnd = val.indexOf('\n', pos)
    const line = val.slice(lineStart, lineEnd === -1 ? val.length : lineEnd)

    // ── List continuation ──
    const listMatch = line.match(/^(\s*)([-*] |\d+\.\s)/)
    if (listMatch) {
      const indent = listMatch[1]
      const prefix = listMatch[2]
      const body = line.slice(indent.length + prefix.length)

      // Empty list item → exit list (remove prefix, leave blank line)
      if (!body.trim()) {
        const after = lineEnd === -1 ? '' : val.slice(lineEnd)
        const newVal = val.slice(0, lineStart) + after
        content.value = newVal
        ta.setSelection(lineStart, lineStart)
            return true
      }

      // Ordered list: increment number
      let nextPrefix = prefix
      const olMatch = prefix.match(/^(\d+)\.\s/)
      if (olMatch) {
        nextPrefix = `${Number(olMatch[1]) + 1}. `
      }

      const insert = '\n' + indent + nextPrefix
      const newVal = val.slice(0, pos) + insert + val.slice(pos)
      content.value = newVal
      ta.setSelection(pos + insert.length, pos + insert.length)
        return true
    }

    // ── Table continuation ──
    if (line.includes('|') && line.trim().startsWith('|')) {
      const cols = line.split('|').length - 2 // subtract leading & trailing empty
      if (cols > 0) {
        // Don't duplicate separator rows
        if (/^\|[\s\-:|]+\|$/.test(line.trim())) {
          return false
        }
        const newRow = '|' + ' |'.repeat(cols) // e.g. | | | |
        const insert = '\n' + newRow
        const newVal = val.slice(0, pos) + insert + val.slice(pos)
        content.value = newVal
        const cursorPos = pos + 2 // after \n|
        ta.setSelection(cursorPos, cursorPos)
            return true
      }
    }

    return false
  }

  // ── Toolbar definition ──

  const toolbar: ToolbarItem[] = [
    // Undo / Redo
    { icon: icons.undo, title: '撤销 Ctrl+Z', act: undo, disabled: () => !canUndo.value },
    { icon: icons.redo, title: '重做 Ctrl+Shift+Z', act: redo, disabled: () => !canRedo.value },
    { sep: true },
    // Heading dropdown
    {
      icon: icons.heading,
      title: '标题',
      options: [
        { label: 'H1', act: () => setHeading(1) },
        { label: 'H2', act: () => setHeading(2) },
        { label: 'H3', act: () => setHeading(3) },
        { label: 'H4', act: () => setHeading(4) },
        { label: 'H5', act: () => setHeading(5) },
        { label: '取消标题', act: () => setHeading(0) },
      ],
    } as ToolbarDropdown,
    { icon: icons.bold, title: '加粗 Ctrl+B', act: () => wrap('**', '**', '粗体') },
    { icon: icons.italic, title: '斜体 Ctrl+I', act: () => wrap('*', '*', '斜体') },
    { icon: icons.strikethrough, title: '删除线', act: () => wrap('~~', '~~', '删除文本') },
    { sep: true },
    { icon: icons.quote, title: '引用', act: () => prefixLine('> ') },
    { icon: icons.ul, title: '无序列表', act: () => prefixLine('- ') },
    { icon: icons.ol, title: '有序列表', act: () => prefixLine('1. ') },
    { icon: icons.hr, title: '分隔线', act: () => insertAtCursor('\n---\n') },
    { icon: icons.table, title: '表格', act: () => insertAtCursor('\n| 列1 | 列2 | 列3 |\n| --- | --- | --- |\n| 内容 | 内容 | 内容 |\n') },
    { icon: icons.link, title: '链接 Ctrl+K', act: () => wrap('[', '](https://)', '链接文字') },
    { sep: true },
    { icon: icons.code, title: '代码 Ctrl+Shift+K', act: () => wrap('\n```\n', '\n```\n', 'code') },
    { icon: icons.image, title: '图片', act: () => {} }, // handled via label in template
    { sep: true },
    // Formula dropdown
    {
      icon: icons.math,
      title: '公式',
      options: [
        { label: '行内公式', act: () => { wrap('$', '$', 'x^2'); closeDropdowns() } },
        { label: '块级公式', act: () => { wrap('\n$$\n', '\n$$\n', 'E = mc^2'); closeDropdowns() } },
      ],
    } as ToolbarDropdown,
    { sep: true },
    // Container dropdown
    {
      icon: icons.container,
      title: '容器',
      options: [
        { icon: 'lightbulb', label: 'tip', act: () => { wrap('\n::: tip\n', '\n:::\n', '提示内容'); closeDropdowns() } },
        { icon: 'info', label: 'info', act: () => { wrap('\n::: info\n', '\n:::\n', '信息内容'); closeDropdowns() } },
        { icon: 'warning', label: 'warning', act: () => { wrap('\n::: warning\n', '\n:::\n', '警告内容'); closeDropdowns() } },
        { icon: 'error', label: 'danger', act: () => { wrap('\n::: danger\n', '\n:::\n', '危险内容'); closeDropdowns() } },
        { icon: 'pen', label: 'note', act: () => { wrap('\n::: note\n', '\n:::\n', '备注内容'); closeDropdowns() } },
      ],
    } as ToolbarDropdown,
    // Mermaid dropdown
    {
      icon: icons.mermaid,
      title: 'Mermaid',
      options: [
        { label: '流程图', act: () => { wrap('\n```mermaid\n', '\n```\n', 'graph TD\n  A --> B\n  B --> C'); closeDropdowns() } },
        { label: '序列图', act: () => { wrap('\n```mermaid\n', '\n```\n', 'sequenceDiagram\n  Alice->>Bob: Hello\n  Bob-->>Alice: Hi'); closeDropdowns() } },
        { label: '甘特图', act: () => { wrap('\n```mermaid\n', '\n```\n', 'gantt\n  title 项目计划\n  section 阶段1\n  任务1 :a1, 2024-01-01, 30d'); closeDropdowns() } },
        { label: '饼图', act: () => { wrap('\n```mermaid\n', '\n```\n', 'pie title 分布\n  "A" : 40\n  "B" : 30\n  "C" : 30'); closeDropdowns() } },
      ],
    } as ToolbarDropdown,
    { sep: true },
  ]

  // ── Dropdown toggle ──

  function toggleDropdown(name: string) {
    if (activeDropdown.value === name) {
      activeDropdown.value = null
    } else {
      activeDropdown.value = name
      showEmoji.value = false
    }
  }

  // ── Click outside to close ──
  function onDocClick(e: MouseEvent) {
    const target = e.target as HTMLElement
    if (!target.closest('.toolbar-dropdown-wrap')) {
      closeDropdowns()
    }
  }

  onMounted(() => document.addEventListener('click', onDocClick))
  onBeforeUnmount(() => {
    document.removeEventListener('click', onDocClick)
  })

  return {
    // text manipulation
    wrap,
    prefixLine,
    insertAtCursor,
    setHeading,
    onTab,
    // undo/redo
    undo,
    redo,
    canUndo,
    canRedo,
    // emoji
    showEmoji,
    emojiTab,
    emojiData,
    // dropdown
    activeDropdown,
    toggleDropdown,
    closeDropdowns,
    // toolbar
    toolbar,
    ToolbarItem: {} as ToolbarItem,
    // shortcuts
    onKeyDown,
    // icons for image button in template
    icons,
  }
}
