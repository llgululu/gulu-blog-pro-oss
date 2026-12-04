export interface MembershipFailure { columnID: string; include: boolean; message: string }
export interface MembershipSaveResult { confirmed: string[]; failed: MembershipFailure[] }

export function membershipDelta(confirmed: readonly string[], selected: readonly string[]) {
  const before = new Set(confirmed), after = new Set(selected)
  return { add: [...after].filter(id => !before.has(id)), remove: [...before].filter(id => !after.has(id)) }
}

export async function saveMembershipDelta(
  confirmed: readonly string[], selected: readonly string[],
  write: (columnID: string, include: boolean) => Promise<void>,
): Promise<MembershipSaveResult> {
  const next = new Set(confirmed)
  const failed: MembershipFailure[] = []
  const delta = membershipDelta(confirmed, selected)
  for (const [ids, include] of [[delta.add, true], [delta.remove, false]] as const) {
    for (const columnID of ids) {
      try {
        await write(columnID, include)
        if (include) next.add(columnID)
        else next.delete(columnID)
      } catch (error) {
        failed.push({ columnID, include, message: error instanceof Error ? error.message : '专栏关联保存失败' })
      }
    }
  }
  return { confirmed: [...next], failed }
}

export function restoreMembershipSelection(draft: unknown, serverIDs: readonly string[], loaded: boolean) {
  if (!loaded) return { ready: false, selected: [...serverIDs] }
  const ids = draft && typeof draft === 'object' ? (draft as Record<string, unknown>).column_ids : undefined
  const valid = Array.isArray(ids) && ids.every(id => typeof id === 'string' && id.length > 0)
  return { ready: true, selected: valid ? [...new Set(ids as string[])] : [...serverIDs] }
}

export interface ArticleColumnSaveState { articleID?: string; slug?: string; confirmed: string[]; selected: string[] }
export interface ArticleColumnSaveOps<T> {
  create: (payload: T) => Promise<{ id: string; slug: string }>
  update: (id: string, payload: T) => Promise<unknown>
  write: (columnID: string, articleID: string, include: boolean) => Promise<unknown>
}
export interface ArticleColumnSaveResult extends MembershipSaveResult { id: string; slug?: string; complete: boolean }

export async function persistArticleWithMembership<T>(
  state: ArticleColumnSaveState, payload: T, ops: ArticleColumnSaveOps<T>,
): Promise<ArticleColumnSaveResult> {
  if (state.articleID) await ops.update(state.articleID, payload)
  else {
    const created = await ops.create(payload)
    state.articleID = created.id
    state.slug = created.slug
  }
  const articleID = state.articleID
  const result = await saveMembershipDelta(state.confirmed, state.selected, async (id, include) => {
    await ops.write(id, articleID, include)
  })
  state.confirmed = result.confirmed
  return { ...result, id: articleID, slug: state.slug, complete: result.failed.length === 0 }
}
