<script setup lang="ts">
import AppIcon from '@/components/common/AppIcon.vue'
import { ref } from 'vue'
import hljs from 'highlight.js'

const props = withDefaults(
  defineProps<{ code: string; lang?: string }>(),
  { lang: 'plaintext' },
)

const copied = ref(false)
const highlighted = ref(highlight())

function highlight(): string {
  try {
    if (props.lang && hljs.getLanguage(props.lang)) {
      return hljs.highlight(props.code, { language: props.lang }).value
    }
  } catch {
    /* fall through to auto */
  }
  return hljs.highlightAuto(props.code).value
}

async function copy() {
  try {
    await navigator.clipboard.writeText(props.code)
    copied.value = true
    setTimeout(() => (copied.value = false), 1600)
  } catch {
    /* clipboard unavailable */
  }
}
</script>

<template>
  <div class="code-block rounded-lg overflow-hidden my-4" style="border: 1px solid var(--border)">
    <div
      class="flex items-center justify-between px-4 py-2"
      style="background: #0d0f11; border-bottom: 1px solid var(--border)"
    >
      <div class="flex items-center gap-1.5">
        <span class="w-3 h-3 rounded-full" style="background: #ff5f56" />
        <span class="w-3 h-3 rounded-full" style="background: #ffbd2e" />
        <span class="w-3 h-3 rounded-full" style="background: #27c93f" />
        <span class="ml-3 meta-mono">{{ lang }}</span>
      </div>
      <button class="meta-mono inline-flex items-center gap-1 hover:text-[var(--accent)] transition" @click="copy">
        <AppIcon :name="copied ? 'check' : 'copy'" :size="14" />
        {{ copied ? '已复制' : '复制' }}
      </button>
    </div>
    <pre class="m-0 p-4 overflow-x-auto" style="background: #0d0f11"><code class="hljs font-mono text-sm" v-html="highlighted" /></pre>
  </div>
</template>
