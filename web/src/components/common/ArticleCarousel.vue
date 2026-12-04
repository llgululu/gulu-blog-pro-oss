<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import type { ArticleListItem } from '@/types/article'
import { formatDate } from '@/utils/format'
import ImageWithLazy from './ImageWithLazy.vue'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ items: ArticleListItem[] }>()

const active = ref(0)
const carousel = ref<HTMLElement | null>(null)
let timer = 0

function go(i: number) {
  if (props.items.length === 0) return
  active.value = (i + props.items.length) % props.items.length
}
function start() {
  stop()
  if (!carousel.value || props.items.length < 2 || carousel.value.matches(':hover, :focus-within') || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
  timer = window.setInterval(() => go(active.value + 1), 5000)
}
function stop() {
  if (timer) window.clearInterval(timer)
  timer = 0
}

function select(i: number) { go(i); start() }
watch(() => props.items.length, count => {
  active.value = count ? Math.min(active.value, count - 1) : 0
  start()
}, { flush: 'post' })
onMounted(start)
onBeforeUnmount(stop)
</script>

<template>
  <div
    v-if="items.length"
    ref="carousel"
    role="region"
    aria-label="推荐文章轮播"
    class="article-carousel relative rounded-lg overflow-hidden h-full w-full min-h-[192px] sm:min-h-[280px] group"
    @mouseenter="stop"
    @mouseleave="start"
    @focusin="stop"
    @focusout="nextTick(start)"
  >
    <TransitionGroup name="fade">
      <RouterLink
        v-for="(it, i) in items"
        v-show="i === active"
        :key="it.id"
        :to="`/article/${it.slug}`"
        class="absolute inset-0 block"
      >
        <ImageWithLazy
          v-if="it.cover"
          :src="it.cover"
          :alt="it.title"
          ratio="auto"
          :rounded="false"
          class="absolute inset-0 w-full h-full"
        />
        <div v-else class="absolute inset-0" style="background: var(--display-grad); opacity: 0.25" />
        <div
          class="absolute inset-0"
          style="background: linear-gradient(to top, rgba(0,0,0,0.85), rgba(0,0,0,0.1) 60%, transparent)"
        />
        <div class="carousel-caption absolute bottom-0 left-0 right-0 p-4 sm:p-6">
          <span class="kicker mb-1 sm:mb-2 text-[10px] sm:text-xs">FEATURED · {{ formatDate(it.created_at) }}</span>
          <h3 class="font-display text-base sm:text-2xl text-white leading-tight mt-1 sm:mt-2 line-clamp-2">
            {{ it.title }}
          </h3>
        </div>
      </RouterLink>
    </TransitionGroup>

    <template v-if="items.length > 1">
      <button type="button" class="carousel-arrow carousel-arrow--previous" aria-label="上一篇推荐文章" @click="select(active - 1)"><AppIcon name="arrow-left" :size="20" /></button>
      <button type="button" class="carousel-arrow carousel-arrow--next" aria-label="下一篇推荐文章" @click="select(active + 1)"><AppIcon name="arrow-right" :size="20" /></button>
    </template>

    <!-- dots -->
    <div v-if="items.length > 1" class="absolute bottom-3 right-4 sm:bottom-4 sm:right-5 flex gap-1.5 sm:gap-2 z-10">
      <button
        v-for="(it, i) in items"
        :key="it.id"
        type="button"
        :aria-current="i === active ? 'true' : undefined"
        class="h-1.5 rounded-full transition-all"
        :style="{
          width: i === active ? '22px' : '8px',
          background: i === active ? 'var(--accent)' : 'rgba(255,255,255,0.5)',
        }"
        :aria-label="`第 ${i + 1} 篇`"
        @click.prevent="select(i)"
      />
    </div>
  </div>
</template>

<style scoped>
.carousel-caption { padding-inline: 64px; padding-bottom: 32px; }
.carousel-arrow {
  position: absolute;
  top: 50%;
  z-index: 10;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  border: 1px solid rgba(255, 255, 255, 0.25);
  border-radius: var(--radius-full);
  background: rgba(0, 0, 0, 0.16);
  color: #fff;
  backdrop-filter: blur(4px);
  transform: translateY(-50%);
  cursor: pointer;
  transition: opacity var(--transition-fast), background-color var(--transition-fast), border-color var(--transition-fast);
}
.carousel-arrow--previous { left: 12px; }
.carousel-arrow--next { right: 12px; }
.carousel-arrow:hover {
  background: rgba(0, 0, 0, 0.35);
  border-color: rgba(255, 255, 255, 0.55);
}
.carousel-arrow:active { background: rgba(0, 0, 0, 0.5); }
.carousel-arrow:focus-visible { outline: 2px solid #fff; outline-offset: 3px; }
/* Touch devices keep visible controls; mouse users reveal them on hover. */
@media (hover: hover) and (pointer: fine) {
  .carousel-arrow { opacity: 0; pointer-events: none; }
  .article-carousel:hover .carousel-arrow,
  .carousel-arrow:focus-visible { opacity: 1; pointer-events: auto; }
  .article-carousel:has(:focus-visible) .carousel-arrow { opacity: 1; pointer-events: auto; }
}
@media (prefers-reduced-motion: reduce) {
  .carousel-arrow { transition: none; }
}
</style>
