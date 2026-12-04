<script setup lang="ts">
import { useId } from 'vue'
import type { RefItem } from '@/types/article'
import ArticleMetadataSelect from './ArticleMetadataSelect.vue'

defineProps<{
  modelValue: string[]
  options: RefItem[]
  loading?: boolean
  error?: string
  disabled?: boolean
}>()
const emit = defineEmits<{ 'update:modelValue': [value: string[]]; retry: [] }>()
const inputId = useId()
</script>

<template>
  <div class="article-tag-select">
    <div class="flex items-center justify-between mb-2">
      <label :for="inputId" class="meta-mono">标签</label>
      <span class="meta-mono" aria-live="polite">已选 {{ modelValue.length }} 个</span>
    </div>
    <ArticleMetadataSelect
      :input-id="inputId"
      :model-value="modelValue"
      :options="options"
      :loading="loading"
      :error="error"
      :disabled="disabled"
      label="搜索并选择文章标签"
      placeholder="搜索或选择标签…"
      loading-text="正在加载标签…"
      no-match-text="没有匹配的标签"
      empty-text="暂无标签，请先在标签管理中创建"
      retry-text="重新加载标签"
      @update:model-value="emit('update:modelValue', $event)"
      @retry="emit('retry')"
    />
  </div>
</template>
