<script setup lang="ts">
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import { computed, onMounted, ref } from 'vue'
import { getLoginLogs, clearLoginLogs } from '@/api/log'
import { useTitle } from '@/composables/useTitle'
import { useConfirm } from '@/composables/useConfirm'
import { useToast } from '@/composables/useToast'
import type { LoginLog } from '@/types/log'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Pagination from '@/components/common/Pagination.vue'

const { setTitle } = useTitle()
const { confirm } = useConfirm()
const toast = useToast()

const list = ref<LoginLog[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 15
const loading = ref(true)
const clearing = ref(false)
let loadVersion = 0

const pageCount = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

async function load() {
  const version = ++loadVersion
  loading.value = true
  try {
    const data = await getLoginLogs({ page: page.value, page_size: pageSize })
    if (version !== loadVersion) return
    list.value = data.list
    total.value = data.total
  } catch (error) {
    if (version === loadVersion) toast.error(error instanceof Error ? error.message : '获取登录日志失败')
  } finally {
    if (version === loadVersion) loading.value = false
  }
}

async function clearLogs() {
  if (loading.value || clearing.value) return
  clearing.value = true
  try {
    const accepted = await confirm({
      title: '清空登录日志',
      message: '将永久删除全部登录日志，包括其他分页和筛选结果，无法恢复。确定清空吗？',
      confirmText: '清空日志',
      danger: true,
    })
    if (!accepted) return
    await clearLoginLogs()
    ++loadVersion
    list.value = []
    total.value = 0
    page.value = 1
    toast.success('登录日志已清空')
    await load()
  } catch (error) {
    toast.error(error instanceof Error ? error.message : '清空登录日志失败')
  } finally {
    clearing.value = false
  }
}

function goPage(p: number) {
  if (loading.value || clearing.value) return
  page.value = p
  load()
}

function formatTime(ts: string): string {
  if (!ts) return '-'
  const d = new Date(ts)
  const pad = (n: number) => n.toString().padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

onMounted(() => {
  setTitle('登录日志')
  load()
})
</script>

<template>
  <div class="flex flex-col gap-5">
    <AdminToolbar label="登录记录统计">
      <span class="meta-mono" role="status">{{ loading ? '正在加载…' : `共 ${total} 条登录记录` }}</span>
      <template #actions>
        <button type="button" class="btn btn-ghost" :disabled="loading || clearing" :aria-busy="clearing" @click="clearLogs">
          {{ clearing ? '清空中…' : '清空日志' }}
        </button>
      </template>
    </AdminToolbar>

    <div class="card overflow-x-auto">
      <LoadingSpinner v-if="loading" />
      <EmptyState v-else-if="!list.length" title="暂无登录记录" />
      <table v-else class="w-full text-sm">
        <thead>
          <tr class="meta-mono text-left" style="background: var(--bg-tertiary)">
            <th class="px-4 py-3 font-normal">时间</th>
            <th class="px-4 py-3 font-normal">用户名</th>
            <th class="px-4 py-3 font-normal">IP 地址</th>
            <th class="px-4 py-3 font-normal hidden sm:table-cell">归属地</th>
            <th class="px-4 py-3 font-normal hidden md:table-cell">User-Agent</th>
            <th class="px-4 py-3 font-normal text-center">状态</th>
            <th class="px-4 py-3 font-normal hidden sm:table-cell">原因</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="log in list" :key="log.id" class="border-t" style="border-color: var(--border)">
            <td class="px-4 py-3 font-mono text-xs whitespace-nowrap" style="color: var(--text-secondary)">{{ formatTime(log.created_at) }}</td>
            <td class="px-4 py-3" style="color: var(--text-primary)">{{ log.username }}</td>
            <td class="px-4 py-3 font-mono text-xs" style="color: var(--text-secondary)">{{ log.ip }}</td>
            <td class="px-4 py-3 text-xs hidden sm:table-cell" style="color: var(--text-tertiary)">{{ log.location || '-' }}</td>
            <td class="px-4 py-3 hidden md:table-cell text-xs line-clamp-1 max-w-[240px]" style="color: var(--text-tertiary)">{{ log.user_agent }}</td>
            <td class="px-4 py-3 text-center">
              <span
                class="inline-block px-2 py-0.5 rounded text-xs meta-mono"
                :style="{
                  background: log.success ? 'rgba(34,197,94,0.15)' : 'rgba(248,113,113,0.15)',
                  color: log.success ? '#22c55e' : '#f87171',
                }"
              >{{ log.success ? '成功' : '失败' }}</span>
            </td>
            <td class="px-4 py-3 hidden sm:table-cell text-xs line-clamp-1 max-w-[200px]" style="color: var(--text-tertiary)">{{ log.reason || '-' }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <Pagination :page="page" :page-count="pageCount" @update:page="goPage" />
  </div>
</template>
