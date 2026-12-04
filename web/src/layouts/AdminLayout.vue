<script setup lang="ts">
import { computed } from 'vue'
import { RouterView, useRoute } from 'vue-router'
import AdminSidebar from '@/components/layout/AdminSidebar.vue'
import AdminHeader from '@/components/layout/AdminHeader.vue'
import { useNoindex } from '@/composables/useSeo'

// keep the entire admin area out of search indexes
useNoindex()
const route = useRoute()
const isEditorWorkspace = computed(() => route.meta.workspace === 'column-editor' || route.meta.workspace === 'article-editor' || route.meta.workspace === 'about-editor')
</script>

<template>
  <div class="flex" :class="isEditorWorkspace ? 'admin-workspace' : 'min-h-screen'" style="background: var(--bg-primary)">
    <AdminSidebar :fit-viewport="isEditorWorkspace" />
    <div class="flex-1 min-w-0 min-h-0 flex flex-col">
      <AdminHeader class="shrink-0" />
      <main class="flex-1 min-w-0 p-4 sm:p-6" :class="{ 'admin-workspace-main': isEditorWorkspace }" aria-labelledby="admin-page-title">
        <RouterView v-slot="{ Component }">
          <Transition name="fade" mode="out-in">
            <component :is="Component" />
          </Transition>
        </RouterView>
      </main>
    </div>
  </div>
</template>

<style scoped>
.admin-workspace {
  height: 100vh;
  height: 100dvh;
  min-height: 0;
  overflow: hidden;
}
.admin-workspace-main {
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
}
</style>
