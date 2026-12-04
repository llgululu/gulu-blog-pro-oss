<script setup lang="ts">
import { reactive, computed, ref, nextTick, onMounted, onUnmounted, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useSidebar } from '@/composables/useSidebar'

defineProps<{ fitViewport?: boolean }>()

const route = useRoute()
const { collapsed } = useSidebar()

const items = [
  { to: '/admin', label: '仪表盘', exact: true, icon: 'M3 13h8V3H3zM13 21h8V11h-8zM13 3v6h8V3zM3 21h8v-6H3z' },
  { to: '/admin/media', label: '媒体库', icon: 'M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z' },
]

const groups = [
  {
    label: '内容管理',
    icon: 'M4 4h16v4H4zM4 10h16v10H4z',
    children: [
      { to: '/admin/articles', label: '文章管理' },
      { to: '/admin/columns', label: '专栏管理' },
      { to: '/admin/categories', label: '分类管理' },
      { to: '/admin/tags', label: '标签管理' },
      { to: '/admin/comments', label: '评论管理' },
      { to: '/admin/about', label: '关于页' },
    ],
  },
  {
    label: '系统设置',
    icon: 'M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM19 12a7 7 0 0 0-.1-1l2-1.6-2-3.4-2.3 1a7 7 0 0 0-1.7-1L14.5 2h-4l-.4 2.4a7 7 0 0 0-1.7 1l-2.3-1-2 3.4L4 11a7 7 0 0 0 0 2l-2 1.6 2 3.4 2.3-1a7 7 0 0 0 1.7 1l.4 2.4h4l.4-2.4a7 7 0 0 0 1.7-1l2.3 1 2-3.4-2-1.6a7 7 0 0 0 .1-1z',
    children: [
      { to: '/admin/settings/site', label: '站点设置' },
      { to: '/admin/settings/ai', label: 'AI 设置' },
      { to: '/admin/nav-menus', label: '导航配置' },
      { to: '/admin/external-links', label: '外链管理' },
      { to: '/admin/donations', label: '捐赠管理' },
      { to: '/admin/pipelines', label: '流水线' },
      { to: '/admin/settings/image-hosting', label: '存储与上传' },
      { to: '/admin/settings/customization', label: '定制化' },
      { to: '/admin/settings/backup', label: '备份与迁移' },
    ],
  },
  {
    label: '数据分析',
    icon: 'M18 20V10M12 20V4M6 20v-6',
    children: [
      { to: '/admin/analytics/visitors', label: '访客统计' },
      { to: '/admin/analytics/articles', label: '文章分析' },
    ],
  },
  {
    label: '日志',
    icon: 'M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2',
    children: [
      { to: '/admin/logs/system', label: '系统日志' },
      { to: '/admin/pipeline-logs', label: '执行日志' },
      { to: '/admin/logs/login', label: '登录日志' },
    ],
  },
]

const manualExpansion = reactive(new Map<number, boolean>())
const popupGroup = ref<number | null>(null)

const hasActiveChild = computed(() => {
  return groups.map((g) => g.children.some((c) => route.path.startsWith(c.to)))
})

// Route selection supplies the default; explicit expand and collapse both take priority.
const expanded = computed(() => groups.map((_, i) => manualExpansion.get(i) ?? hasActiveChild.value[i]))

watch(() => route.path, () => {
  const activeGroup = hasActiveChild.value.findIndex(Boolean)
  if (activeGroup !== -1) manualExpansion.delete(activeGroup)
  closePopup()
})

function toggleGroup(i: number) {
  if (collapsed.value) {
    popupGroup.value = popupGroup.value === i ? null : i
    return
  }
  manualExpansion.set(i, !expanded.value[i])
}

function closePopup() {
  popupGroup.value = null
}

function active(to: string, exact?: boolean): boolean {
  return exact ? route.path === to : route.path.startsWith(to)
}

const triggerEls = ref<Record<number, HTMLElement | null>>({})
const popupStyle = ref<Record<string, string>>({})

function setTriggerRef(gi: number, el: any) {
  triggerEls.value[gi] = el as HTMLElement | null
}

watch(popupGroup, async (val) => {
  if (val === null || !collapsed.value) {
    popupStyle.value = {}
    return
  }
  await nextTick()
  const el = triggerEls.value[val]
  if (!el) return
  const rect = el.getBoundingClientRect()
  popupStyle.value = {
    top: `${rect.top}px`,
    left: `${rect.right + 8}px`,
  }
})

function onClickOutside(e: MouseEvent) {
  if (popupGroup.value === null) return
  const target = e.target as HTMLElement
  if (target.closest('.sidebar-popup') || target.closest('.sidebar-group-trigger')) return
  popupGroup.value = null
}

onMounted(() => document.addEventListener('click', onClickOutside))
onUnmounted(() => document.removeEventListener('click', onClickOutside))
</script>

<template>
  <aside
    :class="collapsed ? 'w-16' : 'w-60'"
    class="shrink-0 min-h-0 h-screen sticky top-0 flex flex-col border-r transition-all duration-300 overflow-hidden"
    :style="{ height: fitViewport ? '100%' : undefined }"
    style="background: var(--bg-secondary); border-color: var(--border)"
  >
    <RouterLink to="/admin" class="flex items-center gap-2 h-16 px-4 border-b shrink-0" :class="collapsed ? 'justify-center' : 'px-5'" style="border-color: var(--border)">
      <span
        class="w-8 h-8 rounded-md flex items-center justify-center font-display font-bold shrink-0"
        style="background: var(--display-grad); color: var(--on-accent)"
      >
        G
      </span>
      <span v-if="!collapsed" class="font-display text-base whitespace-nowrap">控制台</span>
    </RouterLink>

    <nav class="flex-1 p-3 flex flex-col gap-1 overflow-y-auto">
      <RouterLink
        v-for="it in items"
        :key="it.to"
        :to="it.to"
        class="flex items-center gap-3 px-3 py-2.5 rounded-md text-sm transition-colors whitespace-nowrap"
        :class="collapsed ? 'justify-center' : ''"
        :style="{
          color: active(it.to, it.exact) ? 'var(--on-accent)' : 'var(--text-secondary)',
          background: active(it.to, it.exact) ? 'var(--accent)' : 'transparent',
        }"
      >
        <svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="shrink-0">
          <path :d="it.icon" />
        </svg>
        <span v-if="!collapsed">{{ it.label }}</span>
      </RouterLink>

      <!-- expandable groups -->
      <template v-for="(group, gi) in groups" :key="group.label">
        <!-- parent trigger -->
        <button
          type="button"
          :ref="(el: any) => setTriggerRef(gi, el)"
          class="sidebar-group-trigger flex items-center gap-3 w-full px-3 py-2.5 rounded-md text-sm text-left cursor-pointer transition-colors whitespace-nowrap select-none"
          :aria-label="group.label"
          :aria-expanded="collapsed ? popupGroup === gi : expanded[gi]"
          @click="toggleGroup(gi)"
          @keydown.esc="closePopup"
          :class="collapsed ? 'justify-center' : ''"
          :style="{
            color: hasActiveChild[gi] ? 'var(--accent)' : 'var(--text-secondary)',
            background: 'transparent',
          }"
          :title="collapsed ? group.label : undefined"
        >
          <svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="shrink-0">
            <path :d="group.icon" />
          </svg>
          <span v-if="!collapsed" class="flex-1">{{ group.label }}</span>
          <svg
            v-if="!collapsed"
            width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"
            class="shrink-0 transition-transform duration-200"
            :style="{ transform: expanded[gi] ? 'rotate(180deg)' : 'rotate(0)' }"
          >
            <path d="M6 9l6 6 6-6" />
          </svg>
        </button>

        <!-- children (expanded sidebar) -->
        <div v-if="!collapsed && expanded[gi]" class="flex flex-col gap-0.5 ml-5 pl-3" style="border-left: 1px solid var(--border)">
          <RouterLink
            v-for="child in group.children"
            :key="child.to"
            :to="child.to"
            class="flex items-center px-3 py-2 rounded-md text-sm transition-colors whitespace-nowrap"
            :style="{
              color: active(child.to) ? 'var(--on-accent)' : 'var(--text-secondary)',
              background: active(child.to) ? 'var(--accent)' : 'transparent',
            }"
          >
            {{ child.label }}
          </RouterLink>
        </div>
      </template>
    </nav>

    <RouterLink
      to="/"
      class="m-3 px-3 py-2.5 rounded-md text-sm btn-ghost flex items-center justify-center gap-2 whitespace-nowrap shrink-0"
    >
      <svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="shrink-0">
        <path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z" />
        <polyline points="9 22 9 12 15 12 15 22" />
      </svg>
      <span v-if="!collapsed">返回前台</span>
    </RouterLink>
  </aside>

  <!-- collapsed popup (teleported to body to escape overflow-hidden) -->
  <Teleport to="body">
    <Transition name="fade">
      <div
        v-if="collapsed && popupGroup !== null"
        class="sidebar-popup fixed py-1 rounded-lg shadow-lg border z-[100] min-w-[140px]"
        :style="popupStyle"
        style="background: var(--bg-secondary); border-color: var(--border)"
      >
        <RouterLink
          v-for="child in groups[popupGroup].children"
          :key="child.to"
          :to="child.to"
          class="flex items-center px-3 py-1.5 text-sm transition-colors whitespace-nowrap"
          :style="{
            color: active(child.to) ? 'var(--on-accent)' : 'var(--text-secondary)',
            background: active(child.to) ? 'var(--accent)' : 'transparent',
          }"
          @click="closePopup"
        >
          {{ child.label }}
        </RouterLink>
      </div>
    </Transition>
  </Teleport>
</template>
