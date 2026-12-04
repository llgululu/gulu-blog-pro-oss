<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import AIModelDialog from '@/components/admin/AIModelDialog.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import FieldHelp from '@/components/common/FieldHelp.vue'
import Pagination from '@/components/common/Pagination.vue'
import { getAIConfig, saveAIConfig } from '@/api/ai'
import { useConfirm } from '@/composables/useConfirm'
import { useToast } from '@/composables/useToast'
import { useUnsavedChanges } from '@/composables/useUnsavedChanges'
import { useTitle } from '@/composables/useTitle'
import type { AIConfig, AIModelConfig } from '@/types/ai'

const form = ref<AIConfig>({ revision: 0, enabled: false, default_model_id: '', models: [] })
const snapshot = ref('')
const loading = ref(true)
const saving = ref(false)
const loadError = ref('')
const saveError = ref('')
const editing = ref<AIModelConfig | null>(null)
const isNew = ref(false)
const editorDirty = ref(false)
const editorBusy = ref(false)
const page = ref(1)
const pageSize = 10
const pageCount = computed(() => Math.max(1, Math.ceil(form.value.models.length / pageSize)))
const visibleModels = computed(() => form.value.models.slice((page.value - 1) * pageSize, page.value * pageSize))
const dirty = computed(() => JSON.stringify(form.value) !== snapshot.value || editorDirty.value)
const pending = computed(() => saving.value || editorBusy.value)
const toast = useToast()
const { confirm } = useConfirm()
const { setTitle } = useTitle()
let alive = true
useUnsavedChanges(dirty, pending)
watch(pageCount, count => { if (page.value > count) page.value = count })

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const data = await getAIConfig()
    if (!alive) return
    form.value = { ...data, models: data.models || [] }
    snapshot.value = JSON.stringify(form.value)
    page.value = 1
  } catch (e) {
    if (alive) loadError.value = (e as Error).message
  } finally { if (alive) loading.value = false }
}

async function reload() {
  if (pending.value) return
  if (dirty.value && !await confirm({ title: '重新读取配置', message: '重新读取会丢弃当前未保存的配置和新输入的密钥。', confirmText: '重新读取' })) return
  await load()
}

function add(preset: boolean) {
  if (pending.value || form.value.models.length >= 30) return
  isNew.value = true
  editing.value = {
    id: crypto.randomUUID(), name: preset ? 'DeepSeek' : '自定义模型', protocol: 'openai-compatible',
    base_url: preset ? 'https://api.deepseek.com' : '', model: preset ? 'deepseek-flash' : '', enabled: true,
  }
}

function edit(model: AIModelConfig) {
  if (pending.value) return
  isNew.value = false
  editing.value = { ...model }
}

function toggleModel(model: AIModelConfig) {
  if (pending.value) return
  if (!model.enabled && !model.api_key?.trim() && !model.has_api_key) {
    toast.warning('请先编辑此模型并填写 API Key，再启用')
    return
  }
  model.enabled = !model.enabled
}

function closeEditor() {
  editing.value = null
  editorDirty.value = false
  editorBusy.value = false
}

function applyModel(model: AIModelConfig) {
  if (isNew.value) {
    form.value.models.push({ ...model })
    page.value = pageCount.value
  } else {
    const index = form.value.models.findIndex(item => item.id === model.id)
    if (index < 0) return
    form.value.models[index] = { ...model }
  }
  saveError.value = ''
  closeEditor()
}

async function remove(model: AIModelConfig) {
  if (pending.value) return
  if (!await confirm({ title: '移除模型配置', message: `移除「${model.name}」后，保存配置时生效。`, confirmText: '移除', danger: true })) return
  form.value.models = form.value.models.filter(item => item.id !== model.id)
  if (form.value.default_model_id === model.id) form.value.default_model_id = ''
}

const validation = computed(() => {
  const def = form.value.models.find(model => model.id === form.value.default_model_id)
  if ((form.value.enabled || form.value.default_model_id) && (!def || !def.enabled || (!def.api_key && !def.has_api_key))) return '请选择已启用且已配置密钥的默认模型'
  for (const model of form.value.models) {
    if (!model.name.trim() || !model.base_url.trim() || !model.model.trim()) return '请编辑模型，补全名称、API 地址和模型标识'
    if (model.enabled && !model.api_key && !model.has_api_key) return `请编辑「${model.name}」填写密钥，或暂时停用此模型`
  }
  return ''
})

async function save() {
  if (pending.value || editing.value || validation.value) return
  saving.value = true
  saveError.value = ''
  try {
    const data = await saveAIConfig({
      ...form.value,
      models: form.value.models.map(model => {
        const input = { ...model }
        if (!input.api_key?.trim()) delete input.api_key
        delete input.clear_api_key
        return input
      }),
    })
    if (!alive) return
    form.value = data
    snapshot.value = JSON.stringify(data)
    toast.success('AI 设置已保存')
  } catch (e) {
    if (alive) saveError.value = (e as Error).message
  } finally { if (alive) saving.value = false }
}

function keyStatus(model: AIModelConfig) {
  if (model.api_key) return '待保存'
  return model.has_api_key ? '已配置' : '未配置'
}

onMounted(() => { setTitle('AI 设置'); void load() })
onBeforeUnmount(() => {
  alive = false
  for (const model of form.value.models) delete model.api_key
  if (editing.value) delete editing.value.api_key
})
</script>

<template>
  <div class="space-y-4">
    <LoadingSpinner v-if="loading" label="读取 AI 设置中" />
    <div v-else-if="loadError" class="card p-6" role="alert"><p>{{ loadError }}</p><button type="button" class="btn btn-ghost mt-3" @click="load">重新读取</button></div>
    <template v-else>
      <AdminToolbar label="AI 设置操作">
        <span class="meta-mono" role="status">{{ dirty ? '有未保存的配置' : '配置已同步' }} · {{ form.models.length }} 个模型</span>
        <template #actions><button type="button" class="btn btn-ghost" :disabled="pending" @click="reload">重新读取</button><button type="button" class="btn btn-primary" :disabled="pending || !dirty || !!validation" @click="save">{{ saving ? '保存中…' : '保存设置' }}</button></template>
      </AdminToolbar>
      <p v-if="saveError" role="alert" class="card p-4 text-sm">{{ saveError }}<span v-if="saveError.includes('更新')">；可先保留输入，再重新读取最新配置。</span></p>
      <section class="card p-5 space-y-4" aria-labelledby="ai-feature-heading">
        <div class="flex flex-wrap items-center justify-between gap-4"><div><h2 id="ai-feature-heading" class="font-display text-lg">AI 创作功能</h2></div><label class="flex items-center gap-2 text-sm shrink-0"><input v-model="form.enabled" type="checkbox" :disabled="pending" class="accent-[var(--accent)]">启用 AI 创作</label></div>
        <label class="block text-sm max-w-xl">默认创作模型<select v-model="form.default_model_id" class="input w-full mt-1" aria-label="默认创作模型" :disabled="pending"><option value="">未指定</option><option v-for="model in form.models" :key="model.id" :value="model.id" :disabled="!model.enabled">{{ model.name }} · {{ model.model }}</option></select></label>
        <p v-if="validation" role="status" class="text-sm">{{ validation }}</p>
      </section>
      <section class="space-y-4" aria-labelledby="ai-model-heading">
        <div class="flex flex-wrap items-center gap-2"><div class="flex items-center gap-1 mr-auto"><h2 id="ai-model-heading" class="font-display text-lg">模型服务</h2><FieldHelp label="模型服务" text="测试连接会发送少量测试文字。正文仅在你发起创作时发送至所选模型服务。AI 配置与密钥不随站点备份导出；恢复备份会保留目标站点的 AI 配置。" /></div><button type="button" class="btn btn-ghost" :disabled="pending || form.models.length >= 30" @click="add(true)">添加 DeepSeek</button><button type="button" class="btn btn-ghost" :disabled="pending || form.models.length >= 30" @click="add(false)">添加自定义模型</button></div>
        <div class="card overflow-x-auto">
          <table class="w-full text-sm min-w-[760px]" aria-label="模型服务列表">
            <thead><tr class="meta-mono text-left" style="background:var(--bg-tertiary)"><th scope="col" class="px-4 py-3 font-normal">配置名称</th><th scope="col" class="px-4 py-3 font-normal">模型标识</th><th scope="col" class="px-4 py-3 font-normal">API 地址</th><th scope="col" class="px-4 py-3 font-normal">状态</th><th scope="col" class="px-4 py-3 font-normal">密钥</th><th scope="col" class="px-4 py-3 font-normal text-right">操作</th></tr></thead>
            <tbody>
              <tr v-if="!form.models.length"><td colspan="6" class="px-6 py-10 text-center" style="color:var(--text-secondary)">还没有模型服务，点击上方按钮添加。</td></tr>
              <tr v-for="model in visibleModels" :key="model.id" class="border-t hover:bg-[var(--bg-tertiary)] transition-colors" style="border-color:var(--border)">
                <td class="px-4 py-3"><div class="flex items-center gap-2"><span class="block max-w-[180px] truncate" :title="model.name">{{ model.name }}</span><span v-if="form.default_model_id === model.id" class="tag-chip shrink-0">默认</span></div></td>
                <td class="px-4 py-3 font-mono"><span class="block max-w-[180px] truncate" :title="model.model">{{ model.model }}</span></td>
                <td class="px-4 py-3 font-mono text-xs" style="color:var(--text-secondary)"><span class="block max-w-[260px] truncate" :title="model.base_url">{{ model.base_url }}</span></td>
                <td class="px-4 py-3 whitespace-nowrap"><span class="tag-chip">{{ model.enabled ? '已启用' : '已停用' }}</span></td>
                <td class="px-4 py-3 whitespace-nowrap" style="color:var(--text-secondary)">{{ keyStatus(model) }}</td>
                <td class="px-4 py-3"><div class="flex justify-end gap-3 whitespace-nowrap"><button type="button" class="meta-mono hover:text-[var(--accent)]" :aria-label="`${model.enabled ? '停用' : '启用'} ${model.name}`" :disabled="pending" @click="toggleModel(model)">{{ model.enabled ? '停用' : '启用' }}</button><button type="button" class="meta-mono hover:text-[var(--accent)]" :aria-label="`编辑 ${model.name}`" :disabled="pending" @click="edit(model)">编辑</button><button type="button" class="meta-mono hover:text-[var(--accent)]" :aria-label="`移除 ${model.name}`" :disabled="pending" @click="remove(model)">移除</button></div></td>
              </tr>
            </tbody>
          </table>
        </div>
        <Pagination :page="page" :page-count="pageCount" @update:page="page = $event" />
      </section>
    </template>
    <AIModelDialog v-if="editing" :key="editing.id" :model="editing" :is-new="isNew" @apply="applyModel" @close="closeEditor" @dirty="editorDirty = $event" @busy="editorBusy = $event" />
  </div>
</template>
