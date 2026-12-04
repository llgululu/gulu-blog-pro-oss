import MarkdownIt from 'markdown-it'

const parser = new MarkdownIt({ html: false })
type Token = ReturnType<MarkdownIt['parse']>[number]
function tokenText(tokens: Token[]): string {
  return tokens.map(token => {
    if (token.children) return tokenText(token.children)
    if (['text', 'code_inline', 'code_block', 'fence'].includes(token.type)) return token.content
    return ' '
  }).join('')
}
/** Excerpts and metadata never expose raw Markdown syntax or link destinations. */
export function columnDescriptionText(source: string, format?: string): string {
  const text = format === 'markdown' ? tokenText(parser.parse(source, {})) : source
  return text.replace(/\s+/g, ' ').trim()
}
