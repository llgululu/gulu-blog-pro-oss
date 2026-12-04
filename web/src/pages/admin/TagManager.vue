<script setup lang="ts">
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import { computed, onMounted, ref } from 'vue'
import { createTag, deleteTag, getAdminTags, updateTag } from '@/api/tag'
import { useTitle } from '@/composables/useTitle'
import { useToast } from '@/composables/useToast'
import { useConfirm } from '@/composables/useConfirm'
import { isValidSlug, SLUG_CHARACTERS_HINT } from '@/utils/slug'
import SlugInput from '@/components/common/SlugInput.vue'
import type { Tag } from '@/types/tag'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Pagination from '@/components/common/Pagination.vue'

const { setTitle } = useTitle()
const toast = useToast()
const { confirm } = useConfirm()

const list = ref<Tag[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const loading = ref(true)
const showModal = ref(false)
const editing = ref<Tag | null>(null)
const form = ref({ name: '', slug: '' })

const pageCount = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

async function load() {
  loading.value = true
  try {
    const data = await getAdminTags({ page: page.value, page_size: pageSize })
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
  form.value = { name: '', slug: '' }
  showModal.value = true
}
function openEdit(t: Tag) {
  editing.value = t
  form.value = { name: t.name, slug: t.slug }
  showModal.value = true
}

async function submit() {
  if (!form.value.name.trim()) return toast.warning('请输入名称')
  const slugChanged = !editing.value || form.value.slug !== editing.value.slug
  if (slugChanged && !isValidSlug(form.value.slug)) return toast.warning(`Slug ${SLUG_CHARACTERS_HINT}`)
  const payload = { ...form.value, slug: slugChanged ? form.value.slug : undefined }
  try {
    if (editing.value) {
      await updateTag(editing.value.id, payload)
      toast.success('已更新')
    } else {
      await createTag(payload)
      toast.success('已创建')
    }
    showModal.value = false
    load()
  } catch (e) {
    toast.error((e as Error).message)
  }
}

async function remove(t: Tag) {
  const ok = await confirm({ title: '删除标签', message: `删除标签「${t.name}」？将自动从关联文章中移除。`, danger: true, confirmText: '删除' })
  if (!ok) return
  try {
    await deleteTag(t.id)
    toast.success('已删除')
    load()
  } catch (e) {
    toast.error((e as Error).message)
  }
}

onMounted(() => {
  setTitle('标签管理')
  load()
})
</script>

<template>
  <div class="flex flex-col gap-5">
    <AdminToolbar label="标签操作">
      <span class="meta-mono" role="status">{{ loading ? '正在加载…' : `共 ${total} 个标签` }}</span>
      <template #actions>
        <button type="button" class="btn btn-primary" @click="openCreate">+ 新建标签</button>
      </template>
    </AdminToolbar>

    <div class="card overflow-x-auto">
      <LoadingSpinner v-if="loading" />
      <EmptyState v-else-if="!list.length" title="还没有标签" />
      <table v-else class="w-full text-sm">
        <thead>
          <tr class="meta-mono text-left" style="background: var(--bg-tertiary)">
            <th class="px-4 py-3 font-normal">名称</th>
            <th class="px-4 py-3 font-normal">Slug</th>
            <th class="px-4 py-3 font-normal text-right">文章数</th>
            <th class="px-4 py-3 font-normal text-right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="t in list" :key="t.id" class="border-t" style="border-color: var(--border)">
            <td class="px-4 py-3" style="color: var(--text-primary)">#{{ t.name }}</td>
            <td class="px-4 py-3 font-mono" style="color: var(--text-secondary)">{{ t.slug }}</td>
            <td class="px-4 py-3 text-right font-mono" style="color: var(--text-secondary)">{{ t.article_count }}</td>
            <td class="px-4 py-3">
              <div class="flex justify-end gap-3">
                <button class="meta-mono hover:text-[var(--accent)]" @click="openEdit(t)">编辑</button>
                <button class="meta-mono" style="color: #f87171" @click="remove(t)">删除</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <Pagination :page="page" :page-count="pageCount" @update:page="goPage" />

    <Teleport to="body">
      <Transition name="fade">
        <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
          <div class="modal-surface w-full max-w-sm p-6">
            <h3 class="font-display text-lg mb-4">{{ editing ? '编辑标签' : '新建标签' }}</h3>
            <div class="flex flex-col gap-3">
              <div>
                <div class="meta-mono mb-1">名称</div>
                <input v-model="form.name" class="input" placeholder="标签名称" />
              </div>
              <SlugInput v-model="form.slug" />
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
