import { http } from '@/utils/request'
import { trimTextFields } from '@/utils/form-text'
import type { AdminSiteConfig, SiteConfig, SiteConfigInput } from '@/types/site-config'

// ---- public ---------------------------------------------------------------
export function getSiteConfig() {
  return http.get<SiteConfig>('/site-config')
}

// ---- admin ----------------------------------------------------------------
export function getAdminSiteConfig() {
  return http.get<AdminSiteConfig>('/admin/site-config')
}

export function updateSiteConfig(data: SiteConfigInput) {
  return http.put<null>('/admin/site-config', trimTextFields(data, [
    'site_name', 'site_url', 'site_description', 'site_keywords', 'logo', 'favicon',
    'author_name', 'author_avatar', 'author_bio', 'author_tags', 'footer_text',
    'admin_email', 'icp_number', 'icp_link', 'psb_number', 'psb_link',
  ]))
}

