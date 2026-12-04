<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useSiteConfigStore } from '@/stores/siteConfig'
import { useNavMenuStore } from '@/stores/navMenu'
import ThemeToggle from '@/components/common/ThemeToggle.vue'
import SearchBox from '@/components/common/SearchBox.vue'
import NavIcon from '@/components/common/NavIcon.vue'
import type { NavMenuTreeItem } from '@/types/nav-menu'

const site = useSiteConfigStore()
const navStore = useNavMenuStore()
const route = useRoute()
const mobileOpen = ref(false)
const expandedMobile = ref<Set<string>>(new Set())

onMounted(() => {
  navStore.fetchMenus()
})

const menus = computed(() => navStore.menus)

function isActive(url: string): boolean {
  return url === '/' ? route.path === '/' : route.path.startsWith(url)
}

function hasChildren(item: NavMenuTreeItem): boolean {
  return item.children && item.children.length > 0
}

function toggleMobile(id: string) {
  if (expandedMobile.value.has(id)) {
    expandedMobile.value.delete(id)
  } else {
    expandedMobile.value.add(id)
  }
}

function closeMobile() {
  mobileOpen.value = false
  expandedMobile.value.clear()
}
</script>

<template>
  <header id="blog-nav" class="sticky top-0 z-40 glass">
    <div class="max-w-6xl mx-auto px-4 sm:px-6 h-16 flex items-center gap-4">
      <!-- logo -->
      <RouterLink to="/" class="flex items-center gap-2 shrink-0">
        <span
          class="w-8 h-8 rounded-md flex items-center justify-center font-display font-bold text-lg"
          style="background: var(--display-grad); color: var(--on-accent)"
        >
          G
        </span>
        <span class="font-display text-lg tracking-tight hidden sm:block">{{ site.siteName }}</span>
      </RouterLink>

      <!-- desktop nav -->
      <nav class="hidden md:flex items-center gap-6 ml-4">
        <template v-for="item in menus" :key="item.id">
          <!-- simple link (no children) -->
          <template v-if="!hasChildren(item)">
            <RouterLink
              v-if="item.type !== 'external'"
              :to="item.url"
              class="nav-link text-sm transition-colors"
              :class="{ 'is-active': isActive(item.url) }"
              :style="{ color: isActive(item.url) ? 'var(--accent)' : 'var(--text-secondary)' }"
            >
              <NavIcon v-if="item.icon" :icon="item.icon" :size="15" class="mr-1" />
              {{ item.label }}
            </RouterLink>
            <a
              v-else
              :href="item.url"
              :target="item.target || '_blank'"
              rel="noopener noreferrer"
              class="nav-link text-sm transition-colors inline-flex items-center"
              style="color: var(--text-secondary)"
            >
              <NavIcon v-if="item.icon" :icon="item.icon" :size="15" class="mr-1" />
              {{ item.label }}
            </a>
          </template>

          <!-- dropdown with children -->
          <div v-else class="relative group">
            <component
              :is="item.type !== 'external' ? RouterLink : 'a'"
              v-bind="item.type !== 'external' ? { to: item.url } : { href: item.url, target: item.target || '_blank', rel: 'noopener noreferrer' }"
              class="nav-link text-sm transition-colors inline-flex items-center gap-1"
              :style="{ color: isActive(item.url) ? 'var(--accent)' : 'var(--text-secondary)' }"
            >
              {{ item.label }}
              <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="transition-transform group-hover:rotate-180">
                <path d="M6 9l6 6 6-6" />
              </svg>
            </component>
            <div class="absolute left-0 top-full pt-2 opacity-0 invisible group-hover:opacity-100 group-hover:visible transition-all duration-200">
              <div class="rounded-lg shadow-lg border py-1 min-w-[140px]" style="background: var(--bg-secondary); border-color: var(--border)">
                <template v-for="child in item.children" :key="child.id">
                  <RouterLink
                    v-if="child.type !== 'external'"
                    :to="child.url"
                    class="flex items-center px-4 py-2 text-sm transition-colors whitespace-nowrap"
                    :style="{
                      color: isActive(child.url) ? 'var(--accent)' : 'var(--text-secondary)',
                    }"
                  >
                    <NavIcon v-if="child.icon" :icon="child.icon" :size="14" class="mr-1.5" />
                    {{ child.label }}
                  </RouterLink>
                  <a
                    v-else
                    :href="child.url"
                    :target="child.target || '_blank'"
                    rel="noopener noreferrer"
                    class="flex items-center px-4 py-2 text-sm transition-colors whitespace-nowrap"
                    style="color: var(--text-secondary)"
                  >
                    <NavIcon v-if="child.icon" :icon="child.icon" :size="14" class="mr-1.5" />
                    {{ child.label }}
                  </a>
                </template>
              </div>
            </div>
          </div>
        </template>
      </nav>

      <div class="flex-1" />

      <div class="hidden sm:block">
        <SearchBox compact />
      </div>
      <ThemeToggle />

      <!-- mobile toggle -->
      <button
        class="md:hidden w-9 h-9 rounded-md btn-ghost flex items-center justify-center"
        aria-label="菜单"
        @click="mobileOpen = !mobileOpen"
      >
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path v-if="!mobileOpen" d="M3 6h18M3 12h18M3 18h18" stroke-linecap="round" />
          <path v-else d="M6 6l12 12M18 6L6 18" stroke-linecap="round" />
        </svg>
      </button>
    </div>

    <!-- mobile menu -->
    <Transition name="fade">
      <nav v-if="mobileOpen" class="md:hidden border-t px-4 py-3 flex flex-col gap-1" style="border-color: var(--border)">
        <template v-for="item in menus" :key="item.id">
          <!-- simple link -->
          <template v-if="!hasChildren(item)">
            <RouterLink
              v-if="item.type !== 'external'"
              :to="item.url"
              class="py-2 px-3 rounded-md text-sm"
              :style="{
                color: isActive(item.url) ? 'var(--accent)' : 'var(--text-primary)',
                background: isActive(item.url) ? 'rgba(var(--accent-rgb),0.1)' : 'transparent',
              }"
              @click="closeMobile"
            >
              {{ item.label }}
            </RouterLink>
            <a
              v-else
              :href="item.url"
              :target="item.target || '_blank'"
              rel="noopener noreferrer"
              class="py-2 px-3 rounded-md text-sm block"
              style="color: var(--text-primary)"
              @click="closeMobile"
            >
              {{ item.label }}
            </a>
          </template>

          <!-- expandable parent with children -->
          <template v-else>
            <div class="py-2 px-3 rounded-md text-sm flex items-center justify-between cursor-pointer select-none" @click="toggleMobile(item.id)">
              <span
                :style="{
                  color: isActive(item.url) ? 'var(--accent)' : 'var(--text-primary)',
                }"
              >{{ item.label }}</span>
              <svg
                width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"
                class="shrink-0 transition-transform duration-200"
                :style="{ transform: expandedMobile.has(item.id) ? 'rotate(180deg)' : 'rotate(0)' }"
              >
                <path d="M6 9l6 6 6-6" />
              </svg>
            </div>
            <div v-if="expandedMobile.has(item.id)" class="ml-4 pl-3 flex flex-col gap-1" style="border-left: 2px solid var(--border)">
              <template v-for="child in item.children" :key="child.id">
                <RouterLink
                  v-if="child.type !== 'external'"
                  :to="child.url"
                  class="py-2 px-3 rounded-md text-sm"
                  :style="{
                    color: isActive(child.url) ? 'var(--accent)' : 'var(--text-primary)',
                    background: isActive(child.url) ? 'rgba(var(--accent-rgb),0.1)' : 'transparent',
                  }"
                  @click="closeMobile"
                >
                  {{ child.label }}
                </RouterLink>
                <a
                  v-else
                  :href="child.url"
                  :target="child.target || '_blank'"
                  rel="noopener noreferrer"
                  class="py-2 px-3 rounded-md text-sm block"
                  style="color: var(--text-primary)"
                  @click="closeMobile"
                >
                  {{ child.label }}
                </a>
              </template>
            </div>
          </template>
        </template>
        <div class="pt-2"><SearchBox /></div>
      </nav>
    </Transition>
  </header>
</template>
