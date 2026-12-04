<script setup lang="ts">
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { getAdminPipelines, deletePipeline, togglePipeline, triggerPipeline } from '@/api/pipeline'
import { useTitle } from '@/composables/useTitle'
import { useToast } from '@/composables/useToast'
import { useConfirm } from '@/composables/useConfirm'
import { pipelineTriggerLabel as triggerLabel } from '@/utils/pipeline-events'
import type { Pipeline } from '@/types/pipeline'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Pagination from '@/components/common/Pagination.vue'

const { setTitle } = useTitle()
const toast = useToast()
const { confirm } = useConfirm()
const router = useRouter()

const list = ref<Pipeline[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const loading = ref(true)

const pageCount = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

async function load() {
  loading.value = true
  try {
    const data = await getAdminPipelines({ page: page.value, page_size: pageSize })
    list.value = data.list ?? []
    total.value = data.total ?? 0
  } finally {
    loading.value = false
  }
}

function goPage(p: number) {
  page.value = p
  load()
}

function goToEditor(id?: string) {
  if (id) {
    router.push(`/admin/pipelines/${id}/edit`)
  } else {
    router.push('/admin/pipelines/new')
  }
}

function goToLogs() {
  router.push('/admin/pipeline-logs')
}

async function handleToggle(p: Pipeline) {
  try {
    await togglePipeline(p.id)
    toast.success(p.enabled ? '已禁用' : '已启用')
    load()
  } catch (e) {
    toast.error((e as Error).message)
  }
}

async function handleTrigger(p: Pipeline) {
  const ok = await confirm({ title: '手动触发', message: `手动触发流水线「${p.name}」？`, confirmText: '触发' })
  if (!ok) return
  try {
    await triggerPipeline(p.id)
    toast.success('触发成功')
  } catch (e) {
    toast.error((e as Error).message)
  }
}

async function handleDelete(p: Pipeline) {
  const ok = await confirm({ title: '删除流水线', message: `删除流水线「${p.name}」？相关执行日志也会被删除。`, danger: true, confirmText: '删除' })
  if (!ok) return
  try {
    await deletePipeline(p.id)
    toast.success('已删除')
    load()
  } catch (e) {
    toast.error((e as Error).message)
  }
}



onMounted(() => {
  setTitle('流水线')
  load()
})
</script>

<template>
  <div class="flex flex-col gap-5">
    <AdminToolbar label="流水线操作">
      <span class="meta-mono" role="status">{{ loading ? '正在加载…' : `共 ${total} 条流水线` }}</span>
      <template #actions>
        <button type="button" class="btn btn-ghost" @click="goToLogs">执行日志</button>
        <button type="button" class="btn btn-primary" @click="goToEditor()">+ 新建流水线</button>
      </template>
    </AdminToolbar>

    <div class="card overflow-x-auto">
      <LoadingSpinner v-if="loading" />
      <EmptyState v-else-if="!list.length" title="还没有流水线" />
      <table v-else class="w-full text-sm">
        <thead>
          <tr class="meta-mono text-left" style="background: var(--bg-tertiary)">
            <th class="px-4 py-3 font-normal">名称</th>
            <th class="px-4 py-3 font-normal">触发事件</th>
            <th class="px-4 py-3 font-normal">状态</th>
            <th class="px-4 py-3 font-normal text-right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="p in list" :key="p.id" class="border-t" style="border-color: var(--border)">
            <td class="px-4 py-3">
              <div style="color: var(--text-primary)">{{ p.name }}</div>
              <div v-if="p.description" class="text-xs mt-0.5" style="color: var(--text-secondary)">{{ p.description }}</div>
            </td>
            <td class="px-4 py-3">
              <span class="inline-block px-2 py-0.5 rounded text-xs font-mono" style="background: var(--bg-tertiary); color: var(--text-secondary)">
                {{ triggerLabel(p.trigger) }}
              </span>
            </td>
            <td class="px-4 py-3">
              <button
                class="relative inline-flex h-6 w-11 items-center rounded-full transition-colors cursor-pointer"
                :style="{ background: p.enabled ? 'var(--accent)' : 'var(--bg-tertiary)' }"
                @click="handleToggle(p)"
              >
                <span
                  class="inline-block h-4 w-4 rounded-full bg-white transition-transform"
                  :style="{ transform: p.enabled ? 'translateX(24px)' : 'translateX(4px)' }"
                />
              </button>
            </td>
            <td class="px-4 py-3">
              <div class="flex justify-end gap-3">
                <button class="meta-mono hover:text-[var(--accent)]" @click="goToEditor(p.id)">编辑</button>
                <button v-if="p.trigger === 'manual'" class="meta-mono hover:text-[var(--accent)]" @click="handleTrigger(p)">触发</button>
                <button class="meta-mono" style="color: #f87171" @click="handleDelete(p)">删除</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <Pagination :page="page" :page-count="pageCount" @update:page="goPage" />
  </div>
</template>
