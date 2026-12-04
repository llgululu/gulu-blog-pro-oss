import type { Diagnostic } from '@codemirror/lint'
import { javascript } from '@codemirror/lang-javascript'
import { css } from '@codemirror/lang-css'
import type { CustomizationLanguage } from '@/types/customization'

// Lezer 解析器/游标的结构化子集，避免直接依赖传递包 @lezer/common 的类型
interface LezerCursor {
  readonly from: number
  readonly to: number
  readonly type: { readonly isError: boolean }
  next(): boolean
}
interface LezerParser {
  parse(code: string): { cursor(): LezerCursor }
}

const VOID_ELEMENTS = new Set([
  'area', 'base', 'br', 'col', 'embed', 'hr', 'img', 'input', 'link',
  'meta', 'param', 'source', 'track', 'wbr',
])
// 内容按原文处理的元素：其中的 < 不应参与标签配平
const RAW_TEXT_ELEMENTS = new Set(['script', 'style', 'textarea', 'title'])

// 解析器实例按需取一次；同一 parser 重复 parse 是安全的
let jsParser: LezerParser | null = null
let cssParser: LezerParser | null = null

function collectParserErrors(parser: LezerParser, code: string): { from: number; to: number }[] {
  const tree = parser.parse(code)
  const errors: { from: number; to: number }[] = []
  const cursor = tree.cursor()
  do {
    if (cursor.type.isError) errors.push({ from: cursor.from, to: cursor.to })
  } while (cursor.next())
  return errors
}

function expandRange(from: number, to: number, code: string): { from: number; to: number } {
  // 零宽诊断在编辑器里不可见，至少覆盖一个字符
  if (to > from) return { from, to }
  const nextBreak = code.indexOf('\n', from)
  return { from, to: nextBreak === -1 ? Math.min(from + 1, code.length) : nextBreak }
}

function lintJs(code: string): Diagnostic[] {
  // 定制代码以经典脚本执行：new Function 同样禁止 import/export 与顶层 await，
  // 编译不通过的代码在前台必然抛 SyntaxError，用它做零误报判定。
  let engineError: string | null = null
  try {
    new Function(code) // 只编译不执行
  } catch (error) {
    if (error instanceof SyntaxError) engineError = error.message
  }
  jsParser ??= javascript().language.parser
  const errors = collectParserErrors(jsParser, code)
  // 引擎报错时 Lezer 的定位是权威错误；引擎通过时 Lezer 的 error 节点
  // 可能是解析器不认识的新语法，降级为警告避免误报。
  const severity: Diagnostic['severity'] = engineError ? 'error' : 'warning'
  return errors.map(({ from, to }, index) => ({
    ...expandRange(from, to, code),
    severity,
    message: index === 0 && engineError
      ? `无法解析的 JavaScript：${engineError}`
      : '无法解析的 JavaScript 语法',
  })).concat(engineError && errors.length === 0 ? [{
    from: 0,
    to: code.length,
    severity: 'error' as const,
    message: `存在语法错误：${engineError}（解析器未能定位，请检查最近修改）`,
  }] : [])
}

function lintCssDelimiters(code: string): Diagnostic[] {
  const pairs: Record<string, string> = { '{': '}', '[': ']', '(': ')' }
  const closers = new Set(['}', ']', ')'])
  const stack: { open: string; from: number }[] = []
  const diagnostics: Diagnostic[] = []
  let i = 0
  while (i < code.length) {
    const ch = code[i]
    if (ch === '/' && code[i + 1] === '*') {
      const end = code.indexOf('*/', i + 2)
      if (end === -1) {
        diagnostics.push({ from: i, to: Math.min(i + 2, code.length), severity: 'error', message: '注释缺少闭合的 */' })
        break
      }
      i = end + 2
      continue
    }
    if (ch === '"' || ch === "'") {
      let j = i + 1
      while (j < code.length && code[j] !== ch && code[j] !== '\n') {
        j += code[j] === '\\' ? 2 : 1
      }
      if (j >= code.length || code[j] === '\n') {
        diagnostics.push({ from: i, to: Math.min(i + 1, code.length), severity: 'error', message: '字符串未闭合' })
        break
      }
      i = j + 1
      continue
    }
    if (ch in pairs) stack.push({ open: ch, from: i })
    else if (closers.has(ch)) {
      const top = stack.pop()
      if (!top || pairs[top.open] !== ch) {
        diagnostics.push({ from: i, to: i + 1, severity: 'error', message: `多余的或不匹配的 “${ch}”` })
      }
    }
    i += 1
  }
  for (const { open, from } of stack) {
    diagnostics.push({ from, to: from + 1, severity: 'error', message: `“${open}” 没有闭合` })
  }
  return diagnostics
}

function lintCss(code: string): Diagnostic[] {
  cssParser ??= css().language.parser
  const parserErrors = collectParserErrors(cssParser, code)
  const diagnostics: Diagnostic[] = parserErrors.map(({ from, to }) => ({
    ...expandRange(from, to, code),
    severity: 'error',
    message: '无法解析的 CSS 语法',
  }))
  const overlapsParserError = (from: number, to: number) =>
    parserErrors.some(({ from: ef, to: et }) => from >= ef && from < et + 8 && to > ef)
  for (const diagnostic of lintCssDelimiters(code)) {
    if (!overlapsParserError(diagnostic.from, diagnostic.to)) diagnostics.push(diagnostic)
  }
  return diagnostics
}

function lintHtml(code: string): Diagnostic[] {
  const diagnostics: Diagnostic[] = []
  const tagPattern = /<(\/?)([a-zA-Z][\w:-]*)((?:"[^"]*"|'[^']*'|[^>"'])*)>/g
  const stack: { name: string; from: number; to: number }[] = []
  let match: RegExpExecArray | null
  while ((match = tagPattern.exec(code))) {
    const [full, closing, rawName, attrs] = match
    const name = rawName.toLowerCase()
    const from = match.index
    const to = from + full.length
    if (closing) {
      if (!stack.length) {
        diagnostics.push({ from, to, severity: 'error', message: `多余的闭合标签 </${name}>，前面没有需要闭合的同名标签` })
        continue
      }
      if (stack.some((entry) => entry.name === name)) {
        // 交叉嵌套：把被跳过的未闭合标签逐一指出
        while (stack.length && stack[stack.length - 1].name !== name) {
          const skipped = stack.pop()!
          diagnostics.push({ from, to, severity: 'error', message: `</${name}> 与未闭合的 <${skipped.name}> 不匹配（标签交叉嵌套）` })
        }
        stack.pop()
      } else {
        const expected = stack[stack.length - 1].name
        diagnostics.push({ from, to, severity: 'error', message: `多余的闭合标签 </${name}>，此处应闭合的是 <${expected}>` })
      }
      continue
    }
    if (/\/\s*$/.test(attrs) || VOID_ELEMENTS.has(name)) continue
    stack.push({ name, from, to })
    if (RAW_TEXT_ELEMENTS.has(name)) {
      // 跳过 script/style 等原始文本内容，其中的 "<" 不当作标签
      const closeIndex = code.toLowerCase().indexOf(`</${name}`, tagPattern.lastIndex)
      if (closeIndex === -1) break
      tagPattern.lastIndex = closeIndex
    }
  }
  for (const { name, from, to } of stack) {
    diagnostics.push({ from, to, severity: 'error', message: `<${name}> 标签没有闭合` })
  }
  return diagnostics
}

export function lintCustomizationCode(language: CustomizationLanguage, code: string): Diagnostic[] {
  if (!code.trim()) return []
  if (language === 'js') return lintJs(code)
  if (language === 'css') return lintCss(code)
  return lintHtml(code)
}
