export interface SocialLinks {
  github?: string
  email?: string
  twitter?: string
  [key: string]: string | undefined
}

export interface ExternalLink {
  id: string
  title: string
  url: string
  icon: string
}

/** Public site config (GET /api/site-config). */
export interface SiteConfig {
  /** JSON string containing the customization configuration. */
  customization?: string
  site_name: string
  site_description: string
  site_keywords: string
  site_url: string
  logo: string
  favicon: string
  author_name: string
  author_avatar: string
  author_bio: string
  author_tags?: string
  about_content: string
  social_links: SocialLinks | string
  external_links?: ExternalLink[] | string
  footer_text: string
  icp_number?: string
  icp_link?: string
  psb_number?: string
  psb_link?: string
}

/** Full admin config — superset of public config. */
export interface AdminSiteConfig extends SiteConfig {
  admin_email: string
  comment_review: boolean
  upload_max_size: number | string
  upload_video_max_size?: number | string
  upload_allowed_types: string[] | string
  updated_at: string
}

export type SiteConfigInput = Partial<Omit<AdminSiteConfig, 'updated_at'>>
