<script setup lang="ts">
import FieldHelp from '@/components/common/FieldHelp.vue'
import { nextTick, ref, useId, watch } from 'vue'
import { filterSlugInput, SLUG_CHARACTERS_HINT } from '@/utils/slug'

const props = withDefaults(defineProps<{ modelValue: string; readonly?: boolean; resourceLabel?: string }>(), { readonly: false, resourceLabel: '文章' })
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
const inputId = useId()
const notice = ref(false)
let composing = false
let lastValue = props.modelValue

watch(() => props.modelValue, value => { lastValue = value })

function commitInput(event: Event) {
  if (props.readonly || composing || (event as InputEvent).isComposing) return
  const input = event.target as HTMLInputElement
  const raw = input.value
  const value = filterSlugInput(raw)
  const cursor = input.selectionStart ?? raw.length
  if (raw !== value) {
    notice.value = true
    input.value = value
    const position = filterSlugInput(raw.slice(0, cursor)).length
    void nextTick(() => input.setSelectionRange(position, position))
  } else if (value !== lastValue) {
    notice.value = false
  }
  lastValue = value
  emit('update:modelValue', value)
}

function endComposition(event: CompositionEvent) {
  composing = false
  commitInput(event)
}

function startComposition() {
  composing = true
}
</script>

<template>
  <div>
    <div class="flex items-center gap-1 mb-1">
      <label :for="inputId" class="meta-mono">Slug</label>
      <FieldHelp label="Slug" :description-id="`${inputId}-help`" :text="readonly ? `Slug 创建后锁定，不可修改，以保证${resourceLabel}链接稳定。` : `留空自动生成 UUID。${SLUG_CHARACTERS_HINT}。`" />
    </div>
    <input
      :id="inputId"
      :value="modelValue"
      :readonly="readonly"
      class="input text-sm font-mono"
      :class="{ 'opacity-60 cursor-not-allowed': readonly }"
      :title="readonly ? `Slug 创建后不可修改，以保证${resourceLabel}链接稳定` : SLUG_CHARACTERS_HINT"
      :aria-describedby="[`${inputId}-help`, notice ? `${inputId}-notice` : ''].filter(Boolean).join(' ') || undefined"
      placeholder="留空自动生成 UUID"
      autocomplete="off"
      autocapitalize="off"
      :spellcheck="false"
      @input="commitInput"
      @compositionstart="startComposition"
      @compositionend="endComposition"
    />
    <p v-if="notice" :id="`${inputId}-notice`" class="mt-1 text-xs" role="status" style="color: var(--text-primary)">
      已移除不支持的字符，{{ SLUG_CHARACTERS_HINT }}。
    </p>
  </div>
</template>
