<script setup lang="ts">
import { computed, onBeforeUnmount, ref, useId, watch } from 'vue'
import FieldHelp from '@/components/common/FieldHelp.vue'
import ModalDialog from '@/components/common/ModalDialog.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import { testAIModel } from '@/api/ai'
import { useConfirm } from '@/composables/useConfirm'
import type { AIModelConfig } from '@/types/ai'

const props = defineProps<{ model: AIModelConfig; isNew: boolean }>()
const emit = defineEmits<{
  apply: [model: AIModelConfig]
  close: []
  dirty: [value: boolean]
  busy: [value: boolean]
}>()
const draft = ref<AIModelConfig>({ ...props.model, max_output_tokens: props.model.max_output_tokens || 8192 })
const initial = JSON.stringify(draft.value)
const dirty = computed(() => JSON.stringify(draft.value) !== initial)
const testing = ref(false)
const reveal = ref(false)
const error = ref('')
const testResult = ref('')
const keyID = useId(), tokensID = useId()
const { confirm } = useConfirm()
let alive = true

watch(dirty, value => emit('dirty', value), { immediate: true })
watch(testing, value => emit('busy', value))
watch(draft, () => { testResult.value = ''; error.value = '' }, { deep: true })
watch(() => draft.value.api_key, value => { if (!value) reveal.value = false })

function modelInput(): AIModelConfig {
  const input = { ...draft.value, name: draft.value.name.trim(), model: draft.value.model.trim(), base_url: draft.value.base_url.trim() }
  if (!input.api_key?.trim()) delete input.api_key
  else input.api_key = input.api_key.trim()
  delete input.clear_api_key
  return input
}

function validate(requireKey: boolean): string {
  const m = modelInput()
  if (!m.name) return '请填写配置名称'
  if (!m.model) return '请填写模型标识'
  if (!Number.isInteger(m.max_output_tokens) || m.max_output_tokens! < 256 || m.max_output_tokens! > 262144) return '最大输出 tokens 必须是 256 至 262144 的整数'
  try {
    const url = new URL(m.base_url)
    if (!['https:', 'http:'].includes(url.protocol) || url.username || url.password || url.search || url.hash) return '请填写不含凭据和查询参数的 HTTP(S) API 地址'
  } catch { return '请填写有效的 API 基础地址' }
  if (props.model.has_api_key && m.base_url.replace(/\/+$/, '') !== props.model.base_url.trim().replace(/\/+$/, '') && !m.api_key) return '修改 API 地址后请重新填写 API Key，已保存密钥不会自动转发到新地址'
  if ((m.enabled || requireKey) && !m.api_key && !m.has_api_key) return '请填写 API Key'
  return ''
}

function apply() {
  if (testing.value) return
  error.value = validate(false)
  if (!error.value) emit('apply', modelInput())
}

async function close() {
  if (testing.value) return
  if (dirty.value && !await confirm({ title: '放弃模型修改', message: '当前弹窗的修改尚未应用，关闭后将丢弃这些输入。', confirmText: '放弃修改', cancelText: '继续编辑' })) return
  if (alive) emit('close')
}

async function test() {
  if (testing.value) return
  error.value = validate(true)
  if (error.value) return
  testing.value = true
  testResult.value = ''
  try {
    await testAIModel(modelInput())
    if (alive) testResult.value = '连接成功，模型可以返回文字'
  } catch (e) {
    if (alive) error.value = (e as Error).message
  } finally {
    if (alive) testing.value = false
  }
}

onBeforeUnmount(() => {
  alive = false
  delete draft.value.api_key
  emit('dirty', false)
  emit('busy', false)
})
</script>

<template>
  <ModalDialog :model-value="true" :dismissible="!testing" :title="isNew ? '添加模型服务' : '编辑模型服务'" description="应用修改后，点击页面的「保存设置」生效。" @update:model-value="!$event && close()">
    <form novalidate class="space-y-4" :aria-busy="testing" @submit.prevent="apply">
      <fieldset :disabled="testing" class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <label class="text-sm">配置名称<input v-model="draft.name" class="input w-full mt-1" aria-label="配置名称" maxlength="120" autofocus></label>
        <label class="text-sm">模型标识<input v-model="draft.model" class="input w-full mt-1 font-mono" aria-label="模型标识" placeholder="deepseek-flash" maxlength="160"></label>
        <label class="text-sm sm:col-span-2">API 基础地址<input v-model="draft.base_url" class="input w-full mt-1 font-mono" aria-label="API 基础地址" placeholder="https://api.deepseek.com" maxlength="2048"><span class="text-xs block mt-1" style="color:var(--text-secondary)">公网服务须使用 HTTPS；HTTP 仅限服务端显式放行的内网。系统会追加 /chat/completions。</span></label>
        <div class="sm:col-span-2">
          <div class="flex items-center gap-1"><label :for="tokensID" class="text-sm">最大输出 tokens</label><FieldHelp label="最大输出 tokens" text="每次正文生成的输出额度，默认 8192，可填写 256–262144。请按所选模型实际支持的上限设置；tokens 不等于汉字数，思考模型可能共用推理与正文额度。超过模型能力的请求可能被拒绝。" /></div>
          <input :id="tokensID" v-model.number="draft.max_output_tokens" type="number" min="256" max="262144" step="1" class="input w-full mt-1 font-mono" inputmode="numeric">
        </div>
        <div class="sm:col-span-2">
          <label :for="keyID" class="text-sm block">API Key</label>
          <div class="relative mt-1">
            <input :id="keyID" v-model="draft.api_key" :type="reveal ? 'text' : 'password'" aria-label="API Key" class="input w-full min-w-0 pr-11 font-mono" autocomplete="off" autocapitalize="none" autocorrect="off" spellcheck="false" maxlength="4096" :placeholder="draft.has_api_key ? '留空保留现有密钥' : '输入服务商 API Key'">
            <button
              type="button"
              class="absolute right-1 top-1/2 -translate-y-1/2 w-8 h-8 flex items-center justify-center rounded text-[var(--text-secondary)] enabled:hover:text-[var(--accent)] focus-visible:outline focus-visible:outline-2 focus-visible:outline-[var(--accent)] disabled:opacity-40 disabled:cursor-not-allowed"
              :disabled="testing || !draft.api_key"
              :aria-label="reveal ? '隐藏 API Key' : '显示 API Key'"
              :title="!draft.api_key ? '输入 API Key 后可查看' : reveal ? '隐藏 API Key' : '显示 API Key'"
              :aria-controls="keyID"
              :aria-pressed="reveal"
              @mousedown.prevent
              @click="reveal = !reveal"
            ><AppIcon :name="reveal ? 'eye-off' : 'eye'" /></button>
          </div>
        </div>
      </fieldset>
      <div class="flex flex-wrap items-center gap-3"><button type="button" class="btn btn-ghost" :disabled="testing" @click="test">{{ testing ? '正在测试…' : '测试连接' }}</button><span v-if="testResult" class="text-sm" role="status">{{ testResult }}</span></div>
      <p v-if="error" role="alert" class="text-sm break-words">{{ error }}</p>
      <div class="flex flex-wrap justify-end gap-2 border-t pt-4" style="border-color:var(--border)"><button type="button" class="btn btn-ghost" :disabled="testing" @click="close">取消</button><button type="submit" class="btn btn-primary" :disabled="testing">{{ isNew ? '添加到列表' : '应用修改' }}</button></div>
    </form>
  </ModalDialog>
</template>
