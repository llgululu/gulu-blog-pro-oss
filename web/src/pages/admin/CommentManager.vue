<script setup lang="ts">
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import { computed, onMounted, ref } from 'vue'
import {
  deleteComment,
  getAdminComments,
  replyComment,
  reviewComment,
} from '@/api/comment'
import { useTitle } from '@/composables/useTitle'
import { useToast } from '@/composables/useToast'
import { useConfirm } from '@/composables/useConfirm'
import { timeAgo } from '@/utils/format'
import type { AdminComment, CommentStatus } from '@/types/comment'
import Pagination from '@/components/common/Pagination.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

const { setTitle } = useTitle()
const toast = useToast()
const { confirm } = useConfirm()

const list = ref<AdminComment[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 8
const status = ref<CommentStatus | 'all'>('all')
const loading = ref(true)

const replyTarget = ref<AdminComment | null>(null)
const replyText = ref('')

const pageCount = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

const tabs: { value: CommentStatus | 'all'; label: string }[] = [
  { value: 'all', label: '全部' },
  { value: 'pending', label: '待审核' },
  { value: 'approved', label: '已通过' },
  { value: 'rejected', label: '已拒绝' },
]

const statusStyle: Record<CommentStatus, string> = {
  pending: 'background:rgba(251,191,36,0.16);color:#fbbf24',
  approved: 'background:rgba(var(--accent-2-rgb),0.16);color:var(--accent-2)',
  rejected: 'background:rgba(248,113,113,0.16);color:#f87171',
}
const statusLabel: Record<CommentStatus, string> = {
  pending: '待审核',
  approved: '已通过',
  rejected: '已拒绝',
}

async function load() {
  loading.value = true
  try {
    const data = await getAdminComments({ page: page.value, page_size: pageSize, status: status.value })
    list.value = data.list ?? []
    total.value = data.total ?? 0
  } finally {
    loading.value = false
  }
}

function setStatus(s: CommentStatus | 'all') {
  status.value = s
  page.value = 1
  load()
}
function goPage(p: number) {
  page.value = p
  load()
}

async function review(c: AdminComment, s: 'approved' | 'rejected') {
  try {
    await reviewComment(c.id, s)
    c.status = s
    toast.success(s === 'approved' ? '已通过' : '已拒绝')
  } catch (e) {
    toast.error((e as Error).message)
  }
}

async function remove(c: AdminComment) {
  const ok = await confirm({ title: '删除评论', message: '确定删除这条评论？', danger: true, confirmText: '删除' })
  if (!ok) return
  try {
    await deleteComment(c.id)
    toast.success('已删除')
    load()
  } catch (e) {
    toast.error((e as Error).message)
  }
}

function openReply(c: AdminComment) {
  replyTarget.value = c
  replyText.value = ''
}
async function sendReply() {
  if (!replyTarget.value || !replyText.value.trim()) return
  try {
    await replyComment(replyTarget.value.id, replyText.value.trim())
    toast.success('回复成功')
    replyTarget.value = null
  } catch (e) {
    toast.error((e as Error).message)
  }
}

onMounted(() => {
  setTitle('评论管理')
  load()
})
</script>

<template>
  <div class="flex flex-col gap-5">
    <AdminToolbar label="评论筛选">
    <div class="flex gap-1 rounded-md p-1 w-fit" style="background: var(--bg-secondary)">
      <button
        v-for="t in tabs"
        :key="t.value"
        class="px-3 py-1.5 rounded text-sm transition"
        :style="{ background: status === t.value ? 'var(--accent)' : 'transparent', color: status === t.value ? 'var(--on-accent)' : 'var(--text-secondary)' }"
        @click="setStatus(t.value)"
      >
        {{ t.label }}
      </button>
    </div>
      <template #actions><span class="meta-mono" role="status">{{ loading ? '正在加载…' : `共 ${total} 条评论` }}</span></template>
    </AdminToolbar>

    <LoadingSpinner v-if="loading" />
    <EmptyState v-else-if="!list.length" title="没有评论" />
    <div v-else class="card overflow-x-auto">
      <table class="w-full text-sm">
        <thead>
          <tr class="meta-mono text-left" style="background: var(--bg-tertiary)">
            <th class="px-4 py-3 font-normal">评论者</th>
            <th class="px-4 py-3 font-normal">内容</th>
            <th class="px-4 py-3 font-normal hidden md:table-cell">所属文章</th>
            <th class="px-4 py-3 font-normal">状态</th>
            <th class="px-4 py-3 font-normal hidden sm:table-cell">时间</th>
            <th class="px-4 py-3 font-normal text-right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in list" :key="c.id" class="border-t" style="border-color: var(--border)">
            <td class="px-4 py-3">
              <div class="text-sm font-medium" style="color: var(--text-primary)">{{ c.nickname }}</div>
              <div class="meta-mono text-xs" style="color: var(--text-secondary)">{{ c.email }}</div>
            </td>
            <td class="px-4 py-3 max-w-[280px]">
              <p class="line-clamp-2 whitespace-pre-wrap break-words" style="color: var(--text-secondary)">{{ c.content }}</p>
            </td>
            <td class="px-4 py-3 hidden md:table-cell">
              <span v-if="c.article_title" class="line-clamp-1" style="color: var(--text-secondary)">{{ c.article_title }}</span>
              <span v-else style="color: var(--text-secondary)">-</span>
            </td>
            <td class="px-4 py-3">
              <span class="tag-chip" :style="statusStyle[c.status]">{{ statusLabel[c.status] }}</span>
            </td>
            <td class="px-4 py-3 hidden sm:table-cell meta-mono" style="color: var(--text-secondary)">{{ timeAgo(c.created_at) }}</td>
            <td class="px-4 py-3">
              <div class="flex justify-end gap-3">
                <button v-if="c.status !== 'approved'" class="meta-mono" style="color: var(--accent-2)" @click="review(c, 'approved')">通过</button>
                <button v-if="c.status !== 'rejected'" class="meta-mono" style="color: #fbbf24" @click="review(c, 'rejected')">拒绝</button>
                <button class="meta-mono hover:text-[var(--accent)]" @click="openReply(c)">回复</button>
                <button class="meta-mono" style="color: #f87171" @click="remove(c)">删除</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <Pagination :page="page" :page-count="pageCount" @update:page="goPage" />

    <!-- reply modal -->
    <Teleport to="body">
      <Transition name="fade">
        <div v-if="replyTarget" class="modal-overlay" @click.self="replyTarget = null">
          <div class="modal-surface w-full max-w-md p-6">
            <h3 class="font-display text-lg mb-1">回复评论</h3>
            <p class="meta-mono mb-3">@{{ replyTarget.nickname }}: {{ replyTarget.content.slice(0, 50) }}</p>
            <textarea v-model="replyText" rows="4" class="input resize-y" placeholder="输入回复内容…" />
            <div class="flex justify-end gap-3 mt-4">
              <button class="btn btn-ghost" @click="replyTarget = null">取消</button>
              <button class="btn btn-primary" @click="sendReply">发送回复</button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>
