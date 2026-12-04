<script setup lang="ts">
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import { onMounted, ref } from 'vue'
import draggable from 'vuedraggable'
import {
  getAdminNavMenus,
  createNavMenu,
  updateNavMenu,
  deleteNavMenu,
  reorderNavMenus,
} from '@/api/nav-menu'
import { useTitle } from '@/composables/useTitle'
import { useToast } from '@/composables/useToast'
import { useConfirm } from '@/composables/useConfirm'
import { useNavMenuStore } from '@/stores/navMenu'
import IconPicker from '@/components/common/IconPicker.vue'
import type { NavMenuTreeItem, NavMenuInput, ReorderItem } from '@/types/nav-menu'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import NavIcon from '@/components/common/NavIcon.vue'

const { setTitle } = useTitle()
const toast = useToast()
const { confirm } = useConfirm()
const navStore = useNavMenuStore()

const iconUploading = ref(false)

const list = ref<NavMenuTreeItem[]>([])
const loading = ref(true)
const showModal = ref(false)
const editing = ref<{ id: string } | null>(null)
const form = ref<NavMenuInput>({
  label: '',
  type: 'internal',
  url: '',
  target: '_self',
  parent_id: '',
  sort_order: 0,
  icon: '',
})

const typeLabels: Record<string, string> = {
  internal: '内部',
  external: '外部',
  anchor: '锚点',
}

async function load() {
  loading.value = true
  try {
    list.value = await getAdminNavMenus()
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  form.value = { label: '', type: 'internal', url: '/', target: '_self', parent_id: '', sort_order: 0, icon: '' }
  showModal.value = true
}

function openCreateChild(parent: NavMenuTreeItem) {
  editing.value = null
  form.value = { label: '', type: 'internal', url: '/', target: '_self', parent_id: parent.id, sort_order: 0, icon: '' }
  showModal.value = true
}

function openEdit(item: NavMenuTreeItem, parentId?: string) {
  editing.value = { id: item.id }
  form.value = {
    label: item.label,
    type: item.type,
    url: item.url,
    target: item.target || '_self',
    parent_id: parentId || '',
    sort_order: item.sort_order,
    icon: item.icon || '',
  }
  showModal.value = true
}

async function submit() {
  if (!form.value.label.trim()) return toast.warning('请输入标签')
  if (!form.value.url.trim()) return toast.warning('请输入链接')
  try {
    const payload = { ...form.value }
    if (!payload.parent_id) delete payload.parent_id
    if (!payload.icon) delete payload.icon
    if (editing.value) {
      await updateNavMenu(editing.value.id, payload)
      toast.success('已更新')
    } else {
      await createNavMenu(payload)
      toast.success('已创建')
    }
    showModal.value = false
    navStore.invalidate()
    load()
  } catch (e) {
    toast.error((e as Error).message)
  }
}

async function remove(item: NavMenuTreeItem) {
  const hasChildren = item.children && item.children.length > 0
  const msg = hasChildren
    ? `删除菜单「${item.label}」？其下所有子菜单也将被删除。`
    : `删除菜单「${item.label}」？`
  const ok = await confirm({ title: '删除菜单', message: msg, danger: true, confirmText: '删除' })
  if (!ok) return
  try {
    await deleteNavMenu(item.id)
    toast.success('已删除')
    navStore.invalidate()
    load()
  } catch (e) {
    toast.error((e as Error).message)
  }
}

async function onDragEnd() {
  const items: ReorderItem[] = []
  list.value.forEach((parent, pi) => {
    items.push({ id: parent.id, sort_order: pi + 1 })
    if (parent.children) {
      parent.children.forEach((child, ci) => {
        items.push({ id: child.id, parent_id: parent.id, sort_order: ci + 1 })
      })
    }
  })
  try {
    await reorderNavMenus(items)
    navStore.invalidate()
    toast.success('排序已更新')
  } catch (e) {
    toast.error((e as Error).message)
    load()
  }
}

async function onChildDragEnd(_parent: NavMenuTreeItem) {
  await onDragEnd()
}

onMounted(() => {
  setTitle('导航配置')
  load()
})
</script>

<template>
  <div class="flex flex-col gap-5">
    <AdminToolbar label="导航操作">
      <span class="meta-mono" role="status">{{ loading ? '正在加载…' : `共 ${list.length} 个顶级菜单` }}</span>
      <template #actions>
        <button type="button" class="btn btn-primary" @click="openCreate">+ 新建菜单</button>
      </template>
    </AdminToolbar>

    <div class="card overflow-hidden">
      <LoadingSpinner v-if="loading" />
      <EmptyState v-else-if="!list.length" title="还没有导航菜单" description="点击上方按钮添加第一个菜单项" />
      <div v-else class="p-4">
        <draggable
          :list="list"
          item-key="id"
          handle=".drag-handle"
          group="parents"
          @end="onDragEnd"
        >
          <template #item="{ element: parent }">
            <div class="mb-2">
              <!-- parent row -->
              <div
                class="flex items-center gap-3 px-3 py-2.5 rounded-md transition-colors hover:bg-[var(--bg-tertiary)]"
              >
                <span class="drag-handle cursor-grab active:cursor-grabbing text-[var(--text-tertiary)] select-none">
                  <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
                    <circle cx="9" cy="6" r="1.5"/><circle cx="15" cy="6" r="1.5"/>
                    <circle cx="9" cy="12" r="1.5"/><circle cx="15" cy="12" r="1.5"/>
                    <circle cx="9" cy="18" r="1.5"/><circle cx="15" cy="18" r="1.5"/>
                  </svg>
                </span>
                <NavIcon v-if="parent.icon" :icon="parent.icon" :size="14" />
                <span class="text-sm font-medium" style="color: var(--text-primary)">{{ parent.label }}</span>
                <span class="meta-mono text-xs" style="color: var(--text-tertiary)">{{ parent.url }}</span>
                <span
                  class="px-1.5 py-0.5 rounded text-xs meta-mono"
                  :style="{
                    background: parent.type === 'external' ? 'rgba(234,179,8,0.15)' : parent.type === 'anchor' ? 'rgba(168,85,247,0.15)' : 'rgba(34,197,94,0.15)',
                    color: parent.type === 'external' ? '#eab308' : parent.type === 'anchor' ? '#a855f7' : '#22c55e',
                  }"
                >{{ typeLabels[parent.type] }}</span>
                <div class="flex-1" />
                <button class="meta-mono text-xs hover:text-[var(--accent)]" @click="openCreateChild(parent)">+ 子菜单</button>
                <button class="meta-mono text-xs hover:text-[var(--accent)]" @click="openEdit(parent)">编辑</button>
                <button class="meta-mono text-xs" style="color: #f87171" @click="remove(parent)">删除</button>
              </div>

              <!-- children rows -->
              <draggable
                v-if="parent.children && parent.children.length"
                :list="parent.children"
                item-key="id"
                handle=".drag-handle"
                group="children"
                class="ml-8 pl-3 mt-1 flex flex-col gap-1"
                style="border-left: 2px solid var(--border)"
                @end="onChildDragEnd(parent)"
              >
                <template #item="{ element: child }">
                  <div
                    class="flex items-center gap-3 px-3 py-2 rounded-md transition-colors hover:bg-[var(--bg-tertiary)]"
                  >
                    <span class="drag-handle cursor-grab active:cursor-grabbing text-[var(--text-tertiary)] select-none">
                      <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor">
                        <circle cx="9" cy="6" r="1.5"/><circle cx="15" cy="6" r="1.5"/>
                        <circle cx="9" cy="12" r="1.5"/><circle cx="15" cy="12" r="1.5"/>
                        <circle cx="9" cy="18" r="1.5"/><circle cx="15" cy="18" r="1.5"/>
                      </svg>
                    </span>
                    <NavIcon v-if="child.icon" :icon="child.icon" :size="13" />
                    <span class="text-sm" style="color: var(--text-primary)">{{ child.label }}</span>
                    <span class="meta-mono text-xs" style="color: var(--text-tertiary)">{{ child.url }}</span>
                    <span
                      class="px-1.5 py-0.5 rounded text-xs meta-mono"
                      :style="{
                        background: child.type === 'external' ? 'rgba(234,179,8,0.15)' : child.type === 'anchor' ? 'rgba(168,85,247,0.15)' : 'rgba(34,197,94,0.15)',
                        color: child.type === 'external' ? '#eab308' : child.type === 'anchor' ? '#a855f7' : '#22c55e',
                      }"
                    >{{ typeLabels[child.type] }}</span>
                    <div class="flex-1" />
                    <button class="meta-mono text-xs hover:text-[var(--accent)]" @click="openEdit(child, parent.id)">编辑</button>
                    <button class="meta-mono text-xs" style="color: #f87171" @click="remove(child)">删除</button>
                  </div>
                </template>
              </draggable>
            </div>
          </template>
        </draggable>
      </div>
    </div>

    <!-- modal -->
    <Teleport to="body">
      <Transition name="fade">
        <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
          <div class="modal-surface w-full max-w-md p-6">
            <h3 class="font-display text-lg mb-4">{{ editing ? '编辑菜单' : '新建菜单' }}</h3>
            <div class="flex flex-col gap-3">
              <div>
                <div class="meta-mono mb-1">标签</div>
                <input v-model="form.label" class="input" placeholder="菜单名称" />
              </div>
              <div>
                <div class="meta-mono mb-1">链接类型</div>
                <select v-model="form.type" class="input">
                  <option value="internal">内部链接</option>
                  <option value="external">外部链接</option>
                  <option value="anchor">锚点链接</option>
                </select>
              </div>
              <div>
                <div class="meta-mono mb-1">URL</div>
                <input v-model="form.url" class="input font-mono" placeholder="/articles 或 https://..." />
              </div>
              <div v-if="!editing || true">
                <div class="meta-mono mb-1">父级菜单</div>
                <select v-model="form.parent_id" class="input">
                  <option value="">无（顶级）</option>
                  <option v-for="p in list" :key="p.id" :value="p.id">{{ p.label }}</option>
                </select>
              </div>
              <label class="flex items-center gap-2 text-sm cursor-pointer">
                <input v-model="form.target" type="checkbox" true-value="_blank" false-value="_self" class="accent-[var(--accent)]" />
                在新标签页中打开
              </label>
              <div>
                <div class="meta-mono mb-1">图标 (可选)</div>
                <IconPicker v-model="form.icon" @busy="iconUploading = $event" />
                <div v-if="form.icon" class="flex items-center gap-2 mt-2 text-xs" style="color: var(--text-secondary)">
                  预览：
                  <span class="inline-flex items-center gap-1 px-2 py-1 rounded" style="background: var(--bg-tertiary)">
                    <NavIcon :icon="form.icon" :size="14" />
                    {{ form.label || '菜单名' }}
                  </span>
                </div>
              </div>
            </div>
            <div class="flex justify-end gap-3 mt-6">
              <button class="btn btn-ghost" @click="showModal = false">取消</button>
              <button class="btn btn-primary" :disabled="iconUploading" @click="submit">保存</button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

