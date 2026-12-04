import { onBeforeUnmount, ref, watch, type Ref } from 'vue'
import { useRoute } from 'vue-router'
import { getColumnArticles, getColumnNavigation } from '@/api/column'
import type { ColumnDirectory, ColumnNavigation } from '@/types/column'
import { ApiError } from '@/utils/request'
import { columnSlugFromQuery, createColumnRequestGuard } from '@/utils/column-context'

export function useColumnContext(articleID: Readonly<Ref<string | undefined>>) {
  const route = useRoute()
  const navigation = ref<ColumnNavigation | null>(null), navigationLoading = ref(false), navigationError = ref('')
  const directory = ref<ColumnDirectory | null>(null), directoryLoading = ref(false), directoryError = ref('')
  const navGuard = createColumnRequestGuard(), dirGuard = createColumnRequestGuard()
  async function loadDirectory(page = navigation.value?.directory_page || 1) {
    const col = navigation.value?.column.slug
    if (!col) return
    const token = dirGuard.next(); directoryLoading.value = true; directoryError.value = ''
    try { const data = await getColumnArticles(col, page); if (dirGuard.isCurrent(token)) directory.value = data }
    catch (e) { if (dirGuard.isCurrent(token)) directoryError.value = (e as Error).message || '目录加载失败' }
    finally { if (dirGuard.isCurrent(token)) directoryLoading.value = false }
  }
  async function loadNavigation() {
    const id = articleID.value, slug = columnSlugFromQuery(route.query.column), token = navGuard.next()
    dirGuard.invalidate(); directory.value = null; directoryLoading.value = false; directoryError.value = ''
    navigation.value = null; navigationError.value = ''; navigationLoading.value = false
    if (!id || !slug) return
    navigationLoading.value = true
    try {
      const data = await getColumnNavigation(slug, id)
      if (!navGuard.isCurrent(token)) return
      navigation.value = data
      await loadDirectory(data.directory_page)
    } catch (e) { if (navGuard.isCurrent(token) && !(e instanceof ApiError && e.code === 40400)) navigationError.value = (e as Error).message || '专栏导航加载失败' }
    finally { if (navGuard.isCurrent(token)) navigationLoading.value = false }
  }
  watch([articleID, () => route.query.column], loadNavigation, { immediate: true })
  onBeforeUnmount(() => { navGuard.invalidate(); dirGuard.invalidate() })
  return { navigation, navigationLoading, navigationError, directory, directoryLoading, directoryError, loadNavigation, loadDirectory }
}
