<script setup lang="ts">
import AppIcon from '@/components/common/AppIcon.vue'
import { computed, onUnmounted, ref } from 'vue'
import { uploadImage } from '@/api/upload'
import { useToast } from '@/composables/useToast'
import { NAV_ICON_PRESETS, BRAND_ICON_PRESETS } from '@/utils/nav-icons'
import NavIcon from '@/components/common/NavIcon.vue'

withDefaults(defineProps<{ modelValue?: string; disabled?: boolean }>(), { modelValue: '', disabled: false })
const emit = defineEmits<{ 'update:modelValue': [value: string]; busy: [value: boolean] }>()
const toast = useToast()
const fileInput = ref<HTMLInputElement | null>(null)
const uploading = ref(false)
const keyword = ref('')
let mounted = true
onUnmounted(() => { mounted = false })

function match(preset: { key: string; label: string }) {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw) return true
  return preset.label.toLowerCase().includes(kw) || preset.key.toLowerCase().includes(kw)
}

const filteredPresets = computed(() => NAV_ICON_PRESETS.filter(match))
const filteredBrands = computed(() => BRAND_ICON_PRESETS.filter(match))

async function upload(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  uploading.value = true
  emit('busy', true)
  try {
    const result = await uploadImage(file)
    if (mounted) { emit('update:modelValue', result.url); toast.success('图标已上传') }
  } catch (error) {
    if (mounted) toast.error((error as Error).message)
  } finally {
    uploading.value = false
    if (mounted) emit('busy', false)
  }
}
</script>

<template>
  <div>
    <input v-model="keyword" class="input text-xs mb-2" :disabled="disabled || uploading" aria-label="搜索图标" placeholder="搜索图标，如：github、微博" />
    <div class="icon-grid" role="group" aria-label="选择图标">
      <template v-if="filteredPresets.length">
        <div v-if="keyword" class="icon-group-label">常用</div>
        <button type="button" class="icon-cell" :class="{ 'icon-cell-active': !modelValue }" :disabled="disabled || uploading" :aria-pressed="!modelValue" aria-label="无图标" title="无图标" @click="emit('update:modelValue', '')"><AppIcon name="close" /></button>
        <button v-for="preset in filteredPresets" :key="preset.key" type="button" class="icon-cell" :class="{ 'icon-cell-active': modelValue === preset.key }" :disabled="disabled || uploading" :aria-pressed="modelValue === preset.key" :aria-label="preset.label" :title="preset.label" @click="emit('update:modelValue', preset.key)">
          <NavIcon :icon="preset.key" :size="17" />
        </button>
      </template>
      <template v-if="filteredBrands.length">
        <div class="icon-group-label">社交品牌</div>
        <button v-for="preset in filteredBrands" :key="preset.key" type="button" class="icon-cell" :class="{ 'icon-cell-active': modelValue === preset.key }" :disabled="disabled || uploading" :aria-pressed="modelValue === preset.key" :aria-label="preset.label" :title="preset.label" @click="emit('update:modelValue', preset.key)">
          <NavIcon :icon="preset.key" :size="16" />
        </button>
      </template>
      <div v-if="!filteredPresets.length && !filteredBrands.length" class="icon-empty">没有匹配的图标</div>
    </div>
    <div class="flex flex-wrap items-center gap-2 mt-2">
      <input :value="modelValue" class="input text-xs font-mono flex-1 min-w-0" :disabled="disabled || uploading" aria-label="图标地址或内置图标名称" placeholder="内置图标名称（如 si:github）或图片 URL" @input="emit('update:modelValue', ($event.target as HTMLInputElement).value)" />
      <button type="button" class="btn btn-ghost text-xs shrink-0" :disabled="disabled || uploading" :aria-busy="uploading" @click="fileInput?.click()">{{ uploading ? '上传中…' : '上传图标' }}</button>
      <input ref="fileInput" type="file" accept="image/*" class="hidden" @change="upload" />
    </div>
  </div>
</template>

<style scoped>
.icon-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(38px, 1fr)); gap: 6px; max-height: 190px; overflow-y: auto; padding: 2px; }
.icon-group-label { grid-column: 1 / -1; font-size: 11px; line-height: 1; padding: 4px 2px 0; color: var(--text-tertiary); }
.icon-empty { grid-column: 1 / -1; text-align: center; font-size: 12px; padding: 12px 0; color: var(--text-tertiary); }
.icon-cell { aspect-ratio: 1; display: flex; align-items: center; justify-content: center; border-radius: var(--radius-sm); border: 1px solid var(--border); color: var(--text-secondary); cursor: pointer; transition: all var(--transition-fast); }
.icon-cell:hover { color: var(--text-primary); border-color: var(--accent); }
.icon-cell-active { background: var(--accent); border-color: var(--accent); color: var(--on-accent); }
.icon-cell:disabled { cursor: default; opacity: .5; }
</style>
