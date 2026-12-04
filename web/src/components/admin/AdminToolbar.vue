<script setup lang="ts">
// Layout only: pages retain their forms, filters, async state and action handlers.
withDefaults(defineProps<{ label: string; align?: 'center' | 'end' }>(), { align: 'center' })
</script>

<template>
  <section class="card p-4 admin-toolbar" :aria-label="label">
    <div class="flex flex-col gap-3 sm:flex-row sm:flex-wrap" :class="align === 'end' ? 'sm:items-end' : 'sm:items-center'">
      <div v-if="$slots.default" class="min-w-0 flex-1 flex flex-wrap items-center gap-3">
        <slot />
      </div>
      <div v-if="$slots.actions" class="admin-toolbar-actions flex flex-wrap items-center gap-2 sm:ml-auto">
        <slot name="actions" />
      </div>
    </div>
    <div v-if="$slots.footer" class="mt-3 border-t pt-3" style="border-color:var(--border)">
      <slot name="footer" />
    </div>
  </section>
</template>
