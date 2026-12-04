<script setup lang="ts" generic="T extends string | number">
import { ref } from 'vue'

const props = withDefaults(defineProps<{
  modelValue: T
  modelModifiers?: { number?: boolean; trim?: boolean }
  type?: 'text' | 'search' | 'url' | 'email' | 'password' | 'tel' | 'number'
  density?: 'default' | 'compact'
}>(), { type: 'text', density: 'default' })
const emit = defineEmits<{ 'update:modelValue': [value: T] }>()
const element = ref<HTMLInputElement | null>(null)
let composing = false

function syncValue() {
  const input = element.value
  if (!input || composing) return
  const raw = props.modelModifiers?.trim ? input.value.trim() : input.value
  const numeric = props.modelModifiers?.number || typeof props.modelValue === 'number'
  let value: string | number = raw
  if (numeric && raw !== '') {
    const parsed = input.type === 'number' ? input.valueAsNumber : Number.parseFloat(raw)
    value = Number.isNaN(parsed) ? raw : parsed
  }
  emit('update:modelValue', value as T)
}
function endComposition() { composing = false; syncValue() }
function focus(options?: FocusOptions) { element.value?.focus(options) }
defineExpose({ element, syncValue, focus })
</script>

<template>
  <input ref="element" :type="type" :value="modelValue" class="input" :class="{ 'input--compact': density === 'compact' }" @input="syncValue" @compositionstart="composing = true" @compositionend="endComposition" />
</template>
