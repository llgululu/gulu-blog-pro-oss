import { defineStore } from 'pinia'
import { changeUsernameApi, getCurrentUserApi, loginApi, logoutApi, refreshApi } from '@/api/auth'
import type { AuthUser, LoginCredentials } from '@/types/auth'

/**
 * Auth state. The actual credentials live in HttpOnly cookies managed by the
 * backend — we only mirror the logged-in user profile here (persisted to
 * localStorage so the router guard knows the state across reloads).
 */
export const useAuthStore = defineStore('auth', {
  state: () => ({
    isLoggedIn: false,
    username: null as string | null,
    nickname: null as string | null,
    avatar: null as string | null,
  }),

  actions: {
    hydrate() {
      const raw = localStorage.getItem('blog-auth')
      if (raw) {
        try {
          const u = JSON.parse(raw) as AuthUser
          this.setUser(u)
        } catch {
          /* ignore corrupt state */
        }
      }
    },

    setUser(user: AuthUser) {
      this.isLoggedIn = true
      this.username = user.username
      this.nickname = user.nickname
      this.avatar = user.avatar
      localStorage.setItem('blog-auth', JSON.stringify(user))
    },

    clear() {
      this.isLoggedIn = false
      this.username = null
      this.nickname = null
      this.avatar = null
      localStorage.removeItem('blog-auth')
    },

    async login(credentials: LoginCredentials) {
      const user = await loginApi(credentials)
      this.setUser(user)
    },

    async logout() {
      await logoutApi()
      this.clear()
    },

    async fetchCurrentUser() {
      const user = await getCurrentUserApi()
      // A late profile response must not restore state after logout.
      if (this.isLoggedIn) this.setUser(user)
      return user
    },

    async changeUsername(username: string, currentPassword: string) {
      const user = await changeUsernameApi(username, currentPassword)
      if (this.isLoggedIn) this.setUser(user)
      return user
    },

    async refreshToken() {
      await refreshApi()
    },

    /** Probe the session by attempting a token refresh; clears state on failure. */
    async checkAuth() {
      try {
        await refreshApi()
        this.hydrate()
        // refresh succeeded but no cached profile → still considered logged in
        if (!this.isLoggedIn && localStorage.getItem('blog-auth')) {
          this.isLoggedIn = true
        }
      } catch {
        this.clear()
      }
    },
  },
})
