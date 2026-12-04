export function columnSlugFromQuery(value: unknown): string | undefined {
  return typeof value === 'string' && value.length <= 128 && /^[A-Za-z0-9_-]+$/.test(value) ? value : undefined
}

export function articleColumnLocation(slug: string, columnSlug?: string) {
  const query: Record<string, string> = {}
  if (columnSlug) query.column = columnSlug
  return { path: `/article/${encodeURIComponent(slug)}`, query }
}

export function createColumnRequestGuard() {
  let generation = 0
  return { next: () => ++generation, isCurrent: (token: number) => token === generation, invalidate: () => { generation++ } }
}
