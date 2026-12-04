<script setup lang="ts">
import NumberInput from '@/components/common/NumberInput.vue'
import FieldHelp from '@/components/common/FieldHelp.vue'
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getAdminPipeline, createPipeline, updatePipeline, testRunPipeline } from '@/api/pipeline'
import { useTitle } from '@/composables/useTitle'
import { useToast } from '@/composables/useToast'
import type { TestRunResult } from '@/types/pipeline'
import ModalDialog from '@/components/common/ModalDialog.vue'
import { pipelineTriggerGroups as triggerGroups, pipelineEventHelp, pipelineStatusLabel } from '@/utils/pipeline-events'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

const { setTitle } = useTitle()
const toast = useToast()
const route = useRoute()
const router = useRouter()

const isEdit = computed(() => route.name === 'admin-pipeline-edit')
const pipelineId = computed(() => route.params.id as string)

const loading = ref(false)
const saving = ref(false)
const testing = ref(false)
const showTestModal = ref(false)
const testResult = ref<TestRunResult | null>(null)

const form = ref({
  name: '',
  description: '',
  trigger: 'article.create.after',
  code: `// 可用变量: event.name, event.data
// Before hook: 按事件说明修改业务字段，abort("reason") 中止操作
// After hook: event.data 为操作结果
// 数据访问: blog.getArticle(id), blog.getColumn(id), blog.getSiteConfig()
// HTTP: blog.httpGet(url), blog.httpPost(url, body)
var data = event.data;
console.log('Event: ' + event.name);
`,
  enabled: true,
  timeout: 10,
})

const testInput = ref('{\n  "title": "测试文章",\n  "content": "测试内容"\n}')

const eventHelp = computed(() => pipelineEventHelp(form.value.trigger))
const mockInput = ref(JSON.stringify({
  articles: { '000000000000000000000001': { id: '000000000000000000000001', title: '测试文章', status: 'published' } },
  columns: { '000000000000000000000002': { id: '000000000000000000000002', name: '测试专栏', summary: '独立摘要', article_ids: [], status: 'draft' } },
  site_config: { site_name: '测试站点' },
  http: { 'POST https://example.com/notify': { status_code: 200, body: 'ok' } },
}, null, 2))
const testInputError = ref('')
const mockInputError = ref('')
let testVersion = 0
onBeforeUnmount(() => { testVersion++ })

function parseTestObject(value: string): Record<string, unknown> {
  const parsed: unknown = JSON.parse(value.trim() || '{}')
  if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) throw new Error('请输入 JSON 对象，例如 {}')
  return parsed as Record<string, unknown>
}

async function loadPipeline() {
  if (!isEdit.value) return
  loading.value = true
  try {
    const p = await getAdminPipeline(pipelineId.value)
    form.value = {
      name: p.name,
      description: p.description,
      trigger: p.trigger,
      code: p.code,
      enabled: p.enabled,
      timeout: p.timeout,
    }
  } catch (e) {
    toast.error((e as Error).message)
    router.push('/admin/pipelines')
  } finally {
    loading.value = false
  }
}

async function save() {
  if (saving.value) return
  if (!form.value.name.trim()) return toast.warning('请输入名称')
  if (!form.value.code.trim()) return toast.warning('请输入代码')

  saving.value = true
  try {
    if (isEdit.value) {
      await updatePipeline(pipelineId.value, form.value)
      toast.success('已保存')
    } else {
      await createPipeline(form.value)
      toast.success('已创建')
      router.push('/admin/pipelines')
    }
  } catch (e) {
    toast.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

async function runTest() {
  if (testing.value) return
  testInputError.value = ''; mockInputError.value = ''; testResult.value = null
  let testData: Record<string, unknown>, mockData: Record<string, unknown>
  try { testData = parseTestObject(testInput.value) } catch {
    testInputError.value = '测试数据必须是有效的 JSON 对象'; document.getElementById('pipeline-test-data')?.focus(); return
  }
  try { mockData = parseTestObject(mockInput.value) } catch {
    mockInputError.value = '模拟数据必须是有效的 JSON 对象'; document.getElementById('pipeline-mock-data')?.focus(); return
  }
  const version = ++testVersion
  testing.value = true
  try {
    const result = await testRunPipeline({
      code: form.value.code, trigger: form.value.trigger, timeout: form.value.timeout,
      test_data: testData, mock_data: mockData,
    })
    if (version === testVersion) testResult.value = result
  } catch (e) {
    if (version === testVersion) testResult.value = {
      status: 'error', output_data: null, error: (e as Error).message, duration: 0, console_log: '',
    }
  } finally {
    if (version === testVersion) testing.value = false
  }
}

function handleTab(e: KeyboardEvent) {
  const target = e.target as HTMLTextAreaElement
  if (e.key === 'Tab' && !e.shiftKey && !e.isComposing && !e.ctrlKey && !e.metaKey && !e.altKey) {
    e.preventDefault()
    const start = target.selectionStart
    const end = target.selectionEnd
    form.value.code = form.value.code.substring(0, start) + '  ' + form.value.code.substring(end)
    requestAnimationFrame(() => {
      target.selectionStart = target.selectionEnd = start + 2
    })
  }
}

onMounted(() => {
  setTitle(isEdit.value ? '编辑流水线' : '新建流水线')
  loadPipeline()
})
</script>

<template>
  <div class="flex flex-col gap-5">
    <AdminToolbar label="流水线编辑操作">
      <span class="meta-mono">{{ form.enabled ? '已启用' : '已停用' }} · 超时 {{ form.timeout }} 秒</span>
      <template #actions>
        <button type="button" class="btn btn-ghost" @click="router.push('/admin/pipelines')">返回列表</button>
        <button type="button" class="btn btn-ghost" :disabled="loading" @click="showTestModal = true">试运行</button>
        <button type="button" class="btn btn-primary" :disabled="saving || loading" @click="save">{{ saving ? '保存中...' : '保存' }}</button>
      </template>
    </AdminToolbar>

    <LoadingSpinner v-if="loading" />

    <div v-else class="flex flex-col gap-5">
      <!-- Basic info -->
      <div class="card p-5 flex flex-col gap-4">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label for="pipeline-name" class="meta-mono mb-1 text-sm block">名称 *</label>
            <input id="pipeline-name" v-model="form.name" class="input" placeholder="流水线名称" />
          </div>
          <div>
            <div class="flex items-center gap-1 mb-1"><label for="pipeline-trigger" class="meta-mono text-sm">触发事件 *</label><FieldHelp label="触发事件" description-id="pipeline-event-help" :text="eventHelp" /></div>
            <select id="pipeline-trigger" aria-describedby="pipeline-event-help" v-model="form.trigger" class="input">
              <optgroup v-for="group in triggerGroups" :key="group.label" :label="group.label">
                <option v-for="opt in group.options" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
              </optgroup>
            </select>
          </div>
        </div>
        <div>
          <label for="pipeline-description" class="meta-mono mb-1 text-sm block">描述</label>
          <input id="pipeline-description" v-model="form.description" class="input" placeholder="可选描述" />
        </div>
        <div class="flex gap-4">
          <div>
            <label for="pipeline-timeout" class="meta-mono mb-1 text-sm block">超时 (秒)</label>
            <NumberInput id="pipeline-timeout" v-model.number="form.timeout" label="超时（秒）" min="1" max="60" class="w-24" />
          </div>
          <div class="flex items-end gap-2">
            <label class="flex items-center gap-2 cursor-pointer">
              <input v-model="form.enabled" type="checkbox" class="w-4 h-4" />
              <span class="text-sm">启用</span>
            </label>
          </div>
        </div>
      </div>

      <!-- Code editor -->
      <div class="card p-5">
        <div class="flex items-center gap-1 mb-2"><label for="pipeline-code" class="meta-mono text-sm">JavaScript 代码</label><FieldHelp label="JavaScript 代码" description-id="pipeline-code-help" text="可用变量：event.name、event.data、console.log()、abort()、blog.getArticle()、blog.getColumn()、blog.getCategory()、blog.getTag()、blog.getComment()、blog.getSiteConfig()、blog.httpGet()、blog.httpPost()。站点配置仅提供公开字段；HTTP 响应最多 1 MiB。" /></div>
        <div class="relative">
          <textarea
            id="pipeline-code"
            aria-describedby="pipeline-code-help"
            v-model="form.code"
            class="input font-mono text-sm w-full"
            style="min-height: 300px; resize: none; line-height: 1.6; tab-size: 2"
            spellcheck="false"
            @keydown="handleTab"
          />
        </div>
      </div>
    </div>

    <!-- Test run modal -->
    <ModalDialog v-model="showTestModal" title="试运行" size="lg">
            <div class="mb-4">
              <label for="pipeline-test-data" class="meta-mono mb-1 text-sm block">测试数据 (JSON)</label>
              <textarea id="pipeline-test-data" v-model="testInput" class="input font-mono text-sm w-full" style="min-height: 120px; resize: none" spellcheck="false" :disabled="testing" :aria-invalid="!!testInputError" :aria-describedby="testInputError ? 'pipeline-test-error' : undefined" />
              <p v-if="testInputError" id="pipeline-test-error" role="alert" class="text-sm mt-1" style="color: #f87171">{{ testInputError }}</p>
            </div>
            <div class="mb-4">
              <div class="flex items-center gap-1 mb-1"><label for="pipeline-mock-data" class="meta-mono text-sm">模拟数据 (JSON)</label><FieldHelp label="模拟数据" description-id="pipeline-mock-help" text="试运行只读取这里的模拟数据，不访问真实数据或发送 HTTP 请求。articles、columns、categories、tags、comments 按 ID 提供对象；site_config 提供公开配置；http 按方法和完整 URL 提供响应，例如 POST https://example.com/notify。缺失记录返回 null，缺失 HTTP 模拟返回 error。使用表单设置的超时时间。" /></div>
              <textarea id="pipeline-mock-data" v-model="mockInput" class="input font-mono text-sm w-full" style="min-height: 180px; resize: none" spellcheck="false" :disabled="testing" :aria-invalid="!!mockInputError" :aria-describedby="mockInputError ? 'pipeline-mock-help pipeline-mock-error' : 'pipeline-mock-help'" />
              <p v-if="mockInputError" id="pipeline-mock-error" role="alert" class="text-sm mt-1" style="color: #f87171">{{ mockInputError }}</p>
            </div>
            <button type="button" class="btn btn-primary w-full mb-4" :disabled="testing" @click="runTest">
              {{ testing ? '运行中...' : '运行' }}
            </button>

            <div v-if="testResult" aria-live="polite" class="flex flex-col gap-3">
              <div class="flex items-center gap-2">
                <span
                  class="inline-block px-2 py-0.5 rounded text-xs font-mono"
                  :style="{
                    background: testResult.status === 'success' ? '#22c55e22' : '#f8717122',
                    color: testResult.status === 'success' ? '#22c55e' : '#f87171',
                  }"
                >
                  {{ pipelineStatusLabel(testResult.status) }}
                </span>
                <span class="text-xs" style="color: var(--text-secondary)">{{ testResult.duration }}ms</span>
              </div>

              <div v-if="testResult.error">
                <div class="meta-mono mb-1 text-sm" style="color: #f87171">错误</div>
                <pre class="p-3 rounded text-sm overflow-auto" style="background: var(--bg-tertiary); color: #f87171; max-height: 200px">{{ testResult.error }}</pre>
              </div>

              <div v-if="testResult.console_log">
                <div class="meta-mono mb-1 text-sm">Console 输出</div>
                <pre class="p-3 rounded text-sm overflow-auto" style="background: var(--bg-tertiary); max-height: 200px">{{ testResult.console_log }}</pre>
              </div>

              <div v-if="testResult.output_data">
                <div class="meta-mono mb-1 text-sm">输出数据</div>
                <pre class="p-3 rounded text-sm overflow-auto" style="background: var(--bg-tertiary); max-height: 200px">{{ JSON.stringify(testResult.output_data, null, 2) }}</pre>
              </div>
            </div>

      <template #actions><button type="button" class="btn btn-ghost" @click="showTestModal = false">关闭</button></template>
    </ModalDialog>
  </div>
</template>
