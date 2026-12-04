import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import { setAuthLostHandler } from '@/utils/request'
import { useThemeStore } from '@/stores/theme'
import { useAuthStore } from '@/stores/auth'
import { useSiteConfigStore } from '@/stores/siteConfig'
import { vLazyImg } from '@/directives/vLazyImg'
import { vReveal } from '@/directives/vReveal'

import './styles/global.css'
import './styles/effects.css'
import './styles/markdown.css'

const app = createApp(App)
const pinia = createPinia()

app.use(pinia)

// global directives
app.directive('lazy-img', vLazyImg)
app.directive('reveal', vReveal)

// boot stores (theme + auth) before mount
const theme = useThemeStore()
theme.initTheme()

const auth = useAuthStore()
auth.hydrate()

// when refresh ultimately fails, clear auth and bounce to login
setAuthLostHandler(() => {
  auth.clear()
  const current = router.currentRoute.value
  // already on the login page: replacing it would stack redirect=login-page onto itself
  if (current.path.startsWith('/admin') && current.path !== '/admin/login') {
    router.replace({ path: '/admin/login', query: { redirect: current.fullPath } })
  }
})

app.use(router)

// non-blocking: load public site config
useSiteConfigStore().fetchConfig()

app.mount('#app')
