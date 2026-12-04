<script setup lang="ts">
import AppIcon from '@/components/common/AppIcon.vue'
import { computed, ref, watch } from 'vue'
import { uploadMedia } from '@/api/upload'
import { MEDIA_ACCEPT, mediaValidationError, uploadLimitMB } from '@/utils/media'
import { useUploadPolicy } from '@/composables/useUploadPolicy'
import { useToast } from '@/composables/useToast'

interface QueueItem {
  id: number
  file: File
  status: 'pending' | 'uploading' | 'success' | 'error'
  error?: string
}

const props = defineProps<{ modelValue: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [value: boolean]; uploaded: [] }>()

const toast = useToast()
const { policy: uploadPolicy, error: uploadPolicyError } = useUploadPolicy(computed(() => props.modelValue))
const queue = ref<QueueItem[]>([])
let nextId = 1
let seq = 0

const uploading = computed(() => queue.value.some((item) => item.status === 'uploading'))
const pendingCount = computed(() => queue.value.filter((item) => item.status === 'pending').length)
const doneCount = computed(() => queue.value.filter((item) => item.status === 'success').length)
const errorCount = computed(() => queue.value.filter((item) => item.status === 'error').length)
const summary = computed(() => {
  if (!queue.value.length || uploading.value || pendingCount.value) return ''
  const parts = [`成功 ${doneCount.value}`]
  if (errorCount.value) parts.push(`失败 ${errorCount.value}`)
  return parts.join('，')
})

function close() {
  if (uploading.value) {
    toast.info('正在上传，请等待完成后再关闭')
    return
  }
  emit('update:modelValue', false)
}

function addFiles(files: FileList | File[]) {
  const mediaFiles = Array.from(files).filter(file => { const error = mediaValidationError(file); if (error) toast.warning(`${file.name}：${error}`); return !error })
  const skipped = Array.from(files).length - mediaFiles.length
  if (!mediaFiles.length) {
    toast.warning('请选择支持的图片或视频文件')
    return
  }
  for (const file of mediaFiles) {
    queue.value.push({ id: nextId++, file, status: 'pending' })
  }
  if (skipped > 0) toast.warning(`已跳过 ${skipped} 个不支持的文件`)
}

function removeItem(id: number) {
  if (uploading.value) return
  queue.value = queue.value.filter((item) => item.id !== id)
}

function onDrop(e: DragEvent) {
  e.preventDefault()
  dragOver.value = false
  if (e.dataTransfer?.files) addFiles(e.dataTransfer.files)
}

function onFileInput(e: Event) {
  const input = e.target as HTMLInputElement
  if (input.files) addFiles(input.files)
  input.value = ''
}

/** 并发 3 上传全部待传文件；中途出错的文件保留错误信息，不影响其余。 */
async function startUpload() {
  if (uploading.value || !pendingCount.value) return
  const version = ++seq
  const pending = queue.value.filter((item) => item.status === 'pending')
  for (const item of pending) item.status = 'uploading'

  const concurrency = 3
  let cursor = 0
  const worker = async () => {
    while (cursor < pending.length) {
      if (version !== seq) return // 队列被清空重建
      const item = pending[cursor++]
      try {
        await uploadMedia(item.file)
        item.status = 'success'
      } catch (e) {
        item.status = 'error'
        item.error = (e as Error).message || '上传失败'
      }
    }
  }
  await Promise.all(Array.from({ length: Math.min(concurrency, pending.length) }, worker))

  if (version !== seq) return
  if (doneCount.value) emit('uploaded') // 有成功项时刷新父页面列表
  if (errorCount.value) toast.error(`上传完成：成功 ${doneCount.value}，失败 ${errorCount.value}`)
  else toast.success(`成功上传 ${doneCount.value} 个文件`)
}

function clearFinished() {
  queue.value = queue.value.filter((item) => item.status === 'pending' || item.status === 'uploading')
}

const dragOver = ref(false)

// 关闭时清理已完成/失败的记录，下次打开是干净队列
watch(() => props.modelValue, (open) => {
  if (open) clearFinished()
})

function formatSize(bytes: number): string {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}

defineExpose({ addFiles })
</script>

<template>
  <Teleport to="body">
    <div v-if="modelValue" class="modal-overlay" @click.self="close">
      <div class="modal-surface upload-dialog flex flex-col" role="dialog" aria-modal="true" aria-label="上传媒体">
        <div class="flex items-center justify-between px-5 py-4" style="border-bottom: 1px solid var(--border)">
          <h3 class="font-display text-lg">上传媒体</h3>
          <button type="button" class="upload-close" aria-label="关闭上传对话框" :disabled="uploading" @click="close"><AppIcon name="close" /></button>
        </div>

        <!-- 拖拽/选择区 -->
        <div
          class="upload-drop"
          :class="{ 'upload-drop-active': dragOver }"
          @dragover.prevent="dragOver = true"
          @dragleave="dragOver = false"
          @drop="onDrop"
          @click="($refs.fileInput as HTMLInputElement)?.click()"
        >
          <input ref="fileInput" type="file" multiple :accept="MEDIA_ACCEPT" class="hidden" @change="onFileInput" />
          <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" style="color: var(--text-secondary)">
            <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4M17 8l-5-5-5 5M12 3v12" stroke-linecap="round" stroke-linejoin="round" />
          </svg>
          <div class="text-sm font-medium mt-2">拖拽图片或视频到此处，或点击选择（可多选）</div>
          <div class="text-xs mt-1" style="color: var(--text-secondary)">
            <template v-if="uploadPolicy">图片支持 {{ uploadPolicy.image_formats.join('、').toUpperCase() }}（最大 {{ uploadLimitMB(uploadPolicy.image_max_size) }}MB）；视频支持 MP4、WebM（最大 {{ uploadLimitMB(uploadPolicy.video_max_size) }}MB）</template>
            <template v-else>支持图片和 MP4、WebM 视频，文件大小按上传设置校验</template>
          </div>
          <p v-if="uploadPolicyError" role="alert" class="text-xs mt-1" style="color: var(--error, #ef4444)">{{ uploadPolicyError }}</p>
        </div>

        <!-- 队列 -->
        <div v-if="queue.length" class="upload-queue">
          <div v-for="item in queue" :key="item.id" class="upload-row">
            <span class="upload-dot" :class="`upload-dot-${item.status}`" />
            <span class="flex-1 min-w-0 truncate text-sm" :title="item.file.name">{{ item.file.name }}</span>
            <span class="meta-mono text-xs shrink-0" style="color: var(--text-secondary)">{{ formatSize(item.file.size) }}</span>
            <span class="upload-status" :class="`upload-status-${item.status}`">
              {{ item.status === 'uploading' ? '上传中' : item.status === 'success' ? '成功' : item.status === 'error' ? '失败' : '等待' }}
            </span>
            <span
              v-if="item.status === 'error'"
              class="upload-status upload-status-error"
              :title="item.error"
              role="img"
              :aria-label="item.error || '上传失败'"
              tabindex="0"
            ><AppIcon name="info" :size="14" /></span>
            <button
              v-else-if="item.status === 'pending' && !uploading"
              type="button"
              class="upload-remove"
              @click="removeItem(item.id)"
            >移除</button>
          </div>
        </div>

        <!-- 底部操作 -->
        <div class="flex items-center justify-between gap-3 px-5 py-4" style="border-top: 1px solid var(--border)">
          <span class="text-sm" style="color: var(--text-secondary)">
            {{ summary || (queue.length ? `共 ${queue.length} 个，待传 ${pendingCount}` : '') }}
          </span>
          <div class="flex gap-2">
            <button v-if="doneCount && !uploading && !pendingCount" type="button" class="btn btn-ghost text-sm" @click="clearFinished">清空已完成</button>
            <button
              type="button"
              class="btn btn-primary text-sm"
              :disabled="uploading || !pendingCount"
              @click="startUpload"
            >{{ uploading ? '上传中…' : `开始上传${pendingCount ? `（${pendingCount}）` : ''}` }}</button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.upload-dialog { width: min(560px, 100%); display: flex; flex-direction: column; }
.upload-close {
  width: 30px; height: 30px; border-radius: var(--radius-sm); color: var(--text-secondary);
  cursor: pointer; transition: all var(--transition-fast);
}
.upload-close:hover:not(:disabled) { background: var(--bg-tertiary); color: var(--text-primary); }
.upload-close:disabled { opacity: 0.4; cursor: not-allowed; }

.upload-drop {
  margin: 16px 20px 0; padding: 26px 16px; border: 2px dashed var(--border); border-radius: var(--radius-md);
  display: flex; flex-direction: column; align-items: center; cursor: pointer;
  transition: border-color var(--transition-fast), background var(--transition-fast);
}
.upload-drop:hover, .upload-drop-active { border-color: var(--accent); background: rgba(var(--accent-rgb), 0.05); }

.upload-queue { flex: 1; min-height: 0; overflow-y: auto; padding: 12px 20px; display: flex; flex-direction: column; gap: 2px; }
.upload-row {
  display: flex; align-items: center; gap: 10px; padding: 8px 10px; border-radius: var(--radius-sm);
}
.upload-row:hover { background: var(--bg-tertiary); }
.upload-dot { width: 8px; height: 8px; border-radius: 50%; flex-shrink: 0; background: var(--text-secondary); opacity: 0.5; }
.upload-dot-uploading { background: var(--accent); opacity: 1; animation: upload-pulse 1s ease-in-out infinite; }
.upload-dot-success { background: #22c55e; opacity: 1; }
.upload-dot-error { background: #ef4444; opacity: 1; }
@keyframes upload-pulse { 50% { opacity: 0.35; } }

.upload-status { font-size: 12px; width: 40px; text-align: center; flex-shrink: 0; color: var(--text-secondary); }
.upload-status-success { color: #22c55e; }
.upload-status-error { color: #ef4444; cursor: help; }
.upload-remove {
  font-size: 12px; width: 40px; text-align: center; flex-shrink: 0; color: var(--text-secondary);
  cursor: pointer;
}
.upload-remove:hover { color: var(--text-primary); }
</style>
