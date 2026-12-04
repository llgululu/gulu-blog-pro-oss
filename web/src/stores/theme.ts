import { defineStore } from 'pinia'

export type ThemeMode = 'light' | 'dark' | 'system'

const STORAGE_KEY = 'blog-theme'

function systemPrefersDark(): boolean {
  return window.matchMedia('(prefers-color-scheme: dark)').matches
}

function resolveIsDark(mode: ThemeMode): boolean {
  return mode === 'dark' || (mode === 'system' && systemPrefersDark())
}

function applyDomTheme(isDark: boolean) {
  document.documentElement.classList.toggle('dark', isDark)
}

export const useThemeStore = defineStore('theme', {
  state: () => ({
    theme: 'system' as ThemeMode,
    isDark: false,
  }),

  actions: {
    /** Read persisted preference, apply to <html>, and start watching system changes. */
    initTheme() {
      const saved = (localStorage.getItem(STORAGE_KEY) as ThemeMode | null) ?? 'system'
      this.theme = saved
      this.isDark = resolveIsDark(saved)
      applyDomTheme(this.isDark)

      // react to OS-level theme changes while in `system` mode
      const mql = window.matchMedia('(prefers-color-scheme: dark)')
      mql.addEventListener('change', (e) => {
        if (this.theme === 'system') {
          this.isDark = e.matches
          applyDomTheme(this.isDark)
        }
      })
    },

    setTheme(mode: ThemeMode) {
      this.theme = mode
      this.isDark = resolveIsDark(mode)
      localStorage.setItem(STORAGE_KEY, mode)
      applyDomTheme(this.isDark)
    },

    /** Cycle: light -> dark -> system -> light */
    toggleTheme() {
      const next: ThemeMode =
        this.theme === 'light' ? 'dark' : this.theme === 'dark' ? 'system' : 'light'
      this.setTheme(next)
    },
  },
})
