<script setup lang="ts">
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import { computed, nextTick, onMounted, onUnmounted, ref } from 'vue'
import { http } from '@/utils/request'
import { useTitle } from '@/composables/useTitle'

interface LogEntry {
  seq: number
  time: string
  level: 'debug' | 'info' | 'warn' | 'error' | string
  message: string
  fields?: string
}

const { setTitle } = useTitle()
const entries = ref<LogEntry[]>([])
const lastSeq = ref(0)
const latestSeq = ref(0)
const paused = ref(false)
const levelFilter = ref<'all' | 'info' | 'warn' | 'error'>('all')
const autoScroll = ref(true)
const feedEl = ref<HTMLElement | null>(null)
const loading = ref(true)
let timer: number | undefined

const levelRank: Record<string, number> = { debug: 0, info: 1, warn: 2, error: 3 }
const filterRank = computed(() => levelFilter.value === 'all' ? 0 : levelRank[levelFilter.value] ?? 1)
const visible = computed(() => entries.value.filter((e) => (levelRank[e.level] ?? 1) >= filterRank.value))
const counts = computed(() => {
  const c = { info: 0, warn: 0, error: 0 }
  for (const e of entries.value) {
    if (e.level in c) c[e.level as keyof typeof c]++
  }
  return c
})

async function poll() {
  try {
    const data = await http.get<{ entries: LogEntry[]; latest: number }>('/admin/logs/system', {
      params: { after: lastSeq.value, limit: 200 },
    })
    if (data.entries.length) {
      entries.value.push(...data.entries)
      if (entries.value.length > 1000) entries.value = entries.value.slice(-1000)
      lastSeq.value = data.entries[data.entries.length - 1].seq
    }
    latestSeq.value = data.latest
    if (autoScroll.value) await nextTick(() => scrollToBottom())
  } catch {
    /* 轮询失败静默，下一轮重试 */
  } finally {
    loading.value = false
  }
}

function scrollToBottom() {
  feedEl.value?.scrollTo({ top: feedEl.value.scrollHeight })
}

function togglePause() {
  paused.value = !paused.value
  if (!paused.value) void poll()
}

function clearView() {
  entries.value = []
}

function onScroll() {
  const el = feedEl.value
  if (!el) return
  autoScroll.value = el.scrollHeight - el.scrollTop - el.clientHeight < 40
}

function levelClass(level: string): string {
  return `log-level log-level-${level}`
}

onMounted(() => {
  setTitle('系统日志')
  void poll()
  timer = window.setInterval(() => {
    if (!paused.value) void poll()
  }, 5000)
})
onUnmounted(() => window.clearInterval(timer))
</script>

<template>
  <div class="flex flex-col gap-5 syslog-page">
    <AdminToolbar label="日志流控制">
      <p class="text-sm" style="color:var(--text-secondary)">每 5 秒刷新 · 最新序号 #{{ latestSeq }}</p>
      <template #actions>
        <div class="level-chips" role="group" aria-label="级别过滤">
          <button v-for="lv in (['all', 'info', 'warn', 'error'] as const)" :key="lv" type="button"
            class="chip" :class="{ 'chip-active': levelFilter === lv }" @click="levelFilter = lv">
            {{ lv === 'all' ? '全部' : lv.toUpperCase() }}
            <span v-if="lv !== 'all'" class="chip-count">{{ counts[lv] }}</span>
          </button>
        </div>
        <button type="button" class="btn btn-ghost text-sm" @click="togglePause"><AppIcon :name="paused ? 'play' : 'pause'" />{{ paused ? '继续' : '暂停' }}</button>
        <button type="button" class="btn btn-ghost text-sm" @click="clearView">清屏</button>
      </template>
    </AdminToolbar>

    <div class="terminal" role="log" aria-label="系统日志输出">
      <div class="terminal-header">
        <span class="dot dot-red" /><span class="dot dot-yellow" /><span class="dot dot-green" />
        <span class="terminal-title meta-mono">gulu-blog — system.log</span>
        <span class="terminal-status meta-mono" :class="{ 'terminal-paused': paused }">
          {{ paused ? 'PAUSED' : 'LIVE' }}
        </span>
      </div>
      <div ref="feedEl" class="terminal-body" @scroll="onScroll">
        <div v-if="loading" class="terminal-empty">连接日志流…</div>
        <div v-else-if="!visible.length" class="terminal-empty">
          {{ entries.length ? '当前过滤条件下没有日志' : '等待日志流入…' }}
          <span class="cursor" aria-hidden="true">▊</span>
        </div>
        <div v-for="entry in visible" :key="entry.seq" class="terminal-line">
          <span class="log-time">{{ entry.time }}</span>
          <span :class="levelClass(entry.level)">{{ entry.level.toUpperCase() }}</span>
          <span class="log-message">{{ entry.message }}</span>
          <span v-if="entry.fields" class="log-fields">{{ entry.fields }}</span>
        </div>
        <div v-if="visible.length" class="terminal-line terminal-cursor-line">
          <span class="cursor" aria-hidden="true">▊</span>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.syslog-page { min-width: 0; }

/* ---------- 终端外壳 ---------- */
.terminal {
  display: flex; flex-direction: column; min-height: 0; flex: 1;
  border-radius: var(--radius-md); overflow: hidden;
  border: 1px solid rgba(255, 255, 255, 0.09);
  background: #0b0e14;
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.35);
}
.terminal-header {
  display: flex; align-items: center; gap: 7px; padding: 10px 14px;
  background: #12161f; border-bottom: 1px solid rgba(255, 255, 255, 0.07);
}
.dot { width: 11px; height: 11px; border-radius: 50%; }
.dot-red { background: #ff5f57; } .dot-yellow { background: #febc2e; } .dot-green { background: #28c840; }
.terminal-title { margin-left: 8px; font-size: 12px; color: #7d8590; }
.terminal-status { margin-left: auto; font-size: 11px; color: #28c840; letter-spacing: 1px; }
.terminal-paused { color: #febc2e; }

.terminal-body {
  flex: 1; min-height: 320px; max-height: calc(100dvh - 260px); overflow-y: auto;
  padding: 14px 16px; font-family: var(--font-mono); font-size: 12.5px; line-height: 1.75;
}
.terminal-body::-webkit-scrollbar { width: 8px; }
.terminal-body::-webkit-scrollbar-thumb { background: #2a3040; border-radius: 4px; }
.terminal-body::-webkit-scrollbar-track { background: transparent; }

.terminal-line {
  display: flex; flex-wrap: wrap; align-items: baseline; gap: 8px;
  padding: 1px 0; animation: line-in 0.25s ease;
}
@keyframes line-in { from { opacity: 0; transform: translateY(2px); } to { opacity: 1; transform: none; } }

.log-time { color: #58606a; flex-shrink: 0; }
.log-level {
  flex-shrink: 0; width: 52px; text-align: center; font-size: 10.5px; font-weight: 700;
  padding: 0 4px; border-radius: 3px; letter-spacing: 0.5px;
}
.log-level-info { color: #58a6ff; background: rgba(88, 166, 255, 0.12); }
.log-level-warn { color: #e3b341; background: rgba(227, 179, 65, 0.14); }
.log-level-error { color: #f85149; background: rgba(248, 81, 73, 0.15); }
.log-level-debug { color: #7d8590; background: rgba(125, 133, 144, 0.12); }
.log-message { color: #c9d1d9; word-break: break-all; }
.log-fields { color: #6e7681; font-size: 11.5px; word-break: break-all; }

.terminal-empty { color: #58606a; padding: 8px 0; }
.terminal-cursor-line { padding-top: 2px; }
.cursor { color: #28c840; animation: blink 1.1s step-end infinite; }
@keyframes blink { 50% { opacity: 0; } }

/* ---------- 级别过滤 chips ---------- */
.level-chips { display: flex; gap: 4px; }
.chip {
  display: inline-flex; align-items: center; gap: 5px;
  padding: 5px 10px; border-radius: 999px; font-size: 12px; cursor: pointer;
  color: var(--text-secondary); background: var(--bg-tertiary);
  border: 1px solid transparent; transition: all var(--transition-fast);
}
.chip:hover { color: var(--text-primary); }
.chip-active { color: var(--on-accent); background: var(--accent); }
.chip-count { font-size: 10.5px; opacity: 0.75; font-family: var(--font-mono); }
</style>
