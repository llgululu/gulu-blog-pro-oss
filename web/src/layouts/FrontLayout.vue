<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from 'vue'
import { RouterView, useRoute } from 'vue-router'
import Navbar from '@/components/layout/Navbar.vue'
import Footer from '@/components/layout/Footer.vue'
import BackToTop from '@/components/common/BackToTop.vue'
import GlobalSearch from '@/components/common/GlobalSearch.vue'
import SiteCustomization from '@/components/common/SiteCustomization.vue'
import ParticleBackground from '@/components/common/ParticleBackground.vue'
import type { CustomizationRouteChange } from '@/types/customization'
import { useNavMenuStore } from '@/stores/navMenu'
import { useSiteConfigStore } from '@/stores/siteConfig'
import { initAnalytics, type AnalyticsHandle } from '@/utils/analytics'
import { sendPageview } from '@/utils/pageview'

const navMenuStore = useNavMenuStore()
const site = useSiteConfigStore()
const route = useRoute()
const pageReady = ref(false)
const routeChange = ref<CustomizationRouteChange | null>(null)
let lastReadyPath = route.fullPath
let readyVersion = 0
let analytics: AnalyticsHandle | null = null

// 公开站点配置就绪后初始化第三方统计，每个文档只注入一次
watch(() => site.loaded, (loaded) => {
  if (!loaded || analytics) return
  analytics = initAnalytics(site.config as unknown as Record<string, string> | null)
}, { immediate: true })

// SPA 路由切换向百度统计补发页面浏览
watch(() => route.fullPath, (path) => analytics?.notifyRouteChange(path))

// 页面浏览埋点：首次落地带来源，SPA 切页标记站内
let lastPageviewPath = ''
watch(() => route.path, (path) => {
  if (path === lastPageviewPath) return
  const initial = lastPageviewPath === ''
  lastPageviewPath = path
  sendPageview(path, { initial })
}, { immediate: true })

async function markPageReady() {
  const version = ++readyVersion
  await nextTick()
  if (version !== readyVersion) return
  pageReady.value = true
  if (lastReadyPath !== route.fullPath) {
    routeChange.value = { from: lastReadyPath, to: route.fullPath }
    lastReadyPath = route.fullPath
  }
}

watch(() => ({ path: route.fullPath, record: route.matched[route.matched.length - 1] }), (current, previous) => {
  pageReady.value = false
  ++readyVersion
  // A different page waits for after-enter. Reused components (query/hash
  // changes or another article slug) have no enter transition.
  if (current.record === previous.record) void markPageReady()
}, { flush: 'post' })

onMounted(() => {
  navMenuStore.fetchMenus()
  void markPageReady()
})
</script>

<template>
  <div class="min-h-screen flex flex-col relative">
    <!-- 全局氛围层：粒子 + 双侧光晕，固定铺满视口，内容层在其上 -->
    <div class="fixed inset-0 pointer-events-none overflow-hidden" aria-hidden="true">
      <div class="aurora aurora-1" style="width: 560px; height: 560px; top: -180px; right: -120px" />
      <div class="aurora aurora-2" style="width: 620px; height: 620px; bottom: -220px; left: -160px" />
      <ParticleBackground :density="55" />
    </div>
    <Navbar />
    <main id="blog-main" class="flex-1 relative">
      <RouterView v-slot="{ Component }">
        <Transition name="page" mode="out-in" @before-enter="pageReady = false" @after-enter="markPageReady">
          <component :is="Component" />
        </Transition>
      </RouterView>
    </main>
    <div class="relative">
      <Footer />
    </div>
    <BackToTop />
    <GlobalSearch />
    <SiteCustomization :page-ready="pageReady" :route-change="routeChange" />
  </div>
</template>
