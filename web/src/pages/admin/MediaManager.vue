<script setup lang="ts">
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import VideoPreview from '@/components/common/VideoPreview.vue'
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { getMediaList, deleteMedia } from '@/api/media'
import { useTitle } from '@/composables/useTitle'
import { useToast } from '@/composables/useToast'
import { useConfirm } from '@/composables/useConfirm'
import type { Media } from '@/types/media'
import { absoluteMediaURL, isVideoFormat, videoMarkdown, mediaValidationError } from '@/utils/media'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Pagination from '@/components/common/Pagination.vue'
import MediaUploadDialog from '@/components/admin/MediaUploadDialog.vue'
import { useImagePreview } from '@/composables/useImagePreview'

const { setTitle } = useTitle()
const toast = useToast()
const { confirm } = useConfirm()
const { open: openPreview } = useImagePreview()

const list = ref<Media[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const loading = ref(true)
const keyword = ref('')
const showUpload = ref(false)
const previewVideo = ref<Media | null>(null)
const uploadDialog = ref<InstanceType<typeof MediaUploadDialog> | null>(null)

const activeDropdown = ref<string | null>(null)

const pageCount = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

function formatSize(bytes: number): string {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}

function mediaMarkdown(media: Media): string {
  const url = absoluteMediaURL(media.url)
  return isVideoFormat(media.format) ? videoMarkdown(url).trim() : `![${media.original_name.replace(/[\[\]\\]/g, '\\$&')}](${url})`
}
function mediaHTML(media: Media): string {
  const escape = (value: string) => value.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
  const url = escape(absoluteMediaURL(media.url))
  return isVideoFormat(media.format) ? `<video src="${url}" controls playsinline preload="metadata"></video>` : `<img src="${url}" alt="${escape(media.original_name)}" />`
}

async function load() {
  loading.value = true
  try {
    const data = await getMediaList({ page: page.value, page_size: pageSize, keyword: keyword.value || undefined })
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

function search() {
  page.value = 1
  load()
}

function onPaste(e: ClipboardEvent) {
  const items = e.clipboardData?.items
  if (!items) return
  const files: File[] = []
  for (const item of items) {
    if (item.kind === 'file') {
      const file = item.getAsFile()
      if (file && !mediaValidationError(file)) files.push(file)
    }
  }
  if (files.length) {
    showUpload.value = true
    // 等待对话框挂载后把粘贴的文件加入队列
    requestAnimationFrame(() => uploadDialog.value?.addFiles(files))
  }
}

async function remove(m: Media) {
  const ok = await confirm({
    title: '删除媒体',
    message: `确定删除「${m.original_name}」？此操作不可恢复。`,
    danger: true,
    confirmText: '删除',
  })
  if (!ok) return
  try {
    await deleteMedia(m.id)
    toast.success('已删除')
    load()
  } catch (e) {
    toast.error((e as Error).message)
  }
}

function toggleDropdown(id: string) {
  activeDropdown.value = activeDropdown.value === id ? null : id
}

function closeDropdown() {
  activeDropdown.value = null
}

async function copyText(text: string, label: string) {
  try {
    await navigator.clipboard.writeText(text)
    toast.success(`${label}已复制`)
  } catch {
    toast.error('复制失败')
  }
  closeDropdown()
}

function previewImage(m: Media) {
  const images = list.value.filter(item => !isVideoFormat(item.format)).map(item => item.url)
  const index = images.indexOf(m.url)
  openPreview(images, index)
}

function onClickOutside() {
  closeDropdown()
}

onMounted(() => {
  setTitle('媒体库')
  load()
  document.addEventListener('click', onClickOutside)
  document.addEventListener('paste', onPaste)
})

onUnmounted(() => {
  document.removeEventListener('paste', onPaste)
  document.removeEventListener('click', onClickOutside)
})
</script>

<template>
  <div class="flex flex-col gap-5" @click="onClickOutside">
    <!-- Header -->
    <AdminToolbar label="媒体筛选与操作">
      <form class="flex gap-2 w-full sm:max-w-sm" novalidate @submit.prevent="search">
        <label for="media-search" class="sr-only">搜索文件名</label>
        <input id="media-search" v-model="keyword" class="input text-sm min-w-0 flex-1" placeholder="搜索文件名…" />
        <button type="submit" class="btn btn-ghost shrink-0">搜索</button>
      </form>
      <template #actions><button type="button" class="btn btn-primary" @click="showUpload = true">上传媒体</button></template>
    </AdminToolbar>

    <MediaUploadDialog ref="uploadDialog" v-model="showUpload" @uploaded="load" />

    <VideoPreview :src="previewVideo?.url ?? null" :title="previewVideo?.original_name || '视频预览'" @close="previewVideo = null" />

    <!-- Grid -->
    <div class="card p-4">
      <LoadingSpinner v-if="loading" />
      <EmptyState v-else-if="!list.length" title="还没有媒体文件" description="上传图片或视频后将显示在这里" />
      <div v-else class="grid gap-4" style="grid-template-columns: repeat(auto-fill, minmax(180px, 1fr))">
        <div
          v-for="m in list"
          :key="m.id"
          class="group relative rounded-lg overflow-hidden border transition-shadow hover:shadow-md"
          style="border-color: var(--border); background: var(--bg-secondary)"
        >
          <!-- Thumbnail -->
          <button
            v-if="isVideoFormat(m.format)"
            type="button"
            class="relative block aspect-square w-full overflow-hidden cursor-pointer focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-[var(--accent)]"
            :aria-label="`预览视频：${m.original_name}`"
            title="点击预览视频"
            @click.stop="previewVideo = m"
          >
            <video :src="m.url" muted playsinline preload="metadata" tabindex="-1" aria-hidden="true" disablepictureinpicture class="pointer-events-none h-full w-full object-cover" @play="($event.target as HTMLVideoElement).pause()" />
            <span class="pointer-events-none absolute inset-0 flex items-center justify-center" style="background: rgba(0, 0, 0, 0.15)">
              <span class="flex h-12 w-12 items-center justify-center rounded-full transition-transform group-hover:scale-110" style="background: rgba(0, 0, 0, 0.65); color: #fff"><AppIcon name="play" :size="22" /></span>
            </span>
            <span class="absolute bottom-2 left-2 rounded px-1.5 py-0.5 text-xs" style="background: rgba(0, 0, 0, 0.65); color: #fff">视频</span>
          </button>
          <div v-else
            class="aspect-square bg-center bg-cover cursor-pointer"
            :style="{ backgroundImage: `url(${m.url})` }"
            title="点击预览"
            @click.stop="previewImage(m)"
          />

          <!-- Info -->
          <div class="p-2.5">
            <div class="text-xs truncate" style="color: var(--text-primary)" :title="m.original_name">{{ m.original_name }}</div>
            <div class="text-xs mt-0.5" style="color: var(--text-secondary)">
              {{ formatSize(m.size) }}
              <template v-if="m.width && m.height"> · {{ m.width }}×{{ m.height }}</template>
            </div>
          </div>

          <!-- Hover actions -->
          <div
            class="absolute top-2 right-2 flex gap-1.5 opacity-100 sm:opacity-0 sm:group-hover:opacity-100 focus-within:opacity-100 transition-opacity"
          >
            <div class="relative">
              <button
                class="w-8 h-8 rounded-md flex items-center justify-center text-xs"
                style="background: rgba(0,0,0,0.65); color: #fff"
                title="复制链接"
                @click.stop="toggleDropdown(m.id)"
              >
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <rect x="9" y="9" width="13" height="13" rx="2" ry="2" />
                  <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" />
                </svg>
              </button>
              <div
                v-if="activeDropdown === m.id"
                class="absolute right-0 top-full mt-1 rounded-md shadow-lg py-1 z-20 min-w-[140px]"
                style="background: var(--bg-primary); border: 1px solid var(--border)"
                @click.stop
              >
                <button
                  class="w-full text-left px-3 py-1.5 text-xs hover:opacity-80 transition"
                  @click="copyText(absoluteMediaURL(m.url), 'URL')"
                >
                  复制 URL
                </button>
                <button
                  class="w-full text-left px-3 py-1.5 text-xs hover:opacity-80 transition"
                  @click="copyText(mediaMarkdown(m), 'Markdown')"
                >
                  复制 Markdown
                </button>
                <button
                  class="w-full text-left px-3 py-1.5 text-xs hover:opacity-80 transition"
                  @click="copyText(mediaHTML(m), 'HTML')"
                >
                  复制 HTML
                </button>
              </div>
            </div>
            <button
              class="w-8 h-8 rounded-md flex items-center justify-center text-xs"
              style="background: rgba(0,0,0,0.65); color: #f87171"
              title="删除"
              @click.stop="remove(m)"
            >
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <polyline points="3 6 5 6 21 6" />
                <path d="M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6M10 11v6M14 11v6" />
              </svg>
            </button>
          </div>
        </div>
      </div>
    </div>

    <Pagination :page="page" :page-count="pageCount" @update:page="goPage" />
  </div>
</template>
