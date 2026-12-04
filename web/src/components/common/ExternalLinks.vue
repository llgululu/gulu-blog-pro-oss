<script setup lang="ts">
import type { ExternalLink } from '@/types/site-config'
import NavIcon from '@/components/common/NavIcon.vue'
withDefaults(defineProps<{ links: ExternalLink[]; variant?: 'tag' | 'button' | 'text' }>(), { variant: 'tag' })
</script>

<template>
  <div v-if="links.length" class="external-links flex flex-wrap items-center gap-2">
    <a
      v-for="link in links"
      :key="link.id"
      :href="link.url"
      :target="link.url.toLowerCase().startsWith('mailto:') ? undefined : '_blank'"
      rel="noopener noreferrer"
      :title="link.title"
      class="inline-flex items-center gap-1.5 min-w-0 max-w-full shrink-0 whitespace-nowrap"
      :class="variant === 'tag' ? 'tag-chip hover:text-[var(--accent)]' : variant === 'button' ? 'btn btn-ghost text-sm' : 'text-sm nav-link'"
    >
      <NavIcon v-if="link.icon" :icon="link.icon" :size="14" />
      <span class="truncate whitespace-nowrap">{{ link.title }}</span>
    </a>
  </div>
</template>
