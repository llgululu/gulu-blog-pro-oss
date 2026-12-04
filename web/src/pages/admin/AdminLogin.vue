<script setup lang="ts">
import AppIcon from '@/components/common/AppIcon.vue'
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useToast } from '@/composables/useToast'
import { useTitle } from '@/composables/useTitle'
import { useNoindex } from '@/composables/useSeo'
import ParticleBackground from '@/components/common/ParticleBackground.vue'

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const toast = useToast()
const { setTitle } = useTitle()
useNoindex()

const username = ref('')
const password = ref('')
const loading = ref(false)

async function submit() {
  if (loading.value) return
  username.value = username.value.trim()
  password.value = password.value.trim()
  if (!username.value || !password.value) {
    toast.warning('请输入用户名和密码')
    return
  }
  loading.value = true
  try {
    await auth.login({ username: username.value, password: password.value })
    toast.success('登录成功')
    const redirect = (route.query.redirect as string) || '/admin'
    router.replace(redirect)
  } catch (e) {
    toast.error((e as Error).message || '登录失败')
  } finally {
    loading.value = false
  }
}

onMounted(() => setTitle('登录'))
</script>

<template>
  <div class="min-h-screen flex items-center justify-center relative overflow-hidden px-4" style="background: var(--bg-primary)">
    <ParticleBackground :density="50" />
    <div class="aurora aurora-1" style="width: 400px; height: 400px; top: -10%; right: 5%" />
    <div class="aurora aurora-2" style="width: 360px; height: 360px; bottom: -10%; left: 5%" />

    <div class="relative w-full max-w-sm">
      <div class="text-center mb-8">
        <span
          class="inline-flex w-12 h-12 rounded-lg items-center justify-center font-display font-bold text-2xl mb-4"
          style="background: var(--display-grad); color: var(--on-accent)"
        >
          G
        </span>
        <h1 class="font-display text-2xl">控制台登录</h1>
        <p class="meta-mono mt-2">Gulu Blog Admin</p>
      </div>

      <form class="glass rounded-lg p-6 flex flex-col gap-4" @submit.prevent="submit">
        <div>
          <label class="meta-mono block mb-1.5">用户名</label>
          <input v-model="username" class="input" autocomplete="username" placeholder="请输入用户名" />
        </div>
        <div>
          <label class="meta-mono block mb-1.5">密码</label>
          <input v-model="password" type="password" class="input" autocomplete="current-password" placeholder="请输入密码" />
        </div>
        <button type="submit" class="btn btn-primary w-full mt-2" :disabled="loading">
          {{ loading ? '登录中…' : '登 录' }}
        </button>
      </form>

      <RouterLink to="/" class="flex items-center justify-center gap-1 meta-mono mt-6 hover:text-[var(--accent)]"><AppIcon name="arrow-left" />返回前台</RouterLink>
    </div>
  </div>
</template>
