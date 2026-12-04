<script setup lang="ts">
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { deleteColumn, getAdminColumns, updateColumn } from '@/api/column'
import type { ColumnAdmin, ColumnKind, ColumnStatus } from '@/types/column'
import { createColumnRequestGuard } from '@/utils/column-context'
import { useTitle } from '@/composables/useTitle'
import { useConfirm } from '@/composables/useConfirm'
import { useToast } from '@/composables/useToast'
import EmptyState from '@/components/common/EmptyState.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Pagination from '@/components/common/Pagination.vue'

const route = useRoute(), router = useRouter(), toast = useToast(), { confirm } = useConfirm()
useTitle().setTitle('专栏管理')
const read = (name: string) => typeof route.query[name] === 'string' ? route.query[name] as string : ''
const searchInput = ref<HTMLInputElement | null>(null)
const query = ref(read('keyword')), kind = ref(read('kind') as ColumnKind | ''), status = ref(read('status') as ColumnStatus | '')
const page = computed(() => Math.max(1, Number(read('page')) || 1))
const pinningID = ref('')
const rows = ref<ColumnAdmin[]>([]), total = ref(0), loading = ref(true), error = ref(''), busy = ref(false)
const pageCount = computed(() => Math.max(1, Math.ceil(total.value / 10)))
const hasFilters = computed(() => !!(read('keyword') || read('kind') || read('status')))
const guard = createColumnRequestGuard()
let timer = 0
const composing = ref(false)
async function load() {
  const token = guard.next(); loading.value = true; error.value = ''
  try {
    const data = await getAdminColumns({ page: page.value, page_size: 10, keyword: read('keyword'), kind: read('kind') as ColumnKind | '', status: read('status') as ColumnStatus | '' })
    if (!guard.isCurrent(token)) return
    rows.value = data.list; total.value = data.total
    if (page.value > pageCount.value) await commit(pageCount.value)
  } catch (e) { if (guard.isCurrent(token)) error.value = (e as Error).message || '专栏读取失败' }
  finally { if (guard.isCurrent(token)) loading.value = false }
}
async function commit(p = 1) { const target = { query: { keyword: query.value.trim() || undefined, kind: kind.value || undefined, status: status.value || undefined, page: p > 1 ? p : undefined } }; if (router.resolve(target).fullPath === route.fullPath) await load(); else await router.replace(target) }
function onEnter(event: KeyboardEvent) { if (composing.value || event.isComposing) return; event.preventDefault(); window.clearTimeout(timer); void commit() }
function search() { if (composing.value) return; guard.invalidate(); window.clearTimeout(timer); timer = window.setTimeout(() => { void commit() }, 300) }
function clear() { query.value = ''; window.clearTimeout(timer); void commit(); searchInput.value?.focus() }
function resetFilters() { query.value = ''; kind.value = ''; status.value = ''; window.clearTimeout(timer); void commit() }
async function publish(c: ColumnAdmin) {
  if (busy.value) return; busy.value = true
  try { await updateColumn(c.id, { status: c.status === 'published' ? 'draft' : 'published' }); toast.success(c.status === 'published' ? '专栏已下架' : '专栏已发布'); await load() }
  catch (e) { toast.error((e as Error).message) } finally { busy.value = false }
}
async function toggleTop(c: ColumnAdmin, moveToTop = false) {
  if (busy.value) return
  const nextTop = moveToTop || !c.is_top
  busy.value = true; pinningID.value = c.id
  try {
    await updateColumn(c.id, { is_top: nextTop, move_to_top: moveToTop })
    await commit(nextTop ? 1 : page.value)
    toast.success(moveToTop ? '已移到最前' : nextTop ? '已置顶' : '已取消置顶')
  } catch (e) { toast.error((e as Error).message || '置顶状态保存失败') }
  finally { busy.value = false; pinningID.value = '' }
}
async function remove(c: ColumnAdmin) {
  if (!await confirm({ title: '删除专栏', message: `删除「${c.name}」？专栏的收录关系会被解除，文章仍然保留。`, confirmText: '删除专栏', danger: true })) return
  busy.value = true
  try { await deleteColumn(c.id); toast.success('专栏已删除'); await load() } catch (e) { toast.error((e as Error).message) } finally { busy.value = false }
}
watch(() => route.query, () => { query.value = read('keyword'); kind.value = read('kind') as ColumnKind | ''; status.value = read('status') as ColumnStatus | ''; void load() }, { immediate: true })
onBeforeUnmount(() => { guard.invalidate(); window.clearTimeout(timer) })
</script>

<template>
  <div class="flex flex-col gap-5">
    <AdminToolbar label="专栏筛选与操作" align="end">
      <div class="flex-1 min-w-44"><label for="columns-search" class="sr-only">搜索专栏</label><div class="relative"><input id="columns-search" ref="searchInput" v-model="query" class="input pr-12" placeholder="输入专栏名称" @input="search" @compositionstart="composing = true" @compositionend="composing = false; search()" @keydown.enter="onEnter" /><button v-if="query" type="button" class="absolute right-1 top-1 btn btn-ghost px-3" aria-label="清除搜索" @click="clear">×</button></div></div>
      <div><label for="columns-kind" class="sr-only">类型</label><select id="columns-kind" v-model="kind" class="input" @change="commit()"><option value="">全部类型</option><option value="tutorial">系列教程</option><option value="collection">主题合集</option></select></div>
      <div><label for="columns-status" class="sr-only">发布状态</label><select id="columns-status" v-model="status" class="input" @change="commit()"><option value="">全部状态</option><option value="draft">草稿</option><option value="published">已发布</option></select></div>
      <template #actions><RouterLink to="/admin/columns/new" class="btn btn-primary">新建专栏</RouterLink></template>
    </AdminToolbar>
    <div class="card overflow-hidden" :aria-busy="loading || busy">
      <div class="flex flex-wrap items-center justify-between gap-2 px-4 py-3 border-b" style="border-color: var(--border)">
        <h2 class="text-sm font-medium">{{ hasFilters ? '筛选结果' : '专栏列表' }}</h2>
        <span class="meta-mono" role="status">{{ loading ? '正在加载…' : error ? '加载失败' : `共 ${total} 个专栏` }}</span>
      </div>
      <LoadingSpinner v-if="loading" />
      <div v-else-if="error" class="p-6 text-center" role="alert">
        <p class="text-sm">{{ error }}</p>
        <button type="button" class="btn btn-ghost mt-3" @click="load">重新加载专栏</button>
      </div>
      <EmptyState v-else-if="!rows.length" :title="hasFilters ? '没有符合条件的专栏' : '还没有专栏'" :description="hasFilters ? '调整类型、状态或名称搜索后再试。' : '可以创建专栏，再收录已有文章。'">
        <button v-if="hasFilters" type="button" class="btn btn-ghost mt-4" @click="resetFilters">重置筛选</button>
        <RouterLink v-else to="/admin/columns/new" class="btn btn-primary mt-4">新建第一个专栏</RouterLink>
      </EmptyState>
      <div v-else class="overflow-x-auto" role="region" aria-label="专栏管理表格，可横向滚动查看完整信息" tabindex="0">
        <table class="admin-content-table w-full min-w-[1100px] table-fixed text-sm">
          <colgroup>
            <col style="width:240px" />
            <col style="width:260px" />
            <col style="width:120px" />
            <col style="width:100px" />
            <col style="width:120px" />
            <col style="width:260px" />
          </colgroup>
          <thead>
            <tr class="meta-mono text-left" style="background: var(--bg-tertiary)">
              <th scope="col" class="px-4 py-3 font-normal">专栏</th>
              <th scope="col" class="px-4 py-3 font-normal">摘要</th>
              <th scope="col" class="px-4 py-3 font-normal whitespace-nowrap">类型</th>
              <th scope="col" class="px-4 py-3 font-normal whitespace-nowrap">状态</th>
              <th scope="col" class="px-4 py-3 font-normal whitespace-nowrap">文章</th>
              <th scope="col" class="px-4 py-3 font-normal whitespace-nowrap text-right">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="c in rows" :key="c.id" class="border-t" style="border-color: var(--border)">
              <td class="px-4 py-3">
                <div class="flex items-start gap-2 min-w-0">
                  <span v-if="c.is_top" class="tag-chip shrink-0" style="background:var(--accent);color:var(--on-accent)">顶</span>
                  <RouterLink :to="`/admin/columns/${c.id}/edit`" class="min-w-0 flex-1 line-clamp-2 break-words [overflow-wrap:anywhere] hover:text-[var(--accent)]" :title="c.name">{{ c.name }}</RouterLink>
                </div>
              </td>
              <td class="px-4 py-3">
                <p class="line-clamp-2 break-words [overflow-wrap:anywhere] text-xs leading-5" style="color:var(--text-secondary)" :title="c.summary || undefined">{{ c.summary || '—' }}</p>
              </td>
              <td class="px-4 py-3">
                <span class="tag-chip whitespace-nowrap">{{ c.kind === 'tutorial' ? '系列教程' : '主题合集' }}</span>
                <p v-if="c.kind === 'tutorial'" class="meta-mono mt-1" style="color: var(--text-secondary)">{{ c.progress === 'completed' ? '已完结' : '连载中' }}</p>
              </td>
              <td class="px-4 py-3">
                <button
                  class="tag-chip whitespace-nowrap"
                  :title="c.status === 'published' ? '转为草稿' : '发布专栏'"
                  :style="c.status === 'published'
                    ? 'background:rgba(var(--accent-2-rgb),0.16);color:var(--accent-2)'
                    : 'background:var(--bg-tertiary);color:var(--text-secondary)'"
                  :disabled="busy"
                  @click="publish(c)"
                >
                  {{ c.status === 'published' ? '已发布' : '草稿' }}
                </button>
              </td>
              <td class="px-4 py-3 meta-mono whitespace-nowrap">
                <div :title="`已公开 ${c.article_count} 篇`">公开 {{ c.article_count }}</div>
                <div :title="`已收录 ${c.total_article_count} 篇`">收录 {{ c.total_article_count }}</div>
              </td>
              <td class="px-4 py-3">
                <div class="flex flex-wrap items-center justify-end gap-x-3 gap-y-2">
                  <button v-if="c.is_top" type="button" class="meta-mono whitespace-nowrap hover:text-[var(--accent)] disabled:opacity-50" :disabled="busy" @click="toggleTop(c, true)">移到最前</button>
                  <button type="button" class="meta-mono whitespace-nowrap hover:text-[var(--accent)] disabled:opacity-50" :disabled="busy" :aria-busy="pinningID === c.id" @click="toggleTop(c)">{{ c.is_top ? '取消置顶' : '置顶' }}</button>
                  <RouterLink :to="`/admin/columns/${c.id}/edit`" class="meta-mono hover:text-[var(--accent)]">编辑</RouterLink>
                  <button class="meta-mono" style="color: #f87171" :disabled="busy" @click="remove(c)">删除</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
    <Pagination v-if="!error && total > 0" :page="page" :page-count="pageCount" @update:page="commit" />
  </div>
</template>

<style scoped>
.admin-content-table td { vertical-align: top; }
button:focus-visible, select:focus-visible, a:focus-visible, [role="region"]:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
</style>
