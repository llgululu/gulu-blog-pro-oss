<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useSiteConfigStore } from '@/stores/siteConfig'
import { decodeCustomization } from '@/utils/customization-config'
import { createCustomizationRuntime, type CustomizationRuntime } from '@/utils/customization-runtime'
import type { CustomizationRouteChange } from '@/types/customization'

const props = defineProps<{ pageReady: boolean; routeChange: CustomizationRouteChange | null }>()
const site = useSiteConfigStore()
const container = ref<HTMLElement | null>(null)
let runtime: CustomizationRuntime | null = null
let disposed = false

watch(() => [site.loaded, props.pageReady, container.value] as const, async () => {
  if (!site.loaded || !props.pageReady || !container.value || runtime || disposed) return
  await nextTick()
  if (runtime || disposed || !container.value) return
  const { config, error } = decodeCustomization(site.config?.customization)
  if (error) console.error('[博客定制化] 配置读取失败', error)
  runtime = createCustomizationRuntime(container.value)
  void runtime.start(config).catch((error: unknown) => {
    console.error('[博客定制化] 初始化失败', error)
  })
}, { immediate: true, flush: 'post' })

watch(() => props.routeChange, async (change) => {
  if (!change || !runtime) return
  await nextTick()
  if (!disposed) runtime?.notifyRouteChange(change)
}, { flush: 'post' })

onBeforeUnmount(() => {
  disposed = true
  runtime?.dispose()
})
</script>

<template>
  <div id="blog-custom-html" ref="container" />
</template>
