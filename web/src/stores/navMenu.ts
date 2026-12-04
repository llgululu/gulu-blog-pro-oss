import { defineStore } from 'pinia'
import { getNavMenus } from '@/api/nav-menu'
import type { NavMenuTreeItem } from '@/types/nav-menu'

export const useNavMenuStore = defineStore('navMenu', {
  state: () => ({
    loaded: false,
    menus: [] as NavMenuTreeItem[],
  }),

  actions: {
    async fetchMenus() {
      if (this.loaded) return
      try {
        this.menus = await getNavMenus()
        this.loaded = true
      } catch {
        /* nav menus are non-critical; fallback to empty */
      }
    },

    invalidate() {
      this.loaded = false
      this.menus = []
    },
  },
})
