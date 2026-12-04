<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import AdminTabs from '@/components/admin/AdminTabs.vue'
import FieldHelp from '@/components/common/FieldHelp.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { getAdminSiteConfig } from '@/api/site-config'
import { uploadImage } from '@/api/upload'
import { trimTextFields } from '@/utils/form-text'
import { useAuthStore } from '@/stores/auth'
import { useSiteConfigStore } from '@/stores/siteConfig'
import { useTitle } from '@/composables/useTitle'
import { useToast } from '@/composables/useToast'
import { useUnsavedChanges } from '@/composables/useUnsavedChanges'

const auth = useAuthStore()
const site = useSiteConfigStore()
const toast = useToast()
const { setTitle } = useTitle()
const route = useRoute()
const router = useRouter()
const activeTab = ref(route.query.tab === 'account' ? 'account' : 'basic')
watch(activeTab, (tab) => {
  if (route.query.tab !== tab) void router.replace({ query: { ...route.query, tab } })
})
watch(() => route.query.tab, (tab) => { activeTab.value = tab === 'account' ? 'account' : 'basic' })
const profile = ref({ author_name: '', author_avatar: '', author_bio: '', author_tags: '' })
const savedProfile = ref({ ...profile.value })
const savingProfile = ref(false)
const uploadingAvatar = ref(false)
const avatarInput = ref<HTMLInputElement | null>(null)
const profileError = ref('')
const profileSavedMessage = ref('')
const username = ref('')
const savedUsername = ref('')
const currentPassword = ref('')
const showPassword = ref(false)
const loading = ref(true)
const saving = ref(false)
const loadError = ref('')
const saveError = ref('')
const savedMessage = ref('')
const errors = reactive({ username: '', password: '' })
const usernameInput = ref<HTMLInputElement | null>(null)
const passwordInput = ref<HTMLInputElement | null>(null)
const displayName = computed(() => site.authorName.trim() || auth.username || '管理员')
const accountDirty = computed(() => auth.isLoggedIn && !loading.value && !loadError.value
  && (username.value !== savedUsername.value || currentPassword.value.length > 0))
const profileDirty = computed(() => auth.isLoggedIn && !loading.value && !loadError.value
  && (Object.keys(profile.value) as (keyof typeof profile.value)[]).some(key => profile.value[key] !== savedProfile.value[key]))
const dirty = computed(() => accountDirty.value || profileDirty.value)
const busy = computed(() => saving.value || savingProfile.value || uploadingAvatar.value)
const tabs = computed(() => [
  { key: 'basic', label: '基本信息', dirty: profileDirty.value },
  { key: 'account', label: '登录账号', dirty: accountDirty.value },
])
const savingWhileLoggedIn = computed(() => busy.value && auth.isLoggedIn)
useUnsavedChanges(dirty, savingWhileLoggedIn)

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const [user, config] = await Promise.all([auth.fetchCurrentUser(), getAdminSiteConfig()])
    username.value = user.username
    savedUsername.value = user.username
    profile.value = {
      author_name: config.author_name || '',
      author_avatar: config.author_avatar || '',
      author_bio: config.author_bio || '',
      author_tags: config.author_tags || '',
    }
    savedProfile.value = { ...profile.value }
  } catch (error) {
    loadError.value = (error as Error).message || '个人信息读取失败，请重试'
  } finally {
    loading.value = false
  }
}

async function saveProfile() {
  if (loading.value || busy.value || loadError.value) return
  savingProfile.value = true
  profileError.value = ''
  profileSavedMessage.value = ''
  const payload = trimTextFields(profile.value, ['author_name', 'author_avatar', 'author_bio', 'author_tags'])
  try {
    // The personal center must never write about_content from a stale configuration snapshot.
    await site.updateConfig(payload)
    profile.value = { ...payload }
    savedProfile.value = { ...payload }
    profileSavedMessage.value = '基本信息已保存'
    toast.success('基本信息已保存')
  } catch (error) {
    profileError.value = (error as Error).message || '基本信息保存失败，请重试'
  } finally {
    savingProfile.value = false
  }
}

async function uploadAvatar(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file || busy.value) return
  uploadingAvatar.value = true
  profileError.value = ''
  try {
    const result = await uploadImage(file)
    profile.value.author_avatar = result.url
    profileSavedMessage.value = ''
    toast.success('头像已上传，保存资料后生效')
  } catch (error) {
    profileError.value = (error as Error).message || '头像上传失败，请重试'
  } finally {
    uploadingAvatar.value = false
  }
}

async function save() {
  if (loading.value || busy.value || loadError.value) return
  username.value = username.value.trim()
  errors.username = /^[A-Za-z0-9_.-]{3,32}$/.test(username.value) ? '' : '请输入 3–32 位字母、数字、下划线、点或短横线'
  errors.password = currentPassword.value ? '' : '请输入当前密码以确认修改'
  saveError.value = ''
  savedMessage.value = ''
  if (errors.username || errors.password) {
    const firstInvalidInput = errors.username ? usernameInput : passwordInput
    firstInvalidInput.value?.focus()
    return
  }
  saving.value = true
  try {
    const user = await auth.changeUsername(username.value, currentPassword.value)
    savedUsername.value = user.username
    username.value = user.username
    currentPassword.value = ''
    showPassword.value = false
    savedMessage.value = `用户名已更新，下次登录请使用 ${user.username}`
    toast.success('用户名已更新')
  } catch (error) {
    saveError.value = (error as Error).message || '保存失败，请重试'
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  setTitle('个人中心')
  void load()
})
onBeforeUnmount(() => { currentPassword.value = '' })
</script>

<template>
  <div class="flex flex-col gap-5">
    <AdminToolbar label="个人中心操作">
      <p class="text-sm" style="color: var(--text-secondary)" role="status">
        {{ loading ? '正在读取个人信息…' : loadError ? '个人信息读取失败' : uploadingAvatar ? '头像上传中…' : dirty ? '有未保存修改' : '所有修改已保存' }}
      </p>
      <template #actions>
        <button type="submit" :form="activeTab === 'basic' ? 'profile-basic-form' : 'profile-account-form'" class="btn btn-primary relative" :disabled="loading || busy || !!loadError" :aria-busy="saving || savingProfile">
          <span :class="{ invisible: saving || savingProfile }">{{ activeTab === 'basic' ? '保存资料' : '保存用户名' }}</span>
          <span v-if="saving || savingProfile" class="absolute inset-0 flex items-center justify-center">保存中…</span>
        </button>
      </template>
    </AdminToolbar>

    <LoadingSpinner v-if="loading" />
    <section v-else-if="loadError" class="card p-5" role="alert">
      <p>{{ loadError }}</p>
      <button type="button" class="btn btn-ghost mt-3" @click="load">重新加载</button>
    </section>
    <AdminTabs v-else v-model="activeTab" label="个人中心分区" id-prefix="profile" :tabs="tabs">
      <template #basic>
        <form id="profile-basic-form" novalidate class="flex flex-col gap-4" @submit.prevent="saveProfile">
          <fieldset :disabled="busy" class="flex flex-col gap-4 min-w-0">
            <div class="flex items-center gap-3">
              <div class="w-14 h-14 shrink-0 rounded-full overflow-hidden flex items-center justify-center font-display text-xl" style="background: var(--bg-tertiary); color: var(--accent)">
                <img v-if="profile.author_avatar.trim()" :src="profile.author_avatar.trim()" alt="博主头像预览" class="w-full h-full object-cover" />
                <span v-else aria-hidden="true">{{ (profile.author_name.trim() || displayName).slice(0, 1).toUpperCase() }}</span>
              </div>
              <p class="text-sm" style="color: var(--text-secondary)">保存后同步到右上角和前台博主资料。</p>
            </div>
            <div class="grid sm:grid-cols-2 gap-4">
              <label class="block"><span class="meta-mono">昵称</span><input v-model="profile.author_name" class="input mt-1" autocomplete="nickname" /></label>
              <div>
                <label for="profile-avatar" class="meta-mono">头像</label>
                <div class="flex items-center gap-2 mt-1">
                  <input id="profile-avatar" v-model="profile.author_avatar" class="input min-w-0 font-mono text-xs" placeholder="图片 URL" />
                  <button type="button" class="btn btn-ghost shrink-0" :aria-busy="uploadingAvatar" @click="avatarInput?.click()">上传</button>
                  <input ref="avatarInput" type="file" accept="image/*" class="hidden" aria-label="上传头像" @change="uploadAvatar" />
                </div>
              </div>
            </div>
            <label class="block"><span class="meta-mono">简介</span><textarea v-model="profile.author_bio" rows="3" class="input mt-1 resize-none" /></label>
            <div>
              <div class="flex items-center gap-1"><label for="profile-tags" class="meta-mono">个人标签</label><FieldHelp label="个人标签" description-id="profile-tags-help" text="用逗号分隔，显示在首页关于卡片。" /></div>
              <input id="profile-tags" v-model="profile.author_tags" class="input mt-1" placeholder="Go, Vue3, 摄影爱好者" aria-describedby="profile-tags-help" />
            </div>
          </fieldset>
          <p v-if="profileError" role="alert" class="text-sm">{{ profileError }}</p>
          <p v-if="profileSavedMessage && !profileDirty" role="status" class="text-sm">{{ profileSavedMessage }}</p>
        </form>
      </template>
      <template #account>
        <form id="profile-account-form" novalidate class="flex flex-col gap-4" @submit.prevent="save">
          <p class="text-sm" style="color: var(--text-secondary)">登录用户名用于后台登录，修改后不影响博主昵称。</p>
          <div class="max-w-lg flex flex-col gap-4">
            <div>
              <label for="profile-username" class="meta-mono block mb-1.5">登录用户名</label>
              <input id="profile-username" ref="usernameInput" v-model="username" class="input" autocomplete="username" :disabled="busy" :aria-invalid="!!errors.username" aria-describedby="profile-username-help profile-username-error" />
              <p id="profile-username-help" class="text-xs mt-1" style="color: var(--text-secondary)">3–32 位字母、数字、下划线、点或短横线。</p>
              <p id="profile-username-error" v-show="errors.username" class="text-sm mt-1" role="alert">{{ errors.username }}</p>
            </div>
            <div>
              <label for="profile-current-password" class="meta-mono block mb-1.5">当前密码</label>
              <div class="flex gap-2">
                <input id="profile-current-password" ref="passwordInput" v-model="currentPassword" :type="showPassword ? 'text' : 'password'" autocomplete="current-password" class="input min-w-0" :disabled="busy" :aria-invalid="!!errors.password" aria-describedby="profile-password-error" />
                <button type="button" class="btn btn-ghost shrink-0" :disabled="busy" :aria-pressed="showPassword" :aria-label="showPassword ? '隐藏密码' : '显示密码'" @click="showPassword = !showPassword">{{ showPassword ? '隐藏' : '显示' }}</button>
              </div>
              <p id="profile-password-error" v-show="errors.password" class="text-sm mt-1" role="alert">{{ errors.password }}</p>
            </div>
            <p v-if="saveError" role="alert" class="text-sm">{{ saveError }}</p>
            <p v-if="savedMessage && !accountDirty" role="status" class="text-sm">{{ savedMessage }}</p>
          </div>
        </form>
      </template>
    </AdminTabs>
  </div>
</template>
