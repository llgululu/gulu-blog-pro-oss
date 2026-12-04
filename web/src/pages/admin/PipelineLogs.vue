<script setup lang="ts">
import { pipelineTriggerLabel, pipelineStatusLabel as statusLabel } from '@/utils/pipeline-events'
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import { computed, onMounted, ref } from 'vue'
import { getAllPipelineLogs, clearAllPipelineLogs } from '@/api/pipeline'
import { useTitle } from '@/composables/useTitle'
import { useConfirm } from '@/composables/useConfirm'
import { useToast } from '@/composables/useToast'
import type { PipelineLog } from '@/types/pipeline'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Pagination from '@/components/common/Pagination.vue'

const { setTitle } = useTitle()
const { confirm } = useConfirm()
const toast = useToast()

const list = ref<PipelineLog[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const loading = ref(true)
const clearing = ref(false)
let loadVersion = 0
const statusFilter = ref('')
const detailLog = ref<PipelineLog | null>(null)

const pageCount = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

async function load() {
  const version = ++loadVersion
  loading.value = true
  try {
    const params: Record<string, string | number> = { page: page.value, page_size: pageSize }
    if (statusFilter.value) params.status = statusFilter.value
    const data = await getAllPipelineLogs(params)
    if (version !== loadVersion) return
    list.value = data.list ?? []
    total.value = data.total ?? 0
  } catch (error) {
    if (version === loadVersion) toast.error(error instanceof Error ? error.message : '获取执行日志失败')
  } finally {
    if (version === loadVersion) loading.value = false
  }
}

async function clearLogs() {
  if (loading.value || clearing.value) return
  clearing.value = true
  try {
    const accepted = await confirm({
      title: '清空执行日志',
      message: '将永久删除全部执行日志，包括其他分页和筛选结果，无法恢复。确定清空吗？',
      confirmText: '清空日志',
      danger: true,
    })
    if (!accepted) return
    await clearAllPipelineLogs()
    ++loadVersion
    list.value = []
    total.value = 0
    page.value = 1
    statusFilter.value = ''
    detailLog.value = null
    toast.success('执行日志已清空')
    await load()
  } catch (error) {
    toast.error(error instanceof Error ? error.message : '清空执行日志失败')
  } finally {
    clearing.value = false
  }
}

function goPage(p: number) {
  if (loading.value || clearing.value) return
  page.value = p
  load()
}

function showDetail(log: PipelineLog) {
  detailLog.value = log
}

function formatJSON(str: string): string {
  if (!str) return ''
  try {
    return JSON.stringify(JSON.parse(str), null, 2)
  } catch {
    return str
  }
}

function statusColor(status: string) {
  switch (status) {
    case 'success': return '#22c55e'
    case 'error': return '#f87171'
    case 'timeout': return '#f59e0b'
    case 'aborted': return '#8b5cf6'
    default: return 'var(--text-secondary)'
  }
}



onMounted(() => {
  setTitle('执行日志')
  load()
})
</script>

<template>
  <div class="flex flex-col gap-5">
    <AdminToolbar label="执行日志筛选">
      <label for="pipeline-log-status" class="text-sm">执行状态</label>
      <select id="pipeline-log-status" v-model="statusFilter" class="input w-36 text-sm" :disabled="loading || clearing" @change="page = 1; load()">
        <option value="">全部状态</option><option value="success">成功</option><option value="error">错误</option><option value="timeout">超时</option><option value="aborted">中止</option>
      </select>
      <span class="meta-mono" role="status">{{ loading ? '正在加载…' : `共 ${total} 条记录` }}</span>
      <template #actions>
        <button type="button" class="btn btn-ghost" :disabled="loading || clearing" :aria-busy="clearing" @click="clearLogs">
          {{ clearing ? '清空中…' : '清空日志' }}
        </button>
      </template>
    </AdminToolbar>

    <div class="card overflow-x-auto">
      <LoadingSpinner v-if="loading" />
      <EmptyState v-else-if="!list.length" title="还没有执行日志" />
      <table v-else class="w-full text-sm">
        <thead>
          <tr class="meta-mono text-left" style="background: var(--bg-tertiary)">
            <th class="px-4 py-3 font-normal">流水线</th>
            <th class="px-4 py-3 font-normal">事件</th>
            <th class="px-4 py-3 font-normal">状态</th>
            <th class="px-4 py-3 font-normal">耗时</th>
            <th class="px-4 py-3 font-normal">时间</th>
            <th class="px-4 py-3 font-normal text-right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="log in list" :key="log.id" class="border-t" style="border-color: var(--border)">
            <td class="px-4 py-3" style="color: var(--text-primary)">{{ log.pipeline_name }}</td>
            <td class="px-4 py-3 font-mono text-xs" style="color: var(--text-secondary)">{{ pipelineTriggerLabel(log.event) }}</td>
            <td class="px-4 py-3">
              <span
                class="inline-block px-2 py-0.5 rounded text-xs font-mono"
                :style="{ color: statusColor(log.status), background: statusColor(log.status) + '22' }"
              >
                {{ statusLabel(log.status) }}
              </span>
            </td>
            <td class="px-4 py-3 font-mono" style="color: var(--text-secondary)">{{ log.duration }}ms</td>
            <td class="px-4 py-3 text-xs" style="color: var(--text-secondary)">{{ new Date(log.created_at).toLocaleString() }}</td>
            <td class="px-4 py-3 text-right">
              <button class="meta-mono hover:text-[var(--accent)]" @click="showDetail(log)">查看</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <Pagination :page="page" :page-count="pageCount" @update:page="goPage" />

    <!-- Detail modal -->
    <Teleport to="body">
      <Transition name="fade">
        <div v-if="detailLog" class="modal-overlay" @click.self="detailLog = null">
          <div class="modal-surface w-full max-w-3xl p-6 max-h-[80vh] overflow-y-auto">
            <div class="flex items-center justify-between mb-4">
              <h3 class="font-display text-lg">{{ detailLog.pipeline_name }}</h3>
              <span
                class="inline-block px-2 py-0.5 rounded text-xs font-mono"
                :style="{ color: statusColor(detailLog.status), background: statusColor(detailLog.status) + '22' }"
              >
                {{ statusLabel(detailLog.status) }} &middot; {{ detailLog.duration }}ms
              </span>
            </div>

            <div class="flex flex-col gap-3">
              <div>
                <div class="meta-mono mb-1 text-sm">事件</div>
                <code class="text-sm" style="color: var(--text-secondary)">{{ detailLog.event }}</code>
              </div>

              <div v-if="detailLog.input_data">
                <div class="meta-mono mb-1 text-sm">输入数据</div>
                <pre class="p-3 rounded text-sm overflow-auto" style="background: var(--bg-tertiary); max-height: 200px">{{ formatJSON(detailLog.input_data) }}</pre>
              </div>

              <div v-if="detailLog.output_data && detailLog.output_data !== '{}'">
                <div class="meta-mono mb-1 text-sm">输出数据</div>
                <pre class="p-3 rounded text-sm overflow-auto" style="background: var(--bg-tertiary); max-height: 200px">{{ formatJSON(detailLog.output_data) }}</pre>
              </div>

              <div v-if="detailLog.console_log">
                <div class="meta-mono mb-1 text-sm">Console 输出</div>
                <pre class="p-3 rounded text-sm overflow-auto" style="background: var(--bg-tertiary); max-height: 200px">{{ detailLog.console_log }}</pre>
              </div>

              <div v-if="detailLog.error">
                <div class="meta-mono mb-1 text-sm" style="color: #f87171">错误信息</div>
                <pre class="p-3 rounded text-sm overflow-auto" style="background: var(--bg-tertiary); color: #f87171; max-height: 200px">{{ detailLog.error }}</pre>
              </div>
            </div>

            <div class="flex justify-end mt-4">
              <button class="btn btn-ghost" @click="detailLog = null">关闭</button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>
