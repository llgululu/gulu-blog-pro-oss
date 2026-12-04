import { computed, onBeforeUnmount, reactive, ref, watch, type Ref } from 'vue'
import { getAdminArticleColumns, addArticleToColumn, removeArticleFromColumn } from '@/api/column'
import type { ColumnAdmin } from '@/types/column'
import { membershipDelta, restoreMembershipSelection, saveMembershipDelta, type ArticleColumnSaveState, type MembershipFailure } from '@/utils/column-membership'
import { createColumnRequestGuard } from '@/utils/column-context'

export function useColumnMembership(articleID: Readonly<Ref<string | undefined>>) {
  const state = reactive<ArticleColumnSaveState>({ articleID: undefined, confirmed: [], selected: [] })
  const ready = ref(false), loading = ref(false), saving = ref(false), error = ref(''), localWarning = ref('')
  const memberships = ref<ColumnAdmin[]>([]), failures = ref<MembershipFailure[]>([])
  const draft = ref<unknown>(null)
  const guard = createColumnRequestGuard()
  const dirty = computed(() => {
    const delta = membershipDelta(state.confirmed, state.selected)
    return ready.value && (delta.add.length > 0 || delta.remove.length > 0)
  })
  function key(id = state.articleID) { return `blog-column-draft-${id || 'new'}` }
  function persistLocal() {
    try {
      if (dirty.value) localStorage.setItem(key(), JSON.stringify({ column_ids: state.selected }))
      else if (!draft.value) localStorage.removeItem(key())
    } catch { localWarning.value = '当前浏览器无法保留专栏选择草稿，请在离开前完成保存。' }
  }
  function setSelected(ids: string[]) { state.selected = [...new Set(ids)]; draft.value = null; persistLocal() }
  function readDraft() { try { draft.value = JSON.parse(localStorage.getItem(key()) || 'null') } catch { draft.value = null } }
  function restoreDraft() { state.selected = restoreMembershipSelection(draft.value, state.confirmed, ready.value).selected; draft.value = null; persistLocal() }
  function discardDraft() { draft.value = null; try { localStorage.removeItem(key()) } catch { /* server state is still intact */ } }
  async function load() {
    const id = articleID.value, token = guard.next()
    loading.value = true; ready.value = false; error.value = ''; failures.value = []
    state.articleID = id
    try {
      const cols = id ? await getAdminArticleColumns(id) : []
      if (!guard.isCurrent(token)) return
      memberships.value = cols
      state.confirmed = cols.map(c => c.id); state.selected = [...state.confirmed]
      ready.value = true; readDraft()
    } catch (e) { if (guard.isCurrent(token)) error.value = (e as Error).message || '专栏关联读取失败' }
    finally { if (guard.isCurrent(token)) loading.value = false }
  }
  async function write(columnID: string, id: string, include: boolean) {
    if (include) await addArticleToColumn(columnID, id)
    else await removeArticleFromColumn(columnID, id)
  }
  async function retry() {
    if (!ready.value || !state.articleID || saving.value) return false
    saving.value = true
    try {
      const id = state.articleID
      const result = await saveMembershipDelta(state.confirmed, state.selected, (column, include) => write(column, id, include))
      state.confirmed = result.confirmed; failures.value = result.failed; persistLocal()
      if (!result.failed.length) discardDraft()
      return result.failed.length === 0
    } finally { saving.value = false }
  }
  watch(articleID, id => { if (id !== state.articleID || !ready.value) void load() }, { immediate: true })
  onBeforeUnmount(() => guard.invalidate())
  return { state, ready, loading, saving, error, localWarning, memberships, failures, draft, dirty, load, setSelected, persistLocal, restoreDraft, discardDraft, retry, write }
}
