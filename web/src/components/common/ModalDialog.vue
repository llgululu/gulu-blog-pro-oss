<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, useId, watch } from 'vue'
import AppIcon from './AppIcon.vue'

const props = withDefaults(defineProps<{ modelValue: boolean; title: string; description?: string; size?: 'sm' | 'lg' | 'fullscreen'; dismissible?: boolean }>(), {
  dismissible: true,
})
const emit = defineEmits<{ 'update:modelValue': [value: boolean] }>()
const dialog = ref<HTMLDialogElement | null>(null)
const titleID = useId(), descriptionID = useId()
let previousOverflow = '', locked = false, disposed = false
function unlock() { if (locked) { document.body.style.overflow = previousOverflow; locked = false } }
function close() { if (props.dismissible !== false) emit('update:modelValue', false) }
function onNativeClose() {
  // A queued close event may arrive after the dialog has already reopened.
  if (disposed || dialog.value?.open) return
  unlock()
  // Native closure must clear the owner's state as well as hide the element.
  if (props.modelValue) emit('update:modelValue', false)
}
function backdrop(event: MouseEvent) {
  const element = dialog.value
  if (!element || event.target !== element) return
  const rect = element.getBoundingClientRect()
  if (event.clientX < rect.left || event.clientX > rect.right || event.clientY < rect.top || event.clientY > rect.bottom) close()
}
watch(() => props.modelValue, async () => {
  await nextTick()
  const element = dialog.value
  if (disposed || !element) return
  // Read the latest requested state after yielding, rather than a stale value.
  if (props.modelValue) {
    if (!element.open) {
      if (!locked) { previousOverflow = document.body.style.overflow; locked = true }
      document.body.style.overflow = 'hidden'
      element.showModal()
    }
  } else {
    if (element.open) element.close()
    unlock()
  }
}, { immediate: true })
onBeforeUnmount(() => { disposed = true; dialog.value?.close(); unlock() })
</script>

<template>
  <Teleport to="body">
    <dialog ref="dialog" class="modal-surface" :class="size === 'fullscreen' ? 'modal-surface--fullscreen' : ['w-[calc(100%_-_2rem)]', 'p-5', 'sm:p-6', size === 'sm' ? 'max-w-sm' : 'max-w-2xl']" :aria-labelledby="titleID" :aria-describedby="description ? descriptionID : undefined" @cancel.prevent="close" @click="backdrop" @close="onNativeClose">
      <div class="flex items-start justify-between gap-4 mb-4 shrink-0">
        <div class="min-w-0"><h2 :id="titleID" class="font-display text-lg" :class="size === 'fullscreen' ? 'truncate' : undefined" :title="size === 'fullscreen' ? title : undefined">{{ title }}</h2><p v-if="description" :id="descriptionID" class="mt-2 text-sm" style="color:var(--text-secondary)">{{ description }}</p></div>
        <button type="button" class="btn btn-ghost p-2 shrink-0" aria-label="关闭弹窗" :disabled="dismissible === false" @click="close"><AppIcon name="close" :size="18" /></button>
      </div>
      <slot />
      <div v-if="$slots.actions" class="flex justify-end gap-3 mt-5"><slot name="actions" /></div>
    </dialog>
  </Teleport>
</template>

<style scoped>
dialog { margin:auto; }
dialog::backdrop { background:var(--modal-backdrop); }
dialog.modal-surface--fullscreen {
  position: fixed;
  inset: 0;
  margin: 0;
  width: 100%;
  max-width: none;
  height: 100vh;
  height: 100dvh;
  max-height: none;
  border: 0;
  border-radius: 0;
  overflow: hidden;
  padding: max(1rem, env(safe-area-inset-top)) max(1rem, env(safe-area-inset-right)) max(1rem, env(safe-area-inset-bottom)) max(1rem, env(safe-area-inset-left));
}
dialog.modal-surface--fullscreen[open] { display: flex; flex-direction: column; }
</style>
