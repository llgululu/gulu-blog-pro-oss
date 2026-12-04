<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'

const props = defineProps<{ loading: boolean; error: string; hasMore: boolean; count: number; total: number }>()
const emit = defineEmits<{ load: [] }>()
const sentinel = ref<HTMLElement | null>(null)
const nearEnd = ref(false)
let observer: IntersectionObserver | undefined

watch(() => [nearEnd.value, props.loading, props.hasMore, props.error], () => {
  if (nearEnd.value && !props.loading && props.hasMore && !props.error) emit('load')
}, { flush: 'post' })

onMounted(() => {
  if (!sentinel.value || !('IntersectionObserver' in window)) return
  observer = new IntersectionObserver(([entry]) => { nearEnd.value = !!entry?.isIntersecting }, { rootMargin: '400px 0px' })
  observer.observe(sentinel.value)
})
onBeforeUnmount(() => observer?.disconnect())
</script>

<template>
  <div ref="sentinel" class="py-8 text-center min-h-24">
    <p v-if="error" role="alert" class="text-sm mb-3">{{ error }}</p>
    <p v-else class="meta-mono mb-3" role="status">
      {{ loading ? '加载中…' : hasMore ? `已加载 ${count} / ${total} 个` : `已加载全部 ${count} 个` }}
    </p>
    <button v-if="error || hasMore" type="button" class="btn btn-ghost" :disabled="loading" @click="emit('load')">
      {{ error ? '重试' : loading ? '加载中…' : '加载更多' }}
    </button>
  </div>
</template>
