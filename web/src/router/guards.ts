import type { Router } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { hasCustomizationRun } from '@/utils/customization-runtime'
import { hasAnalyticsRun } from '@/utils/analytics'

export function setupGuards(router: Router) {
  router.beforeEach((to, from) => {
    const auth = useAuthStore()

    // A new document prevents third-party frontend globals from entering admin.
    const enteringAdmin = to.path === '/admin' || to.path.startsWith('/admin/')
    const changingLayout = to.matched[0] !== from.matched[0]
    if ((hasCustomizationRun() || hasAnalyticsRun()) && (enteringAdmin || changingLayout)) {
      window.location.assign(router.resolve(to).href)
      return false
    }

    // admin routes (except login) require authentication
    if (to.path.startsWith('/admin') && to.path !== '/admin/login') {
      if (!auth.isLoggedIn) {
        return { path: '/admin/login', query: { redirect: to.fullPath } }
      }
    }

    // already-authenticated users skip the login page
    if (to.path === '/admin/login' && auth.isLoggedIn) {
      return { path: '/admin' }
    }

    return true
  })
}
