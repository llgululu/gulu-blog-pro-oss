<script setup lang="ts">
import FieldHelp from '@/components/common/FieldHelp.vue'
import { onMounted, ref } from 'vue'
import { createBackup, restoreBackup, getBackupStatus, type BackupStatus, type RestoreResult } from '@/api/backup'
import { useTitle } from '@/composables/useTitle'
import { useToast } from '@/composables/useToast'
import { useConfirm } from '@/composables/useConfirm'

const { setTitle } = useTitle()
const toast = useToast()
const { confirm } = useConfirm()

const status = ref<BackupStatus | null>(null)

// Backup options
const includeUploads = ref(true)
const includeAnalytics = ref(true)
const backingUp = ref(false)

// Restore options
const restoreFile = ref<File | null>(null)
const restoreMode = ref<'merge' | 'replace'>('merge')
const restoring = ref(false)
const restoreResult = ref<RestoreResult | null>(null)

const fileInput = ref<HTMLInputElement | null>(null)

function onFileChange(e: Event) {
  const input = e.target as HTMLInputElement
  restoreFile.value = input.files?.[0] ?? null
  restoreResult.value = null
}

async function handleCreateBackup() {
  backingUp.value = true
  try {
    const blob = await createBackup({
      include_uploads: includeUploads.value,
      include_analytics: includeAnalytics.value,
    })
    // Trigger browser download
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `gulu-blog-backup-${new Date().toISOString().replace(/[:.]/g, '-').slice(0, 19)}.tar.gz`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
    toast.success('备份创建成功，已开始下载')
  } catch (e) {
    toast.error((e as Error).message || '备份创建失败')
  } finally {
    backingUp.value = false
  }
}

async function handleRestore() {
  if (!restoreFile.value) {
    toast.warning('请选择备份文件')
    return
  }

  const isReplace = restoreMode.value === 'replace'
  const ok = await confirm({
    title: isReplace ? '替换模式恢复' : '合并模式恢复',
    message: isReplace
      ? '替换模式将导入备份快照。若旧备份不含专栏，文章恢复成功后会清空当前专栏。此操作不可撤销，确定继续吗？'
      : '合并模式将备份数据与现有数据合并，保留同 ID 的现有专栏及目录；旧备份不含专栏时保留当前专栏。确定继续吗？',
    confirmText: '确定恢复',
    danger: isReplace,
  })
  if (!ok) return

  restoring.value = true
  restoreResult.value = null
  try {
    restoreResult.value = await restoreBackup(restoreFile.value, restoreMode.value)
    if ((restoreResult.value.errors?.length ?? 0) > 0) {
      toast.warning('恢复完成，但部分数据存在问题')
    } else {
      toast.success('恢复完成')
    }
  } catch (e) {
    toast.error((e as Error).message || '恢复失败')
  } finally {
    restoring.value = false
  }
}

onMounted(() => {
  setTitle('备份与迁移')
  getBackupStatus().then(s => { status.value = s }).catch(() => {})
})
</script>

<template>
  <div class="flex flex-col gap-5">
    <p class="card p-4 text-sm">AI 模型配置与密钥不包含在备份中；恢复备份会保留当前站点的 AI 配置。</p>
    <!-- Create Backup -->
    <section class="card p-5 flex flex-col gap-4">
      <div class="flex items-center gap-1"><h2 class="font-display text-base">创建备份</h2><FieldHelp label="创建备份" text="将所有数据导出为 .tar.gz 归档文件，可用于迁移到新服务器或灾难恢复。" /></div>

      <div class="flex flex-col gap-2">
        <div class="flex items-center gap-1">
          <label class="flex items-center gap-2 text-sm"><input v-model="includeUploads" type="checkbox" class="accent-[var(--accent)]" /><span>包含上传文件</span></label>
          <FieldHelp v-if="status?.storage_type === 's3'" label="上传文件" text="当前使用 S3 存储，上传文件存放在对象存储中。" />
        </div>
        <div class="flex items-center gap-1">
          <label class="flex items-center gap-2 text-sm"><input v-model="includeAnalytics" type="checkbox" class="accent-[var(--accent)]" aria-describedby="backup-analytics-help" /><span>包含分析数据</span></label>
          <FieldHelp label="分析数据" description-id="backup-analytics-help" text="包含访客统计、访问日志、登录日志。" />
        </div>
      </div>

      <button class="btn btn-primary self-start" :disabled="backingUp" @click="handleCreateBackup">
        {{ backingUp ? '正在创建备份…' : '创建备份' }}
      </button>
    </section>

    <!-- Restore -->
    <section class="card p-5 flex flex-col gap-4">
      <div class="flex items-center gap-1"><h2 class="font-display text-base">恢复备份</h2><FieldHelp label="恢复备份" text="从 .tar.gz 备份文件恢复数据。支持合并模式（保留现有数据）或替换模式（清空后导入）。" /></div>

      <div class="flex flex-col gap-3">
        <label class="block">
          <span class="text-sm">选择备份文件</span>
          <input
            ref="fileInput"
            type="file"
            accept=".tar.gz,.tgz"
            class="block w-full min-w-0 max-w-full mt-1 text-sm file:mr-3 file:py-1.5 file:px-3 file:rounded-md file:border-0 file:text-sm file:cursor-pointer"
            style="color: var(--text-secondary)"
            :style="{ '--tw-file-bg': 'var(--bg-tertiary)' }"
            @change="onFileChange"
          />
        </label>

        <div class="flex flex-col gap-2">
          <span class="text-sm">恢复模式</span>
          <div class="flex items-center gap-4">
            <label class="flex items-center gap-2 text-sm">
              <input v-model="restoreMode" type="radio" value="merge" class="accent-[var(--accent)]" />
              <span>合并模式</span>
              <span class="text-xs" style="color: var(--text-secondary)">— 保留现有数据，跳过重复</span>
            </label>
            <label class="flex items-center gap-2 text-sm">
              <input v-model="restoreMode" type="radio" value="replace" class="accent-[var(--accent)]" />
              <span>替换模式</span>
              <span class="text-xs" style="color: var(--text-secondary)">— 清空后导入</span>
            </label>
          </div>
        </div>

        <div
          v-if="restoreMode === 'replace'"
          class="p-3 rounded-md text-sm"
          style="background: rgba(239, 68, 68, 0.1); color: var(--error, #ef4444)"
        >
          替换模式将恢复备份快照。旧备份若不含专栏，文章恢复成功后会清空当前专栏；此操作不可撤销。
        </div>

        <button
          class="btn self-start"
          :class="restoreMode === 'replace' ? 'bg-red-500 text-white hover:bg-red-600' : 'btn-primary'"
          :disabled="restoring || !restoreFile"
          @click="handleRestore"
        >
          {{ restoring ? '正在恢复…' : '开始恢复' }}
        </button>
      </div>

      <!-- Restore result -->
      <div v-if="restoreResult" class="mt-2 p-4 rounded-md text-sm" style="background: var(--bg-tertiary)">
        <h3 class="font-semibold mb-2">恢复结果</h3>
        <div class="grid grid-cols-3 gap-3">
          <div>
            <span style="color: var(--text-secondary)">集合数</span>
            <p class="font-mono text-lg">{{ restoreResult.collections_restored }}</p>
          </div>
          <div>
            <span style="color: var(--text-secondary)">文档数</span>
            <p class="font-mono text-lg">{{ restoreResult.documents_restored }}</p>
          </div>
          <div>
            <span style="color: var(--text-secondary)">文件数</span>
            <p class="font-mono text-lg">{{ restoreResult.files_restored }}</p>
          </div>
        </div>
        <div v-if="(restoreResult.errors?.length ?? 0) > 0" class="mt-3">
          <p class="font-semibold" style="color: var(--error, #ef4444)">部分错误：</p>
          <ul class="mt-1 space-y-0.5 text-xs font-mono" style="color: var(--text-secondary)">
            <li v-for="(err, i) in restoreResult.errors" :key="i">{{ err }}</li>
          </ul>
        </div>
      </div>
    </section>

    <!-- Info -->
    <section class="card p-5 flex flex-col gap-3">
      <h2 class="font-display text-base">备份说明</h2>
      <ul class="text-sm space-y-1.5" style="color: var(--text-secondary)">
        <li>备份包含所有数据库集合：文章、分类、标签、评论、用户、站点配置、导航菜单、媒体记录等。</li>
        <li>选择"包含上传文件"时，本地存储的上传文件也会被打包进备份文件。</li>
        <li>使用 S3 存储时，文件不受影响（已安全存储在对象存储中），备份仅包含数据库数据。</li>
        <li>大型备份可能需要较长时间，请耐心等待下载完成。</li>
      </ul>
    </section>
  </div>
</template>
