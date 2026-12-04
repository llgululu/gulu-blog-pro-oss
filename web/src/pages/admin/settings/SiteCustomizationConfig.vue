<script setup lang="ts">
import FieldHelp from '@/components/common/FieldHelp.vue'
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, shallowRef, type Component } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import AppIcon from '@/components/common/AppIcon.vue'
import { getAdminSiteConfig, updateSiteConfig } from '@/api/site-config'
import { useSiteConfigStore } from '@/stores/siteConfig'
import { useConfirm } from '@/composables/useConfirm'
import { useToast } from '@/composables/useToast'
import { useTitle } from '@/composables/useTitle'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import type { CustomizationLanguage } from '@/types/customization'
import {
  codeByteLength, CUSTOMIZATION_MAX_BYTES, customizationRecoveryUrl,
  decodeCustomization, defaultCustomization, encodeCustomization,
} from '@/utils/customization-config'

const toast = useToast()
const { confirm } = useConfirm()
const { setTitle } = useTitle()
const site = useSiteConfigStore()
const loading = ref(true)
const saving = ref(false)
const loadError = ref('')
const saveError = ref('')
const parseError = ref('')
const rawConfig = ref('')
const repairing = ref(false)
const editorLoading = ref(true)
const editorError = ref('')
const CodeEditor = shallowRef<Component | null>(null)
const form = ref(defaultCustomization())
const savedSnapshot = ref(JSON.stringify(form.value))
const activeLanguage = ref<CustomizationLanguage>('html')
const tabButtons: HTMLButtonElement[] = []
const editorRefs: Partial<Record<CustomizationLanguage, { focus: () => void }>> = {}
let alive = true

const tabs: { key: CustomizationLanguage; label: string; description: string }[] = [
  { key: 'html', label: 'HTML', description: '在每个前台页面的布局底部插入内容，可加入挂件容器和外部脚本。' },
  { key: 'css', label: 'CSS', description: '添加全站前台样式。直接填写 CSS，无需包裹 style 标签。' },
  { key: 'js', label: 'JavaScript', description: '前台页面挂载后运行一次。直接填写 JavaScript，无需包裹 script 标签。' },
]
const activeTab = computed(() => tabs.find((tab) => tab.key === activeLanguage.value)!)
const dirty = computed(() => !loading.value && !loadError.value && !parseError.value
  && JSON.stringify(form.value) !== savedSnapshot.value)
const showHelp = ref(false)
const blocked = computed(() => loading.value || saving.value || !!loadError.value || !!parseError.value)
const sizes = computed(() => ({
  html: codeByteLength(form.value.html),
  css: codeByteLength(form.value.css),
  js: codeByteLength(form.value.js),
}))
const errors = computed(() => Object.fromEntries(tabs.map(({ key }) => [key,
  sizes.value[key] > CUSTOMIZATION_MAX_BYTES ? `${key.toUpperCase()} 超过 128 KiB，请缩短代码` : '',
])) as Record<CustomizationLanguage, string>)
const recoveryUrl = customizationRecoveryUrl()

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const config = await getAdminSiteConfig()
    if (!alive) return
    rawConfig.value = config.customization ?? ''
    repairing.value = false
    const result = decodeCustomization(config.customization)
    form.value = result.config
    parseError.value = result.error ?? ''
    savedSnapshot.value = result.error ? '__invalid_config__' : JSON.stringify(form.value)
    saveError.value = ''
  } catch (error) {
    if (alive) loadError.value = (error as Error).message || '配置加载失败，请重试'
  } finally {
    if (alive) loading.value = false
  }
}

async function loadEditor() {
  editorLoading.value = true
  editorError.value = ''
  try {
    const module = await import('@/components/admin/CodeEditor.vue')
    if (alive) CodeEditor.value = module.default
  } catch {
    if (alive) editorError.value = '代码编辑器加载失败，请检查网络后重试。已输入的内容会保留。'
  } finally {
    if (alive) editorLoading.value = false
  }
}

async function repairConfig() {
  if (!await confirm({
    title: '重新配置定制化',
    message: '当前配置无法解析。重新配置会从关闭状态和空代码开始，只有保存后才会替换原配置。',
    confirmText: '开始重新配置',
  })) return
  form.value = { ...defaultCustomization(), enabled: false }
  repairing.value = true
  parseError.value = ''
}

async function reset() {
  if (!dirty.value || blocked.value) return
  if (!await confirm({
    title: '重置未保存的修改',
    message: '将放弃当前编辑内容，恢复为最近一次保存的配置。',
    confirmText: '放弃修改并重置',
  })) return
  const result = decodeCustomization(rawConfig.value)
  repairing.value = false
  form.value = result.config
  parseError.value = result.error ?? ''
  toast.info('已恢复为已保存的配置')
}

async function save() {
  if (blocked.value) return
  saveError.value = ''
  const invalid = tabs.find(({ key }) => errors.value[key])
  if (invalid) {
    activeLanguage.value = invalid.key
    saveError.value = errors.value[invalid.key]
    await nextTick()
    editorRefs[invalid.key]?.focus()
    return
  }
  const submitted = { ...form.value }
  saving.value = true
  try {
    // The switch is owned by site settings; code saves preserve its latest value.
    const latest = decodeCustomization((await getAdminSiteConfig()).customization)
    if (!alive) return
    if (latest.error && !repairing.value) {
      throw new Error('定制化配置无法读取，请重新加载后修复')
    }
    submitted.enabled = latest.error ? false : latest.config.enabled
    await updateSiteConfig({ customization: encodeCustomization(submitted) })
    if (!alive) return
    form.value.enabled = submitted.enabled
    repairing.value = false
    savedSnapshot.value = JSON.stringify(submitted)
    rawConfig.value = encodeCustomization(submitted)
    if (site.adminConfig) site.adminConfig.customization = rawConfig.value
    toast.success('定制化配置已保存，刷新前台页面后生效')
    void site.fetchConfig()
  } catch (error) {
    if (!alive) return
    saveError.value = (error as Error).message || '保存失败，请重试'
    toast.error(saveError.value)
  } finally {
    if (alive) saving.value = false
  }
}

async function copy(text: string) {
  try {
    await navigator.clipboard.writeText(text)
    toast.success('已复制')
  } catch {
    toast.error('复制失败，请选中文字手动复制')
  }
}

function moveTab(event: KeyboardEvent, index: number) {
  let target = index
  if (event.key === 'ArrowRight') target = (index + 1) % tabs.length
  else if (event.key === 'ArrowLeft') target = (index + tabs.length - 1) % tabs.length
  else if (event.key === 'Home') target = 0
  else if (event.key === 'End') target = tabs.length - 1
  else return
  event.preventDefault()
  activeLanguage.value = tabs[target].key
  tabButtons[target]?.focus()
}

function setEditorRef(language: CustomizationLanguage, el: unknown) {
  if (el) editorRefs[language] = el as { focus: () => void }
}

function onShortcut(event: KeyboardEvent) {
  if (!event.isComposing && (event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 's') {
    event.preventDefault()
    void save()
  }
}

function beforeUnload(event: BeforeUnloadEvent) {
  if (!dirty.value) return
  event.preventDefault()
  event.returnValue = ''
}

onBeforeRouteLeave(async () => {
  if (saving.value) {
    toast.info('正在保存，请稍候')
    return false
  }
  if (!dirty.value) return true
  return confirm({
    title: '修改尚未保存', message: '离开后将丢失本次修改，是否继续？',
    confirmText: '放弃修改并离开', cancelText: '继续编辑',
  })
})

onMounted(() => {
  setTitle('定制化')
  void load()
  void loadEditor()
  window.addEventListener('beforeunload', beforeUnload)
})
onBeforeUnmount(() => {
  alive = false
  window.removeEventListener('beforeunload', beforeUnload)
})
</script>

<template>
  <div class="customization-page flex flex-col gap-5" @keydown="onShortcut">
    <AdminToolbar label="定制化编辑操作">
      <p class="text-sm" style="color:var(--text-secondary)">通过 HTML、CSS 和 JavaScript 打造自己的博客。</p>
      <template #actions>
        <button type="button" class="btn btn-ghost" :disabled="!dirty || blocked" @click="reset">重置</button>
        <button type="button" class="btn btn-ghost" @click="showHelp = true">帮助</button>
        <button type="button" class="btn btn-primary save-button" :disabled="blocked || !!editorError || editorLoading" :aria-busy="saving" @click="save">{{ saving ? '保存中…' : '保存配置' }}</button>
      </template>
    </AdminToolbar>

    <LoadingSpinner v-if="loading" label="加载定制化配置" />
    <section v-else-if="loadError" class="card p-5" role="alert">
      <p>{{ loadError }}</p>
      <button type="button" class="btn btn-ghost mt-3" @click="load">重新加载</button>
    </section>
    <template v-else>
      <section v-if="parseError" class="card p-5 flex flex-col gap-3" role="alert">
        <p class="font-medium">已有定制化配置无法读取</p>
        <p class="text-sm" style="color: var(--text-secondary)">{{ parseError }}。前台已跳过这份配置。</p>
        <details>
          <summary class="cursor-pointer text-sm">查看原始配置</summary>
          <pre class="example-code mt-2">{{ rawConfig }}</pre>
        </details>
        <button type="button" class="btn btn-ghost self-start" @click="repairConfig">重新配置</button>
      </section>

      <section class="card p-5 min-w-0 flex flex-col flex-1 min-h-0">
        <div class="flex flex-wrap items-center gap-1 mb-4">
          <div role="tablist" aria-label="定制代码类型" class="flex gap-1">
            <button v-for="(tab, index) in tabs" :id="`customization-${tab.key}-tab`" :key="tab.key"
              :ref="(el) => { tabButtons[index] = el as HTMLButtonElement }" type="button" role="tab"
              :aria-selected="activeLanguage === tab.key" :aria-controls="`customization-${tab.key}-panel`"
              :tabindex="activeLanguage === tab.key ? 0 : -1" class="language-tab"
              :class="{ 'language-tab-active': activeLanguage === tab.key }"
              @click="activeLanguage = tab.key" @keydown="moveTab($event, index)">
              {{ tab.label }}<span v-if="errors[tab.key]" class="inline-flex items-center ml-1"><AppIcon name="warning" :size="14" /><span class="sr-only">代码超过大小限制</span></span>
            </button>
          </div>
          <FieldHelp :label="`${activeTab.label} 代码`" :text="`${activeTab.description} 支持语法高亮、代码补全、查找替换和撤销重做。`" />
        </div>

        <div v-if="editorLoading" class="editor-placeholder flex-1" aria-busy="true"><LoadingSpinner label="加载代码编辑器" /></div>
        <div v-else-if="editorError" class="editor-placeholder p-5" role="alert">
          <p>{{ editorError }}</p>
          <button type="button" class="btn btn-ghost mt-3" @click="loadEditor">重新加载编辑器</button>
        </div>
        <template v-else-if="CodeEditor">
          <div v-for="tab in tabs" v-show="activeLanguage === tab.key" :id="`customization-${tab.key}-panel`"
            :key="tab.key" role="tabpanel" :aria-labelledby="`customization-${tab.key}-tab`"
            class="flex flex-col flex-1 min-h-0">
            <component :is="CodeEditor" :ref="(el: unknown) => setEditorRef(tab.key, el)" class="flex-1 min-h-0"
              v-model="form[tab.key]" :language="tab.key" :label="`自定义 ${tab.label} 代码`"
              :disabled="blocked" :error="errors[tab.key]" />
            <div :id="`customization-${tab.key}-help`" class="flex flex-wrap justify-between gap-2 mt-3 text-xs shrink-0"
              style="color: var(--text-secondary)">
              <span v-if="errors[tab.key]" role="alert">{{ errors[tab.key] }}</span>
              <span class="font-mono ml-auto">{{ (sizes[tab.key] / 1024).toFixed(1) }} / 128 KiB</span>
            </div>
          </div>
        </template>
        <p v-if="saveError" class="mt-4 text-sm font-medium shrink-0" role="alert">{{ saveError }}</p>
      </section>
    </template>

    <div v-if="showHelp" class="modal-overlay" @click.self="showHelp = false">
      <div class="modal-surface help-dialog p-6 flex flex-col gap-3 text-sm" role="dialog" aria-modal="true" aria-label="定制化帮助">
        <h2 class="font-display text-lg">运行与恢复</h2>
        <p style="color: var(--text-secondary)">
          全局脚本只初始化一次。需要随页面切换操作 DOM 时，使用 window.guluCustomization.onRouteChange；
          需要释放挂件、监听器或计时器时，使用 onCleanup。外部 async 和 module 脚本请通过加载回调初始化。
        </p>
        <p style="color: var(--text-secondary)">
          保存后刷新前台查看效果；若定制代码影响页面访问，可用以下链接跳过定制，再到站点设置关闭“启用定制化”并保存。
        </p>
        <div class="flex flex-wrap items-center gap-3">
          <a :href="recoveryUrl" target="_blank" rel="noopener noreferrer" class="recovery-link font-mono break-all">{{ recoveryUrl }}</a>
          <button type="button" class="btn btn-ghost" @click="copy(recoveryUrl)">复制恢复链接</button>
        </div>
        <button type="button" class="btn btn-ghost self-end" @click="showHelp = false">关闭</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* 113px = 后台顶栏 h-16(64) + 边框(1) + main 内边距 p-6 上下(48) */
.customization-page {
  min-width: 0;
  height: calc(100vh - 113px);
  height: calc(100dvh - 113px);
}
.save-button { min-width: 104px; }
.language-tab {
  padding: 9px 12px; border-radius: var(--radius-sm); font-size: 13px;
  color: var(--text-secondary); cursor: pointer; transition: background var(--transition-fast);
}
.language-tab:hover { background: var(--bg-tertiary); color: var(--text-primary); }
.language-tab-active { background: var(--accent); color: var(--on-accent); }
.language-tab-active:hover { background: var(--accent-hover); color: var(--on-accent); }
.language-tab:focus-visible, .recovery-link:focus-visible {
  outline: 2px solid var(--accent); outline-offset: 3px;
}
.editor-placeholder { display: flex; align-items: center; justify-content: center; min-height: 240px; border: 1px solid var(--border); border-radius: var(--radius-md); }
.help-dialog { width: min(560px, 100%); }
.example-code {
  max-height: 280px; overflow: auto; padding: 14px; border-radius: var(--radius-sm);
  background: var(--bg-primary); color: var(--text-primary); font-size: 12px; line-height: 1.8;
  white-space: pre-wrap; overflow-wrap: anywhere; font-family: var(--font-mono);
}
.recovery-link { color: var(--accent); text-decoration: underline; text-underline-offset: 3px; }
.recovery-link:hover { color: var(--accent-hover); }
</style>
