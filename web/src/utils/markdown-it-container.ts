import type MarkdownIt from 'markdown-it'
import { renderIconSvg, type AppIconName } from './icons'

// Use `any` for internal markdown-it types that lack type declarations
type StateBlock = any
type Token = any

const TYPES = ['tip', 'info', 'warning', 'danger', 'note'] as const
type AdmonitionType = (typeof TYPES)[number]

const TITLE_MAP: Record<AdmonitionType, string> = {
  tip: '提示',
  info: '信息',
  warning: '注意',
  danger: '警告',
  note: '备注',
}

const TITLE_ICONS: Record<AdmonitionType, AppIconName> = {
  tip: 'lightbulb', info: 'info', warning: 'warning', danger: 'error', note: 'pen',
}

function parseAdmonition(
  state: StateBlock,
  startLine: number,
  endLine: number,
  silent: boolean,
): boolean {
  const startPos = state.bMarks[startLine] + state.tShift[startLine]
  const max = state.eMarks[startLine]

  // Must start with "::: type"
  if (startPos + 4 > max) return false
  const prefix = '::: '
  if (state.src.slice(startPos, startPos + 4) !== prefix) return false

  const typeStr = state.src.slice(startPos + 4, max).trim().toLowerCase()
  if (!TYPES.includes(typeStr as AdmonitionType)) return false
  if (silent) return true

  const admonitionType = typeStr as AdmonitionType

  // Collect content lines until closing ":::"
  let nextLine = startLine + 1
  let contentLines: string[] = []
  let found = false

  while (nextLine < endLine) {
    const lineStart = state.bMarks[nextLine] + state.tShift[nextLine]
    const lineMax = state.eMarks[nextLine]
    const line = state.src.slice(lineStart, lineMax)

    if (line.trim() === ':::') {
      found = true
      break
    }
    contentLines.push(line)
    nextLine++
  }

  if (!found) return false

  const content = contentLines.join('\n')

  // Create tokens
  const tokenOpen = state.push('admonition_open', 'div', 1)
  tokenOpen.block = true
  tokenOpen.meta = { type: admonitionType }
  tokenOpen.attrSet('class', `admonition admonition-${admonitionType}`)

  const tokenTitle = state.push('admonition_title', 'p', 0)
  tokenTitle.content = TITLE_MAP[admonitionType]
  tokenTitle.meta = { type: admonitionType }
  tokenTitle.attrSet('class', 'admonition-title')

  // Render inner content as markdown
  // We store the raw content and render it in the renderer
  const tokenBody = state.push('admonition_body', 'div', 0)
  tokenBody.content = content

  const tokenClose = state.push('admonition_close', 'div', -1)
  tokenClose.block = true

  state.line = nextLine + 1
  return true
}

export default function admonitionPlugin(md: MarkdownIt): void {
  md.block.ruler.before('fence', 'admonition', parseAdmonition, {
    alt: ['paragraph', 'reference', 'blockquote', 'list'],
  })

  md.renderer.rules.admonition_title = (tokens: Token[], idx: number) => {
    const type = tokens[idx].meta.type as AdmonitionType
    return `<p class="admonition-title">${renderIconSvg(TITLE_ICONS[type])} ${md.utils.escapeHtml(tokens[idx].content)}</p>`
  }

  md.renderer.rules.admonition_body = (tokens: Token[], idx: number) => {
    const content = tokens[idx].content
    // Parse and render inner content as markdown, excluding our own admonition rule
    // to prevent nesting issues
    const innerHtml = md.render(content)
    return innerHtml
  }
}
