<script setup lang="ts">
import AppIcon from '@/components/common/AppIcon.vue'
import { useToast, type ToastType } from '@/composables/useToast'
import type { AppIconName } from '@/utils/icons'

const { toasts, remove } = useToast()

const icons: Record<ToastType, AppIconName> = {
  success: 'check',
  error: 'close',
  warning: 'warning',
  info: 'info',
}
const colors: Record<ToastType, string> = {
  success: 'var(--accent-2)',
  error: '#f87171',
  warning: '#fbbf24',
  info: 'var(--accent)',
}
</script>

<template>
  <Teleport to="body">
    <div class="fixed top-4 right-4 z-[100] flex flex-col gap-2 pointer-events-none">
      <TransitionGroup name="fade">
        <div
          v-for="t in toasts"
          :key="t.id"
          class="glass pointer-events-auto flex items-center gap-3 px-4 py-3 rounded-lg min-w-[260px] max-w-[360px]"
          role="alert"
          @click="remove(t.id)"
        >
          <span
            class="flex items-center justify-center w-6 h-6 rounded-full text-xs font-bold shrink-0"
            :style="{ background: colors[t.type], color: 'var(--on-accent)' }"
          >
            <AppIcon :name="icons[t.type]" :size="14" />
          </span>
          <span class="text-sm" style="color: var(--text-primary)">{{ t.message }}</span>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>
