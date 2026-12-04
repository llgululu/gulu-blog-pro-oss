/** Ordered IDs are the only source of membership and chapter order. */
export function appendColumnArticles(ids: readonly string[], added: readonly string[]): string[] {
  return [...new Set([...ids, ...added])]
}
export function removeColumnArticles(ids: readonly string[], removed: readonly string[]): string[] {
  const rejected = new Set(removed)
  return ids.filter(id => !rejected.has(id))
}
export function moveColumnArticle(ids: readonly string[], id: string, delta: number): string[] {
  const next = [...ids], from = next.indexOf(id), to = from + delta
  if (from < 0 || to < 0 || to >= next.length) return next
  ;[next[from], next[to]] = [next[to], next[from]]
  return next
}
export function reorderColumnPage(ids: readonly string[], offset: number, ordered: readonly string[]): string[] {
  const expected = ids.slice(offset, offset + ordered.length)
  if (offset < 0 || expected.length !== ordered.length || new Set(ordered).size !== ordered.length || ordered.some(id => !expected.includes(id))) throw new Error('目录排序包含无效条目')
  const next = [...ids]
  next.splice(offset, ordered.length, ...ordered)
  return next
}
