<script setup lang="ts" generic="T extends number | string">
import { computed, ref, useAttrs, type StyleValue } from 'vue'
import AppIcon from './AppIcon.vue'
import BaseInput from './BaseInput.vue'

defineOptions({ inheritAttrs: false })
const props = defineProps<{
  modelValue: T
  modelModifiers?: { number?: boolean }
  label: string
  min?: number | string
  max?: number | string
  step?: number | string
  density?: 'default' | 'compact'
  disabled?: boolean
  readonly?: boolean
}>()
const emit = defineEmits<{ 'update:modelValue': [value: T] }>()
const input = ref<{ element: HTMLInputElement | null; syncValue: () => void } | null>(null)
const attrs = useAttrs()
const wrapperStyle = computed(() => attrs.style as StyleValue)
const current = computed(() => String(props.modelValue).trim() === '' ? null : Number(props.modelValue))
const atMin = computed(() => props.min !== undefined && current.value !== null && current.value <= Number(props.min))
const atMax = computed(() => props.max !== undefined && current.value !== null && current.value >= Number(props.max))

function change(direction: 1 | -1) {
  const element = input.value?.element
  if (!element || element.matches(':disabled') || props.readonly) return
  if ((direction === 1 && atMax.value) || (direction === -1 && atMin.value)) return
  // Native stepping owns decimal precision, step alignment and min/max bounds.
  if (direction === 1) element.stepUp()
  else element.stepDown()
  input.value?.syncValue()
  element.focus({ preventScroll: true })
}
</script>

<template>
  <span class="number-input" :class="$attrs.class" :style="wrapperStyle">
    <BaseInput
      v-bind="{ ...$attrs, class: undefined, style: undefined }"
      ref="input"
      type="number"
      class="number-input-field"
      :density="density"
      :model-value="modelValue"
      :model-modifiers="modelModifiers"
      :min="min"
      :max="max"
      :step="step ?? 1"
      :disabled="disabled"
      :readonly="readonly"
      :aria-label="label"
      @update:model-value="emit('update:modelValue', $event as T)"
    />
    <span class="number-input-controls">
      <button type="button" :aria-label="`增加${label}`" :disabled="disabled || readonly || atMax" @mousedown.prevent @click="change(1)"><AppIcon name="arrow-up" :size="12" /></button>
      <button type="button" :aria-label="`减少${label}`" :disabled="disabled || readonly || atMin" @mousedown.prevent @click="change(-1)"><AppIcon name="arrow-down" :size="12" /></button>
    </span>
  </span>
</template>

<style scoped>
.number-input {
  position: relative;
  display: inline-flex;
  align-items: center;
  max-width: 100%;
  min-width: 0;
  vertical-align: middle;
}
.number-input-field {
  min-width: 0;
  padding-right: 42px;
  appearance: textfield;
  -moz-appearance: textfield;
}
.number-input-field::-webkit-inner-spin-button,
.number-input-field::-webkit-outer-spin-button {
  -webkit-appearance: none;
  margin: 0;
}
.number-input-controls {
  position: absolute;
  inset: 1px 1px 1px auto;
  display: grid;
  grid-template-rows: repeat(2, minmax(0, 1fr));
  width: 30px;
  overflow: hidden;
  border-left: 1px solid var(--border);
  border-radius: 0 var(--radius-md) var(--radius-md) 0;
}
.number-input-controls button {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 0;
  padding: 0;
  line-height: 1;
  background: var(--bg-secondary);
  color: var(--text-secondary);
  cursor: pointer;
}
.number-input-controls button + button { border-top: 1px solid var(--border); }
.number-input-controls button:hover:not(:disabled) {
  background: var(--bg-tertiary);
  color: var(--accent);
}
.number-input-controls button:active:not(:disabled) {
  background: rgba(var(--accent-rgb), 0.15);
}
.number-input-controls button:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: -2px;
}
.number-input-controls button:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}
.number-input-field:disabled { opacity: 0.6; cursor: not-allowed; }
</style>
