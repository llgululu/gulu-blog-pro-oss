<script setup lang="ts">
import { useConfirm } from '@/composables/useConfirm'
import ModalDialog from './ModalDialog.vue'
const { state, accept, reject } = useConfirm()
</script>

<template>
  <ModalDialog :model-value="state.visible" :title="state.title" size="sm" :description="state.message" @update:model-value="!$event && reject()">
    <template #actions>
      <button type="button" class="btn btn-ghost" @click="reject">{{ state.cancelText }}</button>
      <button type="button" class="btn" :class="state.danger ? '' : 'btn-primary'" :style="state.danger ? 'background:#ef4444;color:#fff' : ''" @click="accept">{{ state.confirmText }}</button>
    </template>
  </ModalDialog>
</template>
