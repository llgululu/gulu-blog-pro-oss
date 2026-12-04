import { defineStore } from 'pinia'
import { resolveExternalLinks } from '@/utils/external-links'
import {
  getSiteConfig,
  getAdminSiteConfig,
  updateSiteConfig,
} from '@/api/site-config'
import type {
  AdminSiteConfig,
  SiteConfig,
  SiteConfigInput,
  SocialLinks,
} from '@/types/site-config'

export const useSiteConfigStore = defineStore('siteConfig', {
  state: () => ({
    loaded: false,
    config: null as SiteConfig | null,
    adminConfig: null as AdminSiteConfig | null,
  }),

  getters: {
    siteName: (state): string => state.config?.site_name ?? 'Gulu Blog',
    siteDescription: (state): string => state.config?.site_description ?? '',
    footerText: (state): string =>
      state.config?.footer_text ?? `© ${new Date().getFullYear()} Gulu Blog`,
    socialLinks: (state): SocialLinks => {
      const raw = state.config?.social_links
      if (typeof raw !== 'string') return raw ?? {}
      try {
        const value = JSON.parse(raw)
        return value && typeof value === 'object' && !Array.isArray(value) ? value : {}
      } catch { return {} }
    },
    externalLinks: (state) => resolveExternalLinks(state.config),
    authorName: (state): string => state.config?.author_name ?? '',
    authorAvatar: (state): string => state.config?.author_avatar?.trim() ?? '',
    authorBio: (state): string => state.config?.author_bio ?? '',
    authorTags: (state): string[] => {
      const raw = (state.config as Record<string, unknown> | null)?.author_tags
      return typeof raw === 'string'
        ? raw.split(/[,，]/).map((t) => t.trim()).filter(Boolean)
        : []
    },
    aboutContent: (state): string => state.config?.about_content ?? '',
    icpNumber: (state): string => (state.config as Record<string, unknown> | null)?.icp_number as string ?? '',
    icpLink: (state): string => (state.config as Record<string, unknown> | null)?.icp_link as string ?? '',
    psbNumber: (state): string => state.config?.psb_number ?? '',
    psbLink: (state): string => state.config?.psb_link ?? '',
    icpVisible: (state): boolean => {
      const v = (state.config as Record<string, unknown> | null)?.icp_visible
      return v === 'true' || v === true
    },
    commentEnabled: (state): boolean => {
      const v = (state.config as Record<string, unknown> | null)?.comment_enabled
      return v === 'true' || v === true // default false
    },
  },

  actions: {
    async fetchConfig() {
      try {
        const raw = await getSiteConfig()
        this.config = raw
        this.loaded = true
      } catch {
        /* site config is non-critical at boot; fall back to defaults */
      }
    },

    async fetchAdminConfig() {
      this.adminConfig = await getAdminSiteConfig()
      return this.adminConfig
    },

    async updateConfig(data: SiteConfigInput) {
      await updateSiteConfig(data)
      // Reflect confirmed saves immediately, including the admin's blogger identity.
      if (this.config) Object.assign(this.config, data)
      if (this.adminConfig) Object.assign(this.adminConfig, data)
      // A failed follow-up read must not turn an acknowledged save into a failure.
      // Public configuration is fetched when the app boots; only fill a missing view.
      if (!this.config) await this.fetchConfig()
    },
  },
})
