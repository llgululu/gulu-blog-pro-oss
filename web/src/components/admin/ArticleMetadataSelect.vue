<script setup lang="ts">
import { computed, useId } from 'vue'
import { ElConfigProvider, ElOption, ElSelect } from 'element-plus'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import 'element-plus/es/components/select/style/css'

interface MetadataOption { id: string; name: string; note?: string }
const props = defineProps<{
  modelValue: string[]
  options: MetadataOption[]
  inputId?: string
  label: string
  placeholder: string
  loadingText: string
  emptyText: string
  noMatchText: string
  retryText: string
  loading?: boolean
  error?: string
  disabled?: boolean
  remote?: boolean
  selectedOptions?: MetadataOption[]
  fallbackLabel?: string
}>()
const emit = defineEmits<{
  'update:modelValue': [ids: string[]]
  search: [query: string]
  retry: []
  clear: []
}>()
const generatedId = useId()
const popperOptions = { strategy: 'fixed' as const }
const options = computed(() => {
  const items = new Map(props.options.map(option => [option.id, option]))
  const selected = new Map(props.selectedOptions?.map(option => [option.id, option]))
  for (const id of props.modelValue) {
    if (!items.has(id)) {
      const option: MetadataOption = selected.get(id) ?? { id, name: props.fallbackLabel || id }
      items.set(id, props.remote ? { ...option, note: option.note ? `已选 · ${option.note}` : '已选' } : option)
    }
  }
  return [...items.values()]
})
function updateSelection(value: unknown) {
  if (props.disabled) return
  if (Array.isArray(value) && value.every((id): id is string => typeof id === 'string')) {
    emit('update:modelValue', value)
  }
}
function search(query: string) { emit('search', query) }
</script>

<template>
  <div class="article-metadata-select">
    <ElConfigProvider :locale="zhCn" :z-index="80">
      <ElSelect
        :id="inputId || generatedId"
        :model-value="modelValue"
        multiple
        filterable
        clearable
        default-first-option
        :disabled="disabled"
        :remote="remote"
        :remote-method="remote ? search : undefined"
        :debounce="0"
        :reserve-keyword="false"
        :loading="loading"
        :teleported="true"
        append-to="body"
        placement="bottom-start"
        :popper-options="popperOptions"
        :popper-style="{ zIndex: 80 }"
        popper-class="article-metadata-select-dropdown"
        fit-input-width
        :show-arrow="false"
        :offset="6"
        tag-type="primary"
        :aria-label="label"
        :placeholder="placeholder"
        :loading-text="loadingText"
        :no-match-text="noMatchText"
        :no-data-text="emptyText"
        class="w-full"
        @update:model-value="updateSelection"
        @clear="emit('clear')"
      >
        <template v-if="error" #header>
          <div class="article-metadata-select-status">
            <p role="alert">{{ error }}</p>
            <button type="button" class="btn btn-ghost text-xs mt-2" :disabled="loading || disabled" @mousedown.prevent @click.stop="emit('retry')">{{ retryText }}</button>
          </div>
        </template>
        <ElOption v-for="option in options" :key="option.id" :label="option.name" :value="option.id">
          <span class="metadata-option-name" :title="option.name">{{ option.name }}</span>
          <span v-if="option.note" class="metadata-option-note">{{ option.note }}</span>
        </ElOption>
        <template v-if="$slots.footer" #footer>
          <div class="article-metadata-select-footer" @mousedown.prevent @click.stop><slot name="footer" /></div>
        </template>
      </ElSelect>
    </ElConfigProvider>
  </div>
</template>

<style>
/* Scope Element Plus tokens to this control and its teleported dropdown. */
.article-metadata-select,
.article-metadata-select-dropdown {
  --el-color-primary: var(--accent);
  --el-color-primary-light-3: var(--accent-hover);
  --el-color-primary-light-5: rgba(var(--accent-rgb), 0.35);
  --el-color-primary-light-8: rgba(var(--accent-rgb), 0.18);
  --el-color-primary-light-9: rgba(var(--accent-rgb), 0.12);
  --el-bg-color: var(--bg-primary);
  --el-bg-color-overlay: var(--bg-primary);
  --el-fill-color-blank: var(--bg-primary);
  --el-fill-color: var(--bg-tertiary);
  --el-fill-color-light: var(--bg-tertiary);
  --el-fill-color-lighter: var(--bg-secondary);
  --el-border-color: var(--border);
  --el-border-color-light: var(--border);
  --el-border-color-lighter: var(--border);
  --el-border-color-hover: var(--accent);
  --el-text-color-primary: var(--text-primary);
  --el-text-color-regular: var(--text-primary);
  --el-text-color-secondary: var(--text-secondary);
  --el-text-color-placeholder: var(--text-secondary);
  --el-border-radius-base: var(--radius-md);
  --el-border-radius-small: var(--radius-sm);
  --el-box-shadow-light: var(--glass-shadow);
  --el-font-family: var(--font-sans);
  font-family: var(--font-sans);
  color: var(--text-primary);
}
.article-metadata-select .el-select__wrapper { min-height: 40px; padding: 7px 12px; }
/* Element Plus moves selected chips left with is-near; keep the input's inset. */
.article-metadata-select .el-select__selection.is-near { margin-left: 0; }
.article-metadata-select .el-select__selection { gap: 6px; }
.article-metadata-select .el-select__selected-item { min-width: 0; max-width: 100%; }
.article-metadata-select .el-tag__content { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.article-metadata-select-dropdown .el-select-dropdown__item { display: flex; align-items: center; gap: 8px; }
.article-metadata-select-dropdown .metadata-option-name { min-width: 0; flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.article-metadata-select-dropdown .metadata-option-note { flex-shrink: 0; color: var(--text-secondary); font-size: 12px; }
.article-metadata-select-footer { padding: 4px; font-size: 12px; color: var(--text-secondary); }
.article-metadata-select-footer .pagination { margin-top: 8px; padding-top: 8px; }
@media (any-pointer: coarse) {
  .article-metadata-select .el-select__wrapper { min-height: 44px; }
}
.article-metadata-select .el-tag { --el-tag-border-radius: var(--radius-sm); }
.article-metadata-select .el-tag .el-tag__close:hover { background: var(--accent); color: var(--on-accent); }
.article-metadata-select-dropdown .el-select-dropdown__wrap { max-height: min(240px, calc(100dvh - 32px)); }
.article-metadata-select-status { padding: 4px; font-size: 12px; line-height: 1.6; color: var(--text-primary); }
.article-metadata-select-status button:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
</style>
