<script setup lang="ts">
import MarkdownEditor from '@/components/common/MarkdownEditor.vue'

defineProps<{ modelValue: string; disabled?: boolean; format?: 'text' | 'markdown' }>()
const emit = defineEmits<{ 'update:modelValue': [value: string]; 'update:format': [value: 'markdown']; 'uploading-change': [value: boolean] }>()
</script>

<template>
  <MarkdownEditor
    fill
    :model-value="modelValue"
    :disabled="disabled"
    :format="format"
    :maxlength="4000"
    label="专栏介绍"
    placeholder="用 Markdown 介绍专栏的主题、内容与阅读路线…"
    class="column-description-editor"
    aria-label="专栏介绍编辑器"
    @update:model-value="emit('update:modelValue', $event)"
    @uploading-change="emit('uploading-change', $event)"
  >
    <template #header="{ inputId }">
      <div class="flex flex-wrap items-center justify-between gap-3 px-4 py-3 border-b" style="border-color:var(--border)">
        <label :for="inputId" class="meta-mono">专栏介绍</label>
        <button v-if="format === 'text'" type="button" class="btn btn-ghost px-3 py-1 text-xs" :disabled="disabled" title="将介绍切换为 Markdown，可在预览中检查效果后保存" @click="emit('update:format', 'markdown')">使用 Markdown</button>
      </div>
    </template>
  </MarkdownEditor>
</template>
