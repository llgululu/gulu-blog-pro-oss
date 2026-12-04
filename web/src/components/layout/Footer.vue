<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, useId, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useSiteConfigStore } from '@/stores/siteConfig'
import ExternalLinks from '@/components/common/ExternalLinks.vue'

const site = useSiteConfigStore()
const linksExpanded = ref(false)
const linksID = useId()
const linksProbe = ref<HTMLElement | null>(null)
const collapsedCount = ref(3)
const hasMoreLinks = computed(() => site.externalLinks.length > collapsedCount.value)
const visibleLinks = computed(() => linksExpanded.value
  ? site.externalLinks
  : site.externalLinks.slice(0, collapsedCount.value))
let observer: ResizeObserver | undefined
let measureFrame = 0

function measureLinks() {
  const probe = linksProbe.value
  if (!probe || !probe.clientWidth) return
  const items = Array.from(probe.querySelectorAll<HTMLElement>('.footer-about, .external-links > a'))
  let rows = 0
  let rowTop = -Infinity
  let count = 0
  for (const item of items) {
    const top = item.getBoundingClientRect().top
    if (top > rowTop + 1) {
      rows++
      rowTop = top
    }
    if (rows > 2) break
    count++
  }
  // The fixed About link occupies the first position.
  collapsedCount.value = Math.max(0, count - 1)
}

function queueMeasure() {
  cancelAnimationFrame(measureFrame)
  measureFrame = requestAnimationFrame(measureLinks)
}

function observeLinks() {
  observer?.disconnect()
  if (!linksProbe.value) return
  observer?.observe(linksProbe.value)
  linksProbe.value.querySelectorAll<HTMLElement>('.footer-about, .external-links > a')
    .forEach(item => observer?.observe(item))
  measureLinks()
}

onMounted(() => {
  if (typeof ResizeObserver !== 'undefined') observer = new ResizeObserver(queueMeasure)
  observeLinks()
  window.addEventListener('resize', queueMeasure)
})
watch(() => site.externalLinks, observeLinks, { deep: true, flush: 'post' })
onBeforeUnmount(() => {
  observer?.disconnect()
  cancelAnimationFrame(measureFrame)
  window.removeEventListener('resize', queueMeasure)
})

</script>

<template>
  <footer id="blog-footer" class="border-t mt-20" style="border-color: var(--border)">
    <div class="max-w-6xl mx-auto px-4 sm:px-6 py-10 flex flex-col sm:flex-row gap-6 justify-between items-center">
      <div class="footer-description min-w-0 flex-1 text-center sm:text-left">
        <div class="font-display text-lg">{{ site.siteName }}</div>
        <p class="text-sm mt-1" style="color: var(--text-secondary)">{{ site.siteDescription }}</p>
      </div>

      <nav aria-label="页脚链接" class="footer-links">
        <div :id="linksID" class="footer-link-flow">
          <RouterLink to="/about" class="footer-about text-sm nav-link">关于</RouterLink>
          <ExternalLinks :links="visibleLinks" variant="text" />
        </div>
        <!-- Measure natural wrapping without adding hidden links to keyboard navigation. -->
        <div ref="linksProbe" class="footer-link-flow footer-links-probe" aria-hidden="true" inert>
          <span class="footer-about text-sm nav-link">关于</span>
          <ExternalLinks :links="site.externalLinks" variant="text" />
        </div>
        <button
          v-if="hasMoreLinks || linksExpanded"
          type="button"
          class="footer-links-toggle"
          :aria-expanded="linksExpanded"
          :aria-controls="linksID"
          @click="linksExpanded = !linksExpanded"
        >
          {{ linksExpanded ? '收起' : '更多' }}
          <span class="sr-only">页脚链接</span>
        </button>
      </nav>
    </div>
    <div class="footer-legal max-w-6xl mx-auto px-4 sm:px-6 text-center pb-8 meta-mono flex flex-col gap-1">
      <span>{{ site.footerText }}</span>
      <template v-if="site.icpVisible && site.icpNumber">
        <a v-if="site.icpLink" :href="site.icpLink" target="_blank" rel="noopener" class="hover:text-[var(--accent)] transition" style="color: var(--text-secondary)">{{ site.icpNumber }}</a>
        <span v-else style="color: var(--text-secondary)">{{ site.icpNumber }}</span>
      </template>
      <template v-if="site.icpVisible && site.psbNumber">
        <a v-if="site.psbLink" :href="site.psbLink" target="_blank" rel="noopener" class="hover:text-[var(--accent)] transition" style="color: var(--text-secondary)">{{ site.psbNumber }}</a>
        <span v-else style="color: var(--text-secondary)">{{ site.psbNumber }}</span>
      </template>
    </div>
  </footer>
</template>

<style scoped>
.footer-description,
.footer-legal {
  max-width: 100%;
  overflow-wrap: anywhere;
}
.footer-links {
  position: relative;
  width: 100%;
  max-width: 28rem;
  min-width: 0;
  color: var(--text-secondary);
  text-align: center;
}
.footer-link-flow {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  gap: 8px 16px;
}
.footer-link-flow :deep(.external-links) {
  display: contents;
}
.footer-links-probe {
  position: absolute;
  inset: 0 0 auto;
  height: 0;
  overflow: hidden;
  align-content: flex-start;
  visibility: hidden;
  pointer-events: none;
}
.footer-about,
.footer-link-flow :deep(.external-links > a) {
  flex: 0 0 auto;
  max-width: min(9rem, 100%);
  min-width: 0;
  padding-block: 4px;
  line-height: 24px;
  white-space: nowrap;
}
.footer-link-flow :deep(.external-links > a > svg),
.footer-link-flow :deep(.external-links > a > img) {
  flex-shrink: 0;
}
.footer-link-flow :deep(.external-links > a > span:last-child) {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.footer-links-toggle {
  margin-top: 10px;
  padding: 4px 12px;
  border-radius: var(--radius-md);
  color: var(--text-secondary);
  font-size: 12px;
  line-height: 24px;
  cursor: pointer;
  transition: color var(--transition-fast), background-color var(--transition-fast);
}
.footer-links-toggle:hover,
.footer-links-toggle[aria-expanded='true'] {
  background: rgba(var(--accent-rgb), 0.08);
  color: var(--accent);
}
.footer-links-toggle:active {
  background: rgba(var(--accent-rgb), 0.14);
}
.footer-links-toggle:focus-visible,
.footer-about:focus-visible,
.footer-link-flow :deep(a:focus-visible) {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}
@media (min-width: 640px) {
  .footer-links {
    width: 50%;
    flex-shrink: 0;
    text-align: right;
  }
  .footer-link-flow {
    justify-content: flex-end;
  }
}
@media (any-pointer: coarse) {
  .footer-about,
  .footer-link-flow :deep(.external-links > a),
  .footer-links-toggle {
    min-height: 44px;
    padding-block: 10px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .footer-links-toggle {
    transition: none;
  }
}
</style>
