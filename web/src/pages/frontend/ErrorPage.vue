<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { useSeo } from '@/composables/useSeo'

const props = withDefaults(defineProps<{
  status?: 403 | 404 | 500 | 503
}>(), { status: 404 })

const router = useRouter()
const pages = {
  403: { title: '无权访问', description: '你没有访问此页面的权限，请联系站点管理员。', retryable: false },
  404: { title: '页面未找到', description: '页面走丢了，或从未存在过。', retryable: false },
  500: { title: '服务器出了点问题', description: '服务器暂时无法完成请求，请稍后刷新重试。', retryable: true },
  503: { title: '服务暂不可用', description: '站点暂时无法提供服务，请稍后再来。', retryable: true },
}
const page = computed(() => pages[props.status])

useSeo({ title: () => page.value.title, description: () => page.value.description, noindex: true })

function goBack() {
  // 直接打开错误页时没有站内上一页，回到首页而不是离开站点。
  const back = window.history.state?.back
  if (typeof back === 'string' && back.startsWith('/') && !back.startsWith('//')) {
    router.back()
  } else {
    void router.replace('/')
  }
}

function reload() {
  window.location.reload()
}

// 固定种子的星光布局，避免每次进入页面闪烁位置跳变
const stars = Array.from({ length: 16 }, (_, i) => {
  const r = (n: number) => ((Math.sin(i * 37.7 + n * 91.3) + 1) / 2)
  const size = `${(r(3) * 2 + 1.5).toFixed(1)}px`
  return {
    left: `${(r(1) * 88 + 4).toFixed(1)}%`,
    top: `${(r(2) * 70 + 8).toFixed(1)}%`,
    width: size,
    height: size,
    '--de': `${(r(4) * 4).toFixed(2)}s`,
    '--du': `${(r(5) * 2 + 2.5).toFixed(2)}s`,
  }
})
</script>

<template>
  <div class="nf-wrap min-h-[70vh] flex flex-col items-center justify-center text-center px-6 py-12 overflow-hidden">
    <div class="nf-stars" aria-hidden="true">
      <span v-for="(s, i) in stars" :key="i" :style="s" />
    </div>
    <div class="nf-grid" aria-hidden="true" />

    <div class="relative flex flex-col items-center">
      <div class="font-display text-8xl sm:text-[9rem] leading-none nf-digits" aria-hidden="true">
        <span
          v-for="(digit, i) in String(status)"
          :key="i"
          class="nf-float"
          :class="{ 'nf-float-mid': i === 1 }"
          :style="{ '--d': `${i * 0.7}s` }"
        >{{ digit }}</span>
      </div>
      <h1 class="mt-6 font-display text-2xl sm:text-3xl"><span class="sr-only">{{ status }} · </span>{{ page.title }}</h1>
      <p class="mt-3 max-w-md text-base sm:text-lg" style="color: var(--text-secondary)">{{ page.description }}</p>
      <div class="mt-8 flex flex-wrap items-center justify-center gap-3">
        <RouterLink to="/" class="btn btn-primary min-h-11">返回首页</RouterLink>
        <button v-if="page.retryable" type="button" class="btn btn-ghost min-h-11" @click="reload">刷新重试</button>
        <button v-else type="button" class="btn btn-ghost min-h-11" @click="goBack">返回上一页</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.nf-wrap { position: relative; }

/* 三个数字各自漂浮，相位错开 */
.nf-digits { position: relative; z-index: 1; }
.nf-float {
  display: inline-block;
  animation: nf-float 3.6s ease-in-out infinite;
  animation-delay: var(--d, 0s);
}
.nf-float-mid { animation-name: nf-float-mid; }
@keyframes nf-float {
  0%, 100% { transform: translateY(0); }
  50% { transform: translateY(-14px); }
}
@keyframes nf-float-mid {
  0%, 100% { transform: translateY(-6px); }
  50% { transform: translateY(10px); }
}

/* 透视网格地平线 */
.nf-grid {
  position: absolute;
  left: -20%;
  right: -20%;
  bottom: -6%;
  height: 46%;
  background-image:
    linear-gradient(rgba(var(--accent-rgb), 0.22) 1px, transparent 1px),
    linear-gradient(90deg, rgba(var(--accent-rgb), 0.22) 1px, transparent 1px);
  background-size: 44px 44px;
  transform: perspective(420px) rotateX(62deg);
  transform-origin: top center;
  mask-image: linear-gradient(to bottom, transparent, #000 32%, #000 78%, transparent);
  -webkit-mask-image: linear-gradient(to bottom, transparent, #000 32%, #000 78%, transparent);
  animation: nf-grid-move 2.4s linear infinite;
  pointer-events: none;
}
@keyframes nf-grid-move {
  from { background-position: 0 0; }
  to { background-position: 0 44px; }
}

/* 主题色星光闪烁 */
.nf-stars { position: absolute; inset: 0; pointer-events: none; }
.nf-stars span {
  position: absolute;
  border-radius: 50%;
  background: rgba(var(--accent-rgb), 0.8);
  box-shadow: 0 0 8px 2px rgba(var(--accent-rgb), 0.35);
  opacity: 0;
  animation: nf-twinkle var(--du, 3s) ease-in-out infinite;
  animation-delay: var(--de, 0s);
}
@keyframes nf-twinkle {
  0%, 100% { opacity: 0; transform: scale(0.8); }
  50% { opacity: 0.9; transform: scale(1.15); }
}
@media (prefers-reduced-motion: reduce) {
  .nf-float, .nf-grid, .nf-stars span { animation: none; }
  .nf-stars span { opacity: 0.45; }
}
</style>
