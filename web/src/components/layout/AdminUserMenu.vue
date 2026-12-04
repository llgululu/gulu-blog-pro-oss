<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useSiteConfigStore } from '@/stores/siteConfig'
import { useToast } from '@/composables/useToast'

const auth = useAuthStore()
const site = useSiteConfigStore()
const route = useRoute()
const router = useRouter()
const toast = useToast()
const root = ref<HTMLElement | null>(null)
const trigger = ref<HTMLButtonElement | null>(null)
const menu = ref<HTMLElement | null>(null)
const open = ref(false)
const loggingOut = ref(false)
const logoutError = ref('')
const displayName = computed(() => site.authorName.trim() || auth.username || '管理员')

function close(restoreFocus = false) {
  open.value = false
  if (restoreFocus) trigger.value?.focus()
}

async function show(last = false) {
  open.value = true
  await nextTick()
  const items = menu.value?.querySelectorAll<HTMLElement>('[role="menuitem"]:not(:disabled)')
  if (items?.length) items[last ? items.length - 1 : 0]?.focus()
}

function onTriggerKey(event: KeyboardEvent) {
  if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
    event.preventDefault()
    void show(event.key === 'ArrowUp')
  }
}

function onMenuKey(event: KeyboardEvent) {
  if (event.key === 'Escape') { event.preventDefault(); close(true); return }
  // Restore the tab order to the trigger before allowing normal page navigation.
  if (event.key === 'Tab') { close(true); return }
  const items = Array.from(menu.value?.querySelectorAll<HTMLElement>('[role="menuitem"]:not(:disabled)') ?? [])
  if (!items.length) return
  const index = items.indexOf(document.activeElement as HTMLElement)
  let target: number
  switch (event.key) {
    case 'ArrowDown': target = (index + 1) % items.length; break
    case 'ArrowUp': target = (index - 1 + items.length) % items.length; break
    case 'Home': target = 0; break
    case 'End': target = items.length - 1; break
    default: return
  }
  event.preventDefault()
  items[target]?.focus()
}

function onOutside(event: PointerEvent) {
  if (!root.value?.contains(event.target as Node)) close()
}

function onFocusOut(event: FocusEvent) {
  if (loggingOut.value) return
  if (!root.value?.contains(event.relatedTarget as Node | null)) close()
}

async function logout() {
  if (loggingOut.value) return
  loggingOut.value = true
  logoutError.value = ''
  try {
    await auth.logout()
    close()
    toast.success('已退出登录')
    await router.replace('/admin/login')
  } catch (error) {
    logoutError.value = (error as Error).message || '退出失败，请重试'
    await show()
  } finally {
    loggingOut.value = false
  }
}

watch(() => route.fullPath, () => close())
onMounted(() => document.addEventListener('pointerdown', onOutside))
onBeforeUnmount(() => document.removeEventListener('pointerdown', onOutside))
</script>

<template>
  <div ref="root" class="relative shrink-0 pl-2 sm:pl-3 ml-1 border-l" style="border-color: var(--border)" @focusout="onFocusOut">
    <button
      ref="trigger" type="button"
      class="flex min-h-11 items-center gap-2 rounded-md px-1.5 sm:px-2 hover:bg-[var(--bg-tertiary)] transition-colors"
      :aria-label="`用户菜单：${displayName}`" aria-haspopup="menu" :aria-expanded="open" aria-controls="admin-user-menu"
      @click="open ? close() : show()" @keydown="onTriggerKey" @keydown.esc.prevent="close(true)"
    >
      <span class="w-8 h-8 shrink-0 rounded-full flex items-center justify-center font-display text-sm overflow-hidden" style="background: var(--bg-tertiary); color: var(--accent)">
        <img v-if="site.authorAvatar" :src="site.authorAvatar" alt="" class="w-full h-full object-cover" />
        <span v-else aria-hidden="true">{{ displayName.slice(0, 1).toUpperCase() }}</span>
      </span>
      <span class="text-sm hidden sm:block max-w-36 truncate" style="color: var(--text-primary)">{{ displayName }}</span>
      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true"><path d="m6 9 6 6 6-6" /></svg>
    </button>
    <div
      v-if="open" id="admin-user-menu" ref="menu" role="menu" aria-label="用户菜单"
      class="absolute right-0 top-full mt-2 w-44 max-w-[calc(100vw-2rem)] rounded-lg border p-1 shadow-lg z-50"
      style="background: var(--bg-secondary); border-color: var(--border)"
      @keydown="onMenuKey"
    >
      <RouterLink to="/admin/profile" role="menuitem" tabindex="-1" class="flex min-h-11 items-center gap-2 px-3 rounded-md text-sm hover:bg-[var(--bg-tertiary)]" @click="close()">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true"><circle cx="12" cy="8" r="4" /><path d="M4 21v-2a8 8 0 0 1 16 0v2" /></svg>
        个人中心
      </RouterLink>
      <div role="separator" class="my-1 border-t" style="border-color: var(--border)"></div>
      <button type="button" role="menuitem" tabindex="-1" :disabled="loggingOut" :aria-busy="loggingOut" class="flex w-full min-h-11 items-center gap-2 px-3 rounded-md text-sm text-left hover:bg-[var(--bg-tertiary)]" @click="logout">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true"><path d="M9 5H4v14h5m6-14 7 7-7 7M9 12h13" /></svg>
        退出登录<span v-if="loggingOut" class="sr-only">，正在退出</span>
      </button>
      <p v-if="logoutError" role="alert" class="px-3 py-2 text-sm break-words">{{ logoutError }}</p>
    </div>
  </div>
</template>
