<script setup lang="ts">
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import { computed, onMounted, ref } from 'vue'
import {
  createCategory,
  deleteCategory,
  getAdminCategories,
  updateCategory,
} from '@/api/category'
import { useTitle } from '@/composables/useTitle'
import { useToast } from '@/composables/useToast'
import { useConfirm } from '@/composables/useConfirm'
import { isValidSlug, SLUG_CHARACTERS_HINT } from '@/utils/slug'
import SlugInput from '@/components/common/SlugInput.vue'
import type { Category } from '@/types/category'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Pagination from '@/components/common/Pagination.vue'

const { setTitle } = useTitle()
const toast = useToast()
const { confirm } = useConfirm()

const list = ref<Category[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const loading = ref(true)
const showModal = ref(false)
const editing = ref<Category | null>(null)
const form = ref({ name: '', slug: '', description: '' })

const pageCount = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

async function load() {
  loading.value = true
  try {
    const data = await getAdminCategories({ page: page.value, page_size: pageSize })
    list.value = data.list
    total.value = data.total
  } finally {
    loading.value = false
  }
}

function goPage(p: number) {
  page.value = p
  load()
}

function openCreate() {
  editing.value = null
  form.value = { name: '', slug: '', description: '' }
  showModal.value = true
}
function openEdit(c: Category) {
  editing.value = c
  form.value = { name: c.name, slug: c.slug, description: c.description || '' }
  showModal.value = true
}

async function submit() {
  if (!form.value.name.trim()) return toast.warning('请输入名称')
  const slugChanged = !editing.value || form.value.slug !== editing.value.slug
  if (slugChanged && !isValidSlug(form.value.slug)) return toast.warning(`Slug ${SLUG_CHARACTERS_HINT}`)
  const payload = { ...form.value, slug: slugChanged ? form.value.slug : undefined }
  try {
    if (editing.value) {
      await updateCategory(editing.value.id, payload)
      toast.success('已更新')
    } else {
      await createCategory(payload)
      toast.success('已创建')
    }
    showModal.value = false
    load()
  } catch (e) {
    toast.error((e as Error).message)
  }
}

async function remove(c: Category) {
  const ok = await confirm({ title: '删除分类', message: `删除分类「${c.name}」？若其下仍有文章将无法删除。`, danger: true, confirmText: '删除' })
  if (!ok) return
  try {
    await deleteCategory(c.id)
    toast.success('已删除')
    load()
  } catch (e) {
    toast.error((e as Error).message)
  }
}

onMounted(() => {
  setTitle('分类管理')
  load()
})
</script>

<template>
  <div class="flex flex-col gap-5">
    <AdminToolbar label="分类操作">
      <span class="meta-mono" role="status">{{ loading ? '正在加载…' : `共 ${total} 个分类` }}</span>
      <template #actions>
        <button type="button" class="btn btn-primary" @click="openCreate">+ 新建分类</button>
      </template>
    </AdminToolbar>

    <div class="card overflow-x-auto">
      <LoadingSpinner v-if="loading" />
      <EmptyState v-else-if="!list.length" title="还没有分类" />
      <table v-else class="w-full text-sm">
        <thead>
          <tr class="meta-mono text-left" style="background: var(--bg-tertiary)">
            <th class="px-4 py-3 font-normal">名称</th>
            <th class="px-4 py-3 font-normal">Slug</th>
            <th class="px-4 py-3 font-normal hidden sm:table-cell">描述</th>
            <th class="px-4 py-3 font-normal text-right">文章数</th>
            <th class="px-4 py-3 font-normal text-right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in list" :key="c.id" class="border-t" style="border-color: var(--border)">
            <td class="px-4 py-3" style="color: var(--text-primary)">{{ c.name }}</td>
            <td class="px-4 py-3 font-mono" style="color: var(--text-secondary)">{{ c.slug }}</td>
            <td class="px-4 py-3 hidden sm:table-cell line-clamp-1 max-w-[240px]" style="color: var(--text-secondary)">{{ c.description }}</td>
            <td class="px-4 py-3 text-right font-mono" style="color: var(--text-secondary)">{{ c.article_count }}</td>
            <td class="px-4 py-3">
              <div class="flex justify-end gap-3">
                <button class="meta-mono hover:text-[var(--accent)]" @click="openEdit(c)">编辑</button>
                <button class="meta-mono" style="color: #f87171" @click="remove(c)">删除</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <Pagination :page="page" :page-count="pageCount" @update:page="goPage" />

    <!-- modal -->
    <Teleport to="body">
      <Transition name="fade">
        <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
          <div class="modal-surface w-full max-w-md p-6">
            <h3 class="font-display text-lg mb-4">{{ editing ? '编辑分类' : '新建分类' }}</h3>
            <div class="flex flex-col gap-3">
              <div>
                <div class="meta-mono mb-1">名称</div>
                <input v-model="form.name" class="input" placeholder="分类名称" />
              </div>
              <SlugInput v-model="form.slug" />
              <div>
                <div class="meta-mono mb-1">描述</div>
                <textarea v-model="form.description" rows="2" class="input resize-y" />
              </div>
            </div>
            <div class="flex justify-end gap-3 mt-6">
              <button class="btn btn-ghost" @click="showModal = false">取消</button>
              <button class="btn btn-primary" @click="submit">保存</button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>
