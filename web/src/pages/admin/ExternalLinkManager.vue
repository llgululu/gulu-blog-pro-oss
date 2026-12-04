<script setup lang="ts">
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import { onMounted, ref } from 'vue'
import { getAdminSiteConfig, updateSiteConfig } from '@/api/site-config'
import { useSiteConfigStore } from '@/stores/siteConfig'
import { useTitle } from '@/composables/useTitle'
import { useToast } from '@/composables/useToast'
import { useConfirm } from '@/composables/useConfirm'
import { isSafeExternalURL, parseExternalLinks, resolveExternalLinks } from '@/utils/external-links'
import type { ExternalLink } from '@/types/site-config'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import NavIcon from '@/components/common/NavIcon.vue'
import IconPicker from '@/components/common/IconPicker.vue'
import ModalDialog from '@/components/common/ModalDialog.vue'

const { setTitle } = useTitle()
const site = useSiteConfigStore()
const toast = useToast()
const { confirm } = useConfirm()
const list = ref<ExternalLink[]>([])
const loading = ref(true)
const saving = ref(false)
const loadError = ref('')
const formError = ref('')
const showModal = ref(false)
const iconUploading = ref(false)
const editing = ref<string | null>(null)
const form = ref<ExternalLink>({ id: '', title: '', url: '', icon: 'link' })

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const config = await getAdminSiteConfig()
    list.value = config.external_links !== undefined && config.external_links !== ''
      ? parseExternalLinks(config.external_links) : resolveExternalLinks(config)
  } catch (error) { loadError.value = (error as Error).message } finally { loading.value = false }
}

function openForm(link?: ExternalLink) {
  editing.value = link?.id ?? null
  form.value = link ? { ...link } : { id: crypto.getRandomValues(new Uint32Array(4)).join('-'), title: '', url: '', icon: 'link' }
  formError.value = ''
  showModal.value = true
}

async function persist(next: ExternalLink[]): Promise<boolean> {
  if (saving.value) return false
  saving.value = true
  try {
    const links = parseExternalLinks(next)
    await updateSiteConfig({ external_links: JSON.stringify(links) })
    list.value = links
    await site.fetchConfig()
    return true
  } catch (error) { toast.error((error as Error).message); return false } finally { saving.value = false }
}

async function save() {
  if (saving.value || iconUploading.value) return
  formError.value = ''
  const link = { ...form.value, title: form.value.title.trim(), url: form.value.url.trim(), icon: form.value.icon.trim() }
  if (!link.title) { formError.value = '请输入标题'; return }
  if (!isSafeExternalURL(link.url)) { formError.value = '请输入有效的 http://、https:// 或 mailto: 地址'; return }
  const next = editing.value ? list.value.map(item => item.id === editing.value ? link : item) : [...list.value, link]
  if (await persist(next)) { showModal.value = false; toast.success('外链已保存') }
}

async function remove(link: ExternalLink) {
  if (saving.value) return
  if (!await confirm({ title: '删除外链', message: `确定删除「${link.title}」？首页、关于页和页脚会同步移除。`, danger: true, confirmText: '删除' })) return
  if (await persist(list.value.filter(item => item.id !== link.id))) toast.success('外链已删除')
}

async function move(index: number, direction: number) {
  const target = index + direction
  if (saving.value || target < 0 || target >= list.value.length) return
  const next = [...list.value]
  ;[next[index], next[target]] = [next[target]!, next[index]!]
  if (await persist(next)) toast.success('顺序已更新')
}

onMounted(() => { setTitle('外链管理'); load() })
</script>

<template>
  <div class="flex flex-col gap-5">
    <AdminToolbar label="外链操作">
      <p class="text-sm" style="color:var(--text-secondary)">管理首页作者卡片、关于页和页脚的外链。</p>
      <template #actions><button type="button" class="btn btn-primary" :disabled="loading || saving || !!loadError" @click="openForm()">+ 添加外链</button></template>
    </AdminToolbar>
    <div class="card overflow-hidden">
      <LoadingSpinner v-if="loading" />
      <div v-else-if="loadError" class="p-5" role="alert">
        <p class="text-sm">加载失败：{{ loadError }}</p>
        <button class="btn btn-ghost mt-3" @click="load">重试</button>
      </div>
      <EmptyState v-else-if="!list.length" title="还没有外链" description="添加标题、地址和图标后，会同步显示在前台。" />
      <div v-else class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead><tr style="border-bottom: 1px solid var(--border)">
            <th class="text-left px-4 py-3 meta-mono font-normal">标题</th>
            <th class="text-left px-4 py-3 meta-mono font-normal">地址</th>
            <th class="px-4 py-3 meta-mono font-normal whitespace-nowrap">排序</th>
            <th class="px-4 py-3 meta-mono font-normal text-right">操作</th>
          </tr></thead>
          <tbody><tr v-for="(link, index) in list" :key="link.id" class="hover:bg-[var(--bg-tertiary)] transition-colors">
            <td class="px-4 py-3"><span class="inline-flex items-center gap-2"><NavIcon v-if="link.icon" :icon="link.icon" :size="18" /><span class="max-w-[180px] truncate" :title="link.title">{{ link.title }}</span></span></td>
            <td class="px-4 py-3"><a :href="link.url" target="_blank" rel="noopener noreferrer" class="block max-w-[360px] truncate font-mono text-xs hover:text-[var(--accent)]" :title="link.url">{{ link.url }}</a></td>
            <td class="px-4 py-3 text-center whitespace-nowrap">
              <button class="btn btn-ghost px-2" :disabled="saving || index === 0" :aria-label="`${link.title}上移`" title="上移" @click="move(index, -1)"><AppIcon name="arrow-up" /></button>
              <button class="btn btn-ghost px-2" :disabled="saving || index === list.length - 1" :aria-label="`${link.title}下移`" title="下移" @click="move(index, 1)"><AppIcon name="arrow-down" /></button>
            </td>
            <td class="px-4 py-3 text-right whitespace-nowrap">
              <button class="meta-mono text-xs hover:text-[var(--accent)] mr-3" :disabled="saving" @click="openForm(link)">编辑</button>
              <button class="meta-mono text-xs" style="color: #f87171" :disabled="saving" @click="remove(link)">删除</button>
            </td>
          </tr></tbody>
        </table>
      </div>
    </div>
    <ModalDialog v-model="showModal" :title="editing ? '编辑外链' : '添加外链'" :dismissible="!saving && !iconUploading">
      <form novalidate class="flex flex-col gap-4" @submit.prevent="save">
        <label class="block"><span class="meta-mono">标题</span><input v-model="form.title" class="input mt-1" placeholder="例如 Twitter、GitHub、个人主页" :disabled="saving" autofocus :aria-invalid="!!formError" aria-describedby="external-link-error" /></label>
        <label class="block"><span class="meta-mono">外链地址</span><input v-model="form.url" class="input mt-1 font-mono text-sm" placeholder="https://example.com 或 mailto:hello@example.com" :disabled="saving" :aria-invalid="!!formError" aria-describedby="external-link-error" /></label>
        <div><div class="meta-mono mb-2">图标（可选）</div><IconPicker v-model="form.icon" :disabled="saving" @busy="iconUploading = $event" /></div>
        <div class="flex items-center gap-2 text-sm" style="color: var(--text-secondary)"><span>预览</span><span class="tag-chip inline-flex items-center gap-1.5 min-w-0 max-w-full"><NavIcon v-if="form.icon" :icon="form.icon" :size="14" /><span class="truncate whitespace-nowrap">{{ form.title || '链接标题' }}</span></span></div>
        <p id="external-link-error" class="text-sm" role="alert" style="color: #f87171">{{ formError }}</p>
        <div class="flex justify-end gap-3"><button type="button" class="btn btn-ghost" :disabled="saving || iconUploading" @click="showModal = false">取消</button><button type="submit" class="btn btn-primary" :disabled="saving || iconUploading">{{ saving ? '保存中…' : '保存' }}</button></div>
      </form>
    </ModalDialog>
  </div>
</template>
