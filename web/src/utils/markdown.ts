import MarkdownIt from 'markdown-it'
import { renderIconSvg } from './icons'
import anchor from 'markdown-it-anchor'
import hljs from 'highlight.js'
import katex from 'katex'
import admonitionPlugin from './markdown-it-container'
import { isSafeVideoURL } from './media'

/** Stable slug for heading anchors / TOC linking. */
export function slugify(s: string): string {
  return s
    .trim()
    .toLowerCase()
    .replace(/[\s]+/g, '-')
    .replace(/[^\w一-龥-]/g, '')
    .replace(/-+/g, '-')
    .replace(/^-|-$/g, '')
}

const md: MarkdownIt = new MarkdownIt({
  html: false,
  linkify: true,
  breaks: false,
  highlight(code: string, lang: string): string {
    const label = (lang || 'code').toLowerCase()
    const safeLabel = md.utils.escapeHtml(label)

    // Mermaid: output placeholder for async rendering.
    // Must start with <pre so markdown-it uses it as-is (avoids wrapping in <pre><code>).
    if (label === 'mermaid') {
      return (
        `<pre class="mermaid-src" style="display:none">` +
        `<code class="mermaid-code">${md.utils.escapeHtml(code)}</code>` +
        `</pre>`
      )
    }

    let body: string
    if (lang && hljs.getLanguage(lang)) {
      try {
        body = hljs.highlight(code, { language: lang, ignoreIllegals: true }).value
      } catch {
        body = md.utils.escapeHtml(code)
      }
    } else {
      body = hljs.highlightAuto(code).value
    }
    // structure consumed by MarkdownRenderer to add copy buttons
    return (
      `<div class="md-code" data-lang="${safeLabel}">` +
      `<div class="md-code-bar"><span class="md-code-dots"><i></i><i></i><i></i></span>` +
      `<span class="md-code-lang">${safeLabel}</span>` +
      `<button class="md-code-copy" type="button">${renderIconSvg('copy', 14)} 复制</button></div>` +
      `<pre class="hljs"><code>${body}</code></pre>` +
      `</div>`
    )
  },
})

type MarkdownToken = ReturnType<MarkdownIt['parse']>[number]

/** Plain heading labels, without inline Markdown or link destinations. */
function headingText(tokens: MarkdownToken[]): string {
  return tokens.map((token) => {
    if (token.type === 'image') return headingText(token.children ?? []) || token.content
    if (token.type === 'softbreak' || token.type === 'hardbreak') return ' '
    if (['text', 'code_inline', 'math_inline'].includes(token.type)) return token.content
    return ''
  }).join('')
}

md.use(anchor, {
  slugify,
  getTokensText: headingText,
  callback: (token: MarkdownToken, info: { title: string; slug: string }) => {
    // Use the original label without the generated permalink's '#' symbol.
    token.meta = { ...token.meta, tocText: info.title }
  },
  permalink: anchor.permalink.linkInsideHeader({ symbol: '#', placement: 'after' }),
  level: [1, 2, 3, 4],
})

md.use(admonitionPlugin)

const defaultFence = md.renderer.rules.fence!
md.renderer.rules.fence = (tokens, index, options, env, self) => {
  const token = tokens[index]!
  const source = token.content.trim()
  if (token.info.trim() !== 'video' || !isSafeVideoURL(source)) return defaultFence(tokens, index, options, env, self)
  const url = md.utils.escapeHtml(source)
  return `<div class="md-video"><video src="${url}" controls playsinline preload="metadata" aria-label="文章视频">浏览器无法播放此视频。</video></div>\n`
}

// ---- KaTeX inline ($...$) & block ($$...$$) -------------------------------
function renderKatex(tex: string, displayMode: boolean): string {
  try {
    return katex.renderToString(tex, { displayMode, throwOnError: false })
  } catch {
    return md.utils.escapeHtml(tex)
  }
}

md.inline.ruler.after('escape', 'math_inline', (state: any, silent: boolean) => {
  const start = state.pos
  if (state.src[start] !== '$') return false
  if (state.src[start + 1] === '$') return false
  const end = state.src.indexOf('$', start + 1)
  if (end === -1) return false
  const content = state.src.slice(start + 1, end)
  if (!content.trim()) return false
  if (!silent) {
    const token = state.push('math_inline', 'math', 0)
    token.content = content
  }
  state.pos = end + 1
  return true
})

md.block.ruler.before(
  'fence',
  'math_block',
  (state: any, startLine: number, endLine: number, silent: boolean) => {
  const startPos = state.bMarks[startLine] + state.tShift[startLine]
  const max = state.eMarks[startLine]
  if (startPos + 2 > max) return false
  if (state.src.slice(startPos, startPos + 2) !== '$$') return false
  if (silent) return true

  let nextLine = startLine
  let found = false
  let content = ''
  // single-line $$ ... $$
  const firstLine = state.src.slice(startPos + 2, max)
  if (firstLine.trim().endsWith('$$')) {
    content = firstLine.trim().slice(0, -2)
    found = true
  } else {
    content = firstLine + '\n'
    while (++nextLine < endLine) {
      const lineStart = state.bMarks[nextLine] + state.tShift[nextLine]
      const lineMax = state.eMarks[nextLine]
      const line = state.src.slice(lineStart, lineMax)
      if (line.trim().endsWith('$$')) {
        content += line.trim().slice(0, -2)
        found = true
        break
      }
      content += line + '\n'
    }
  }
  if (!found) return false

  const token = state.push('math_block', 'math', 0)
  token.block = true
  token.content = content
  state.line = nextLine + 1
  return true
})

md.renderer.rules.math_inline = (tokens: any, idx: number) =>
  renderKatex(tokens[idx].content, false)
md.renderer.rules.math_block = (tokens: any, idx: number) =>
  `<div class="math-block">${renderKatex(tokens[idx].content, true)}</div>`

export interface TocHeading {
  id: string
  text: string
  level: number
}

/** Render markdown to HTML. */
export function renderMarkdown(src: string): string {
  return md.render(src || '')
}

/** Extract h1–h4 headings (with slug ids) for a table of contents. */
export function extractToc(src: string): TocHeading[] {
  const tokens = md.parse(src || '', {})
  const out: TocHeading[] = []
  for (let i = 0; i < tokens.length; i++) {
    const t = tokens[i]
    if (t.type === 'heading_open') {
      const level = Number(t.tag.slice(1))
      const id = t.attrGet('id')
      // Reuse anchor's actual id, including the suffix for repeated headings.
      if (level <= 4 && id !== null) {
        const text = (t.meta as { tocText?: string } | null)?.tocText ?? ''
        out.push({ id, text, level })
      }
    }
  }
  return out
}
