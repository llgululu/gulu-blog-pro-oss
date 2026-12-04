<script setup lang="ts">
import BaseInput from '@/components/common/BaseInput.vue'
import SelectInput from '@/components/common/SelectInput.vue'
import NumberInput from '@/components/common/NumberInput.vue'
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import AdminTabs from '@/components/admin/AdminTabs.vue'
import { onMounted, ref, computed, watch, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getImageConfig, updateImageConfig, testS3Connection } from '@/api/image-config'
import { getAdminSiteConfig, updateSiteConfig } from '@/api/site-config'
import { useTitle } from '@/composables/useTitle'
import { useToast } from '@/composables/useToast'
import { useUnsavedChanges } from '@/composables/useUnsavedChanges'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import type { ImageConfig } from '@/types/image-config'
import { IMAGE_MAX_SIZE_MB, VIDEO_MAX_SIZE_MB, IMAGE_FORMATS, VIDEO_FORMATS, validUploadSizeMB } from '@/utils/media'

const { setTitle } = useTitle()
const toast = useToast()
const route = useRoute()
const router = useRouter()

const loading = ref(true)
const saving = ref(false)
const testing = ref(false)
const limitError = ref('')

const uploadForm = ref({
  upload_max_size_mb: IMAGE_MAX_SIZE_MB,
  upload_video_max_size_mb: VIDEO_MAX_SIZE_MB,
  upload_allowed_types: IMAGE_FORMATS.join(','),
})

const form = ref<ImageConfig>({
  image_storage_type: 'local',
  s3_endpoint: '',
  s3_region: '',
  s3_bucket: '',
  s3_access_key: '',
  s3_secret_key: '',
  s3_use_path_style: 'false',
  image_compress_enabled: 'false',
  image_compress_quality: '80',
  image_compress_max_width: '1920',
  image_compress_max_height: '1080',
  image_compress_format: 'original',
  image_watermark_enabled: 'false',
  image_watermark_text: '',
  image_watermark_position: 'bottom-right',
  image_watermark_opacity: '0.3',
  image_watermark_font_size: '24',
})

const isS3 = computed(() => form.value.image_storage_type === 's3')

// Tab keys double as the `?tab=` deep-link value; dirty compares against the post-load snapshots.
const TABS = [
  {
    key: 'limits', label: '上传限制',
    isDirty: () => uploadForm.value.upload_max_size_mb !== savedUpload.value.upload_max_size_mb
      || uploadForm.value.upload_video_max_size_mb !== savedUpload.value.upload_video_max_size_mb
      || uploadForm.value.upload_allowed_types !== savedUpload.value.upload_allowed_types,
  },
  {
    key: 'storage', label: '存储方式',
    isDirty: () => form.value.image_storage_type !== savedImage.value.image_storage_type
      || form.value.s3_endpoint !== savedImage.value.s3_endpoint
      || form.value.s3_region !== savedImage.value.s3_region
      || form.value.s3_bucket !== savedImage.value.s3_bucket
      || form.value.s3_access_key !== savedImage.value.s3_access_key
      || form.value.s3_secret_key !== savedImage.value.s3_secret_key
      || form.value.s3_use_path_style !== savedImage.value.s3_use_path_style,
  },
  {
    key: 'compression', label: '图片压缩',
    isDirty: () => form.value.image_compress_enabled !== savedImage.value.image_compress_enabled
      || form.value.image_compress_quality !== savedImage.value.image_compress_quality
      || form.value.image_compress_max_width !== savedImage.value.image_compress_max_width
      || form.value.image_compress_max_height !== savedImage.value.image_compress_max_height
      || form.value.image_compress_format !== savedImage.value.image_compress_format,
  },
  {
    key: 'watermark', label: '图片水印',
    isDirty: () => form.value.image_watermark_enabled !== savedImage.value.image_watermark_enabled
      || form.value.image_watermark_text !== savedImage.value.image_watermark_text
      || form.value.image_watermark_position !== savedImage.value.image_watermark_position
      || form.value.image_watermark_opacity !== savedImage.value.image_watermark_opacity
      || form.value.image_watermark_font_size !== savedImage.value.image_watermark_font_size,
  },
] as const

const savedUpload = ref({ ...uploadForm.value })
const savedImage = ref({ ...form.value })

const initialTab = typeof route.query.tab === 'string' && TABS.some((t) => t.key === route.query.tab) ? route.query.tab : TABS[0].key
const activeTab = ref(initialTab)
watch(activeTab, (key) => {
  if (route.query.tab !== key) void router.replace({ query: { ...route.query, tab: key } })
})

const dirty = computed(() => !loading.value && TABS.some(({ isDirty }) => isDirty()))
useUnsavedChanges(dirty)
const tabItems = computed(() => TABS.map(({ key, label, isDirty }) => ({ key, label, dirty: !loading.value && isDirty() })))
const dirtyTabCount = computed(() => tabItems.value.filter((tab) => tab.dirty).length)
const saveStatus = computed(() => {
  if (loading.value) return '正在加载配置…'
  return dirtyTabCount.value > 0 ? `${dirtyTabCount.value} 个分区有未保存修改` : '所有修改已保存'
})

async function load() {
  loading.value = true
  try {
    const [c, siteC] = await Promise.all([getImageConfig(), getAdminSiteConfig()])
    form.value = { ...form.value, ...c }
    uploadForm.value = {
      upload_max_size_mb: Math.round((Number(siteC.upload_max_size) || IMAGE_MAX_SIZE_MB * 1048576) / 1048576),
      upload_video_max_size_mb: Math.round((Number(siteC.upload_video_max_size) || VIDEO_MAX_SIZE_MB * 1048576) / 1048576),
      upload_allowed_types: (() => {
        const v = siteC.upload_allowed_types
        if (Array.isArray(v)) return (v as string[]).join(',')
        if (typeof v === 'string') { if (!v.trim()) return IMAGE_FORMATS.join(','); try { return JSON.parse(v).join(',') } catch { return v } }
        return IMAGE_FORMATS.join(',')
      })(),
    }
    savedImage.value = { ...form.value }
    savedUpload.value = { ...uploadForm.value }
  } catch (e) {
    toast.error((e as Error).message)
  } finally {
    loading.value = false
  }
}

async function save() {
  limitError.value = ''
  for (const [value, label, id] of [
    [uploadForm.value.upload_max_size_mb, '图片大小上限', 'upload-max-size'],
    [uploadForm.value.upload_video_max_size_mb, '视频大小上限', 'video-upload-max-size'],
  ] as const) {
    if (!validUploadSizeMB(value)) {
      limitError.value = `${label}必须是有效的正整数 MB`
      activeTab.value = 'limits'
      await nextTick()
      document.getElementById(id)?.focus()
      return
    }
  }
  const uploadSnapshot = { ...uploadForm.value }
  const imageFormats = [...new Set(uploadSnapshot.upload_allowed_types.split(',').map(value => value.trim().toLowerCase().replace(/^\./, '')).filter(Boolean))]
  if (!imageFormats.length || imageFormats.some(format => !IMAGE_FORMATS.includes(format))) {
    limitError.value = '图片格式仅支持 JPG、JPEG、PNG、GIF、WebP，至少选择一种'
    activeTab.value = 'limits'
    await nextTick()
    document.getElementById('upload-allowed-types')?.focus()
    return
  }
  saving.value = true
  try {
    await Promise.all([
      updateImageConfig(form.value),
      updateSiteConfig({
        upload_max_size: String(uploadSnapshot.upload_max_size_mb * 1_048_576),
        upload_video_max_size: String(uploadSnapshot.upload_video_max_size_mb * 1_048_576),
        upload_allowed_types: JSON.stringify(imageFormats),
      }),
    ])
    savedImage.value = { ...form.value }
    savedUpload.value = uploadSnapshot
    toast.success('配置已保存')
  } catch (e) {
    toast.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

async function testConnection() {
  testing.value = true
  try {
    await testS3Connection({
      s3_endpoint: form.value.s3_endpoint,
      s3_region: form.value.s3_region,
      s3_bucket: form.value.s3_bucket,
      s3_access_key: form.value.s3_access_key,
      s3_secret_key: form.value.s3_secret_key,
      s3_use_path_style: form.value.s3_use_path_style === 'true',
    })
    toast.success('S3 连接成功')
  } catch (e) {
    toast.error((e as Error).message)
  } finally {
    testing.value = false
  }
}

onMounted(() => {
  setTitle('存储与上传')
  load()
})
</script>

<template>
  <div class="flex flex-col gap-5">
    <AdminToolbar label="配置操作">
      <p class="text-sm flex items-center gap-2" style="color: var(--text-secondary)" aria-live="polite">
        <span v-if="dirtyTabCount > 0" class="status-dot" aria-hidden="true"></span>{{ saveStatus }}
      </p>
      <template #actions><button class="btn btn-primary" :disabled="saving || loading" @click="save">
        {{ saving ? '保存中...' : '保存配置' }}
      </button></template>
    </AdminToolbar>

    <LoadingSpinner v-if="loading" />
    <AdminTabs v-else v-model="activeTab" label="存储与上传设置分区" id-prefix="image" :tabs="tabItems">
      <template #limits>
        <p v-if="limitError" role="alert" class="text-sm" style="color: var(--error, #ef4444)">{{ limitError }}</p>
        <h3 class="text-sm font-medium">图片上传</h3>
        <div class="grid sm:grid-cols-2 gap-4">
          <div class="block">
            <label for="upload-max-size" class="meta-mono">图片大小上限 (MB)</label>
            <NumberInput id="upload-max-size" v-model.number="uploadForm.upload_max_size_mb" label="图片大小上限 (MB)" min="1" class="mt-1 w-full" />
          </div>
          <label class="block">
            <span class="meta-mono">允许的图片格式</span>
            <BaseInput id="upload-allowed-types" v-model="uploadForm.upload_allowed_types" class="mt-1 font-mono text-xs" />
          </label>
        </div>
        <h3 class="text-sm font-medium">视频上传</h3>
        <div class="grid sm:grid-cols-2 gap-4">
          <div class="block">
            <label for="video-upload-max-size" class="meta-mono">视频大小上限 (MB)</label>
            <NumberInput id="video-upload-max-size" v-model.number="uploadForm.upload_video_max_size_mb" label="视频大小上限 (MB)" min="1" class="mt-1 w-full" />
          </div>
          <label class="block">
            <span class="meta-mono">支持的视频格式</span>
            <BaseInput :model-value="VIDEO_FORMATS.join(',')" readonly class="mt-1 font-mono text-xs" />
          </label>
        </div>
      </template>

      <template #storage>
        <p class="text-sm" style="color: var(--text-secondary)">图片与视频共用以下存储位置；压缩和水印仅作用于图片。</p>
        <div class="flex flex-wrap gap-4">
          <label class="flex items-center gap-2 cursor-pointer">
            <input v-model="form.image_storage_type" type="radio" value="local" class="accent-[var(--accent)]" />
            <span class="text-sm">本地存储</span>
          </label>
          <label class="flex items-center gap-2 cursor-pointer">
            <input v-model="form.image_storage_type" type="radio" value="s3" class="accent-[var(--accent)]" />
            <span class="text-sm">S3 兼容对象存储</span>
          </label>
        </div>

        <template v-if="isS3">
          <div class="grid sm:grid-cols-2 gap-4">
            <label class="block">
              <span class="meta-mono">Endpoint</span>
              <BaseInput v-model="form.s3_endpoint" class="mt-1" placeholder="https://oss-cn-hangzhou.aliyuncs.com" />
            </label>
            <label class="block">
              <span class="meta-mono">Region</span>
              <BaseInput v-model="form.s3_region" class="mt-1" placeholder="oss-cn-hangzhou" />
            </label>
            <label class="block">
              <span class="meta-mono">Bucket</span>
              <BaseInput v-model="form.s3_bucket" class="mt-1" placeholder="my-bucket" />
            </label>
            <label class="block">
              <span class="meta-mono">Access Key</span>
              <BaseInput v-model="form.s3_access_key" class="mt-1" />
            </label>
            <label class="block">
              <span class="meta-mono">Secret Key</span>
              <BaseInput v-model="form.s3_secret_key" type="password" class="mt-1" />
            </label>
            <label class="flex items-center gap-2 mt-6">
              <input
                :checked="form.s3_use_path_style === 'true'"
                type="checkbox"
                class="accent-[var(--accent)]"
                @change="form.s3_use_path_style = ($event.target as HTMLInputElement).checked ? 'true' : 'false'"
              />
              <span class="text-sm">Path Style（MinIO / 自建 S3 需开启）</span>
            </label>
          </div>
          <button class="btn btn-ghost text-sm" :disabled="testing" @click="testConnection">
            {{ testing ? '测试中...' : '测试 S3 连接' }}
          </button>
        </template>
      </template>

      <template #compression>
        <label class="flex items-center gap-2 cursor-pointer">
          <input
            :checked="form.image_compress_enabled === 'true'"
            type="checkbox"
            class="accent-[var(--accent)]"
            @change="form.image_compress_enabled = ($event.target as HTMLInputElement).checked ? 'true' : 'false'"
          />
          <span class="text-sm">启用图片压缩</span>
        </label>
        <template v-if="form.image_compress_enabled === 'true'">
          <div class="grid sm:grid-cols-2 gap-4">
            <div class="block">
              <label for="image-quality" class="meta-mono">压缩质量 (1-100)</label>
              <NumberInput id="image-quality" v-model="form.image_compress_quality" label="压缩质量 (1-100)" min="1" max="100" class="mt-1 w-full" />
            </div>
            <label class="block">
              <span class="meta-mono">输出格式</span>
              <SelectInput v-model="form.image_compress_format" class="mt-1">
                <option value="original">保持原格式</option>
                <option value="jpeg">JPEG</option>
                <option value="png">PNG</option>
                <option value="webp">WebP</option>
              </SelectInput>
            </label>
            <div class="block">
              <label for="image-max-width" class="meta-mono">最大宽度 (px)</label>
              <NumberInput id="image-max-width" v-model="form.image_compress_max_width" label="最大宽度 (px)" min="100" class="mt-1 w-full" />
            </div>
            <div class="block">
              <label for="image-max-height" class="meta-mono">最大高度 (px)</label>
              <NumberInput id="image-max-height" v-model="form.image_compress_max_height" label="最大高度 (px)" min="100" class="mt-1 w-full" />
            </div>
          </div>
        </template>
      </template>

      <template #watermark>
        <label class="flex items-center gap-2 cursor-pointer">
          <input
            :checked="form.image_watermark_enabled === 'true'"
            type="checkbox"
            class="accent-[var(--accent)]"
            @change="form.image_watermark_enabled = ($event.target as HTMLInputElement).checked ? 'true' : 'false'"
          />
          <span class="text-sm">启用图片水印</span>
        </label>
        <template v-if="form.image_watermark_enabled === 'true'">
          <div class="grid sm:grid-cols-2 gap-4">
            <label class="block sm:col-span-2">
              <span class="meta-mono">水印文字</span>
              <BaseInput v-model="form.image_watermark_text" class="mt-1" placeholder="Gulu Blog" />
            </label>
            <label class="block">
              <span class="meta-mono">位置</span>
              <SelectInput v-model="form.image_watermark_position" class="mt-1">
                <option value="bottom-right">右下角</option>
                <option value="bottom-left">左下角</option>
                <option value="top-right">右上角</option>
                <option value="top-left">左上角</option>
                <option value="center">居中</option>
              </SelectInput>
            </label>
            <div class="block">
              <label for="watermark-opacity" class="meta-mono">透明度 (0-1)</label>
              <NumberInput id="watermark-opacity" v-model="form.image_watermark_opacity" label="透明度 (0-1)" min="0" max="1" step="0.1" class="mt-1 w-full" />
            </div>
            <div class="block">
              <label for="watermark-font-size" class="meta-mono">字体大小 (px)</label>
              <NumberInput id="watermark-font-size" v-model="form.image_watermark_font_size" label="字体大小 (px)" min="8" max="72" class="mt-1 w-full" />
            </div>
          </div>
        </template>
      </template>
    </AdminTabs>
  </div>
</template>

<style scoped>
.status-dot { width: 8px; height: 8px; border-radius: 9999px; background: var(--accent); }
</style>
