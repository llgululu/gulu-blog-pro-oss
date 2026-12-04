<script setup lang="ts">
import BaseInput from '@/components/common/BaseInput.vue'
import FieldHelp from '@/components/common/FieldHelp.vue'
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import AdminTabs from '@/components/admin/AdminTabs.vue'
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useSiteConfigStore } from '@/stores/siteConfig'
import { decodeCustomization, defaultCustomization, encodeCustomization } from '@/utils/customization-config'
import { getAdminSiteConfig, updateSiteConfig } from '@/api/site-config'
import { uploadImage } from '@/api/upload'
import { useTitle } from '@/composables/useTitle'
import { useToast } from '@/composables/useToast'
import { useUnsavedChanges } from '@/composables/useUnsavedChanges'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

const { setTitle } = useTitle()
const toast = useToast()
const route = useRoute()
const router = useRouter()
const site = useSiteConfigStore()

const loading = ref(true)
const saving = ref(false)
const loadError = ref('')
const customizationError = ref('')
const savedCustomizationEnabled = ref(defaultCustomization().enabled)

// Tab keys double as the `?tab=` deep-link value and the per-group dirty field map.
const TABS = [
  { key: 'basic', label: '基本信息', fields: ['site_name', 'site_url', 'site_description', 'site_keywords', 'logo', 'favicon', 'footer_text'] },
  { key: 'comments', label: '评论', fields: ['comment_enabled', 'comment_review'] },
  { key: 'customization', label: '定制化', fields: ['customization_enabled'] },
  { key: 'analytics', label: '第三方统计', fields: ['baidu_tongji_enabled', 'baidu_tongji_token', 'baidu_push_token'] },
  { key: 'donations', label: '赞赏', fields: ['donate_visible'] },
  { key: 'icp', label: '备案信息', fields: ['icp_visible', 'icp_number', 'icp_link', 'psb_number', 'psb_link'] },
] as const

const initialTab = typeof route.query.tab === 'string' && TABS.some((t) => t.key === route.query.tab) ? route.query.tab : TABS[0].key
const activeTab = ref(initialTab)
watch(activeTab, (key) => {
  if (route.query.tab !== key) void router.replace({ query: { ...route.query, tab: key } })
})

const form = ref({
  // 基本信息
  site_name: '',
  site_url: '',
  site_description: '',
  site_keywords: '',
  logo: '',
  favicon: '',
  footer_text: '',
  // 评论
  comment_enabled: true,
  comment_review: true,
  // 定制化总开关；代码仍由定制化页面维护
  customization_enabled: defaultCustomization().enabled,
  // 统计
  baidu_tongji_enabled: false,
  baidu_tongji_token: '',
  baidu_push_token: '',
  // 备案
  icp_visible: false,
  // 赞赏
  donate_visible: false,
  icp_number: '',
  icp_link: '',
  psb_number: '',
  psb_link: '',
})
const savedForm = ref({ ...form.value })

const dirtyFields = computed(() => !loading.value && !loadError.value
  && TABS.some(({ fields }) => fields.some((field) => form.value[field] !== savedForm.value[field])))
useUnsavedChanges(dirtyFields)
const tabItems = computed(() => TABS.map(({ key, label, fields }) => ({
  key,
  label,
  dirty: !loading.value && !loadError.value && fields.some((field) => form.value[field] !== savedForm.value[field]),
})))
const dirtyTabCount = computed(() => tabItems.value.filter((tab) => tab.dirty).length)
const saveStatus = computed(() => {
  if (loading.value) return '正在加载配置…'
  if (loadError.value) return '配置读取失败，请重试'
  return dirtyTabCount.value > 0 ? `${dirtyTabCount.value} 个分区有未保存修改` : '所有修改已保存'
})

function parseBool(v: unknown): boolean {
  return v === 'true' || v === true
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const c = await getAdminSiteConfig() as unknown as Record<string, unknown>
    const customization = decodeCustomization(c.customization)
    customizationError.value = customization.error ?? ''
    savedCustomizationEnabled.value = customization.config.enabled
    form.value = {
      site_name: (c.site_name as string) || '',
      site_url: (c.site_url as string) || '',
      site_description: (c.site_description as string) || '',
      site_keywords: (c.site_keywords as string) || '',
      logo: (c.logo as string) || '',
      favicon: (c.favicon as string) || '',
      footer_text: (c.footer_text as string) || '',
      comment_enabled: parseBool(c.comment_enabled),
      comment_review: parseBool(c.comment_review),
      customization_enabled: customization.config.enabled,
      baidu_tongji_enabled: parseBool(c.baidu_tongji_enabled),
      baidu_tongji_token: (c.baidu_tongji_token as string) || '',
      baidu_push_token: (c.baidu_push_token as string) || '',
      icp_visible: parseBool(c.icp_visible),
      donate_visible: parseBool(c.donate_visible),
      icp_number: (c.icp_number as string) || '',
      icp_link: (c.icp_link as string) || '',
      psb_number: (c.psb_number as string) || '',
      psb_link: (c.psb_link as string) || '',
    }
    savedForm.value = { ...form.value }
  } catch (e) {
    loadError.value = (e as Error).message || '站点配置加载失败，请重试'
    toast.error(loadError.value)
  } finally {
    loading.value = false
  }
}

async function uploadTo(field: 'logo' | 'favicon', e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  try {
    const res = await uploadImage(file)
    form.value[field] = res.url
    toast.success('上传成功')
  } catch (err) {
    toast.error((err as Error).message)
  }
}

async function save() {
  if (saving.value || loading.value || loadError.value) return
  saving.value = true
  try {
    const f = { ...form.value }
    const payload: Record<string, string> = {
      site_name: f.site_name,
      site_url: f.site_url,
      site_description: f.site_description,
      site_keywords: f.site_keywords,
      logo: f.logo,
      favicon: f.favicon,
      footer_text: f.footer_text,
      comment_enabled: String(f.comment_enabled),
      comment_review: String(f.comment_review),
      baidu_tongji_enabled: String(f.baidu_tongji_enabled),
      baidu_tongji_token: f.baidu_tongji_token,
      baidu_push_token: f.baidu_push_token,
      icp_visible: String(f.icp_visible),
      donate_visible: String(f.donate_visible),
      icp_number: f.icp_number,
      icp_link: f.icp_link,
      psb_number: f.psb_number,
      psb_link: f.psb_link,
    }
    if (f.customization_enabled !== savedCustomizationEnabled.value) {
      // Read the latest code before changing the switch so settings cannot erase editor changes.
      const latest = await getAdminSiteConfig()
      const customization = decodeCustomization(latest.customization)
      if (customization.error) {
        customizationError.value = customization.error
        form.value.customization_enabled = savedCustomizationEnabled.value
        throw new Error('定制化配置无法读取，请前往定制化页面修复后再修改开关')
      }
      payload.customization = encodeCustomization({ ...customization.config, enabled: f.customization_enabled })
    }
    await updateSiteConfig(payload)
    savedCustomizationEnabled.value = f.customization_enabled
    savedForm.value = { ...form.value }
    if (site.adminConfig) Object.assign(site.adminConfig, payload)
    void site.fetchConfig()
    toast.success(payload.customization ? '配置已保存，刷新前台页面后定制化开关生效' : '配置已保存')
  } catch (e) {
    toast.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  setTitle('站点设置')
  load()
})
</script>

<template>
  <div class="flex flex-col gap-5">
    <AdminToolbar label="配置操作">
      <p class="text-sm flex items-center gap-2" style="color: var(--text-secondary)" aria-live="polite">
        <span v-if="dirtyTabCount > 0" class="status-dot" aria-hidden="true"></span>{{ saveStatus }}
      </p>
      <template #actions><button class="btn btn-primary" :disabled="saving || loading || !!loadError" @click="save">{{ saving ? '保存中…' : '保存配置' }}</button></template>
    </AdminToolbar>

    <LoadingSpinner v-if="loading" />
    <section v-else-if="loadError" class="card p-5" role="alert">
      <p>{{ loadError }}</p>
      <button type="button" class="btn btn-ghost mt-3" @click="load">重新加载</button>
    </section>
    <AdminTabs v-else v-model="activeTab" label="站点设置分区" id-prefix="site" :tabs="tabItems">
      <template #basic>
        <div class="grid sm:grid-cols-2 gap-4">
          <label class="block"><span class="meta-mono">站点名称</span><BaseInput v-model="form.site_name" class="mt-1" /></label>
          <label class="block"><span class="meta-mono">站点 URL</span><BaseInput v-model="form.site_url" class="mt-1 font-mono" /></label>
        </div>
        <label class="block"><span class="meta-mono">站点描述</span><textarea v-model="form.site_description" rows="2" class="input mt-1 resize-y" /></label>
        <div><div class="flex items-center gap-1"><label for="site-keywords" class="meta-mono">SEO 关键词</label><FieldHelp label="SEO 关键词" description-id="site-keywords-help" text="多个关键词用逗号分隔。" /></div><BaseInput id="site-keywords" v-model="form.site_keywords" class="mt-1" aria-describedby="site-keywords-help" /></div>
        <div class="grid sm:grid-cols-2 gap-4">
          <div>
            <span class="meta-mono">Logo</span>
            <div class="flex items-center gap-2 mt-1">
              <img v-if="form.logo" :src="form.logo" class="w-9 h-9 rounded object-cover" alt="logo" />
              <BaseInput v-model="form.logo" class="font-mono text-xs" placeholder="URL" />
              <label class="btn btn-ghost text-sm cursor-pointer">上传<input type="file" accept="image/*" class="hidden" @change="(e) => uploadTo('logo', e)" /></label>
            </div>
          </div>
          <div>
            <span class="meta-mono">Favicon</span>
            <div class="flex items-center gap-2 mt-1">
              <BaseInput v-model="form.favicon" class="font-mono text-xs" placeholder="URL" />
              <label class="btn btn-ghost text-sm cursor-pointer">上传<input type="file" accept="image/*" class="hidden" @change="(e) => uploadTo('favicon', e)" /></label>
            </div>
          </div>
        </div>
        <label class="block"><span class="meta-mono">页脚文本</span><BaseInput v-model="form.footer_text" class="mt-1" /></label>
      </template>

      <template #comments>
        <div class="grid sm:grid-cols-2 gap-3">
          <label class="flex items-center gap-3">
            <input v-model="form.comment_enabled" type="checkbox" class="accent-[var(--accent)]" />
            <span class="meta-mono">允许评论</span>
          </label>
          <label class="flex items-center gap-3">
            <input v-model="form.comment_review" type="checkbox" class="accent-[var(--accent)]" />
            <span class="meta-mono">评论审核</span>
          </label>
        </div>
      </template>

      <template #customization>
        <div class="flex items-center gap-1">
          <label class="flex items-center gap-3">
            <input v-model="form.customization_enabled" type="checkbox" class="accent-[var(--accent)]" :disabled="saving || !!customizationError" aria-describedby="customization-switch-help" />
            <span class="meta-mono">启用定制化</span>
          </label>
          <FieldHelp label="启用定制化" description-id="customization-switch-help" text="控制前台自定义 HTML、CSS 和 JavaScript。关闭后保留代码，保存配置并刷新前台页面后生效。" />
        </div>
        <p v-if="customizationError" class="text-sm" role="alert">
          定制化配置无法读取，请前往定制化页面修复。其他站点设置仍可保存。
        </p>
      </template>

      <template #analytics>
        <div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:gap-6">
          <div class="flex items-center gap-1 sm:pt-6">
            <label class="flex items-center gap-3"><input v-model="form.baidu_tongji_enabled" type="checkbox" class="accent-[var(--accent)]" aria-describedby="baidu-stat-help" /><span class="meta-mono">启用百度统计</span></label>
            <FieldHelp label="百度统计" description-id="baidu-stat-help" text="统计脚本保存后刷新前台生效。" />
          </div>
          <label class="block flex-1">
            <span class="meta-mono">统计 Token</span>
            <BaseInput v-model="form.baidu_tongji_token" class="mt-1 font-mono text-xs" placeholder="hm.js? 后面的 token 值" />
          </label>
        </div>
        <div>
          <div class="flex items-center gap-1"><label for="baidu-push-token" class="meta-mono">百度推送 Token</label><FieldHelp label="百度推送 Token" description-id="baidu-push-help" text="可选。配置后，文章发布时会自动推送 URL 到百度收录。填写百度站长平台「普通收录-API推送」的准入密钥。" /></div>
          <BaseInput id="baidu-push-token" v-model="form.baidu_push_token" class="mt-1 font-mono text-xs" placeholder="填写准入密钥" aria-describedby="baidu-push-help" />
        </div>
      </template>

      <template #donations>
        <div class="flex items-center gap-1">
          <label class="flex items-center gap-3"><input v-model="form.donate_visible" type="checkbox" class="accent-[var(--accent)]" aria-describedby="donation-display-help" /><span class="meta-mono">在关于页显示捐赠鸣谢</span></label>
          <FieldHelp label="捐赠鸣谢" description-id="donation-display-help" text="捐赠记录在「捐赠管理」中维护，开启后按金额排序展示在关于页底部。" />
        </div>
      </template>

      <template #icp>
        <label class="flex items-center gap-3">
          <input v-model="form.icp_visible" type="checkbox" class="accent-[var(--accent)]" />
          <span class="meta-mono">显示备案信息</span>
        </label>
        <div class="grid sm:grid-cols-2 gap-4">
          <label class="block"><span class="meta-mono">ICP 备案号</span><BaseInput v-model="form.icp_number" class="mt-1 font-mono text-sm" placeholder="京ICP备XXXXXXXX号" /></label>
          <label class="block"><span class="meta-mono">ICP 备案查询链接</span><BaseInput v-model="form.icp_link" class="mt-1 font-mono text-xs" placeholder="https://beian.miit.gov.cn/" /></label>
          <label class="block"><span class="meta-mono">公安备案号</span><BaseInput v-model="form.psb_number" class="mt-1 font-mono text-sm" placeholder="京公网安备XXXXXXXXXXXXXX号" /></label>
          <label class="block"><span class="meta-mono">公安备案查询链接</span><BaseInput v-model="form.psb_link" class="mt-1 font-mono text-xs" placeholder="填写公安备案查询链接" /></label>
        </div>
      </template>
    </AdminTabs>
  </div>
</template>

<style scoped>
.status-dot { width: 8px; height: 8px; border-radius: 9999px; background: var(--accent); }
</style>
