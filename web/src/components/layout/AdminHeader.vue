<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, useRoute, useRouter, type RouteLocationRaw } from 'vue-router'
import AdminUserMenu from '@/components/layout/AdminUserMenu.vue'
import { useSidebar } from '@/composables/useSidebar'
import ThemeToggle from '@/components/common/ThemeToggle.vue'

const route = useRoute()
const router = useRouter()
const { collapsed, toggle } = useSidebar()

const breadcrumbs = computed(() => {
  const items: { label: string; to?: RouteLocationRaw }[] = []
  const parentName = route.meta.breadcrumbParent
  if (parentName) {
    const parent = router.resolve({ name: parentName })
    items.push({ label: parent.meta.title || '返回列表', to: { name: parentName } })
  }
  items.push({ label: route.meta.title || '仪表盘' })
  return items
})
</script>

<template>
  <header
    class="h-16 sticky top-0 z-30 flex items-center gap-2 px-3 sm:gap-4 sm:px-6 border-b glass"
    style="border-color: var(--border)"
  >
    <button
      class="p-1.5 rounded-md transition-colors shrink-0"
      style="color: var(--text-secondary)"
      @click="toggle"
      :title="collapsed ? '展开侧栏' : '收起侧栏'"
      :aria-label="collapsed ? '展开侧栏' : '收起侧栏'"
    >
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
        <rect x="3" y="3" width="18" height="18" rx="2" />
        <line v-if="!collapsed" x1="9" y1="3" x2="9" y2="21" />
        <line v-else x1="3" y1="9" x2="21" y2="9" />
      </svg>
    </button>

    <nav aria-label="面包屑" class="flex-1 min-w-0">
      <ol class="flex items-center gap-2 min-w-0 whitespace-nowrap">
        <li v-for="(item, index) in breadcrumbs" :key="index" class="flex items-center gap-2 min-w-0">
          <span v-if="index > 0" class="meta-mono shrink-0" aria-hidden="true">/</span>
          <RouterLink
            v-if="item.to"
            :to="item.to"
            class="meta-mono truncate hover:text-[var(--accent)] transition-colors"
            :title="item.label"
          >{{ item.label }}</RouterLink>
          <h1 v-else id="admin-page-title" class="font-display text-base font-normal truncate" aria-current="page" :title="item.label">{{ item.label }}</h1>
        </li>
      </ol>
    </nav>

    <ThemeToggle />

    <AdminUserMenu />
  </header>
</template>
