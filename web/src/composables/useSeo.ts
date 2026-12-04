import { onMounted, onUnmounted, watchEffect } from 'vue'
import { useRoute } from 'vue-router'
import { useSiteConfigStore } from '@/stores/siteConfig'

type MaybeFn<T> = T | (() => T)

export interface SeoOptions {
  /** Page title (site name is appended automatically). */
  title?: MaybeFn<string | undefined>
  /** Meta description. Falls back to the site description. */
  description?: MaybeFn<string | undefined>
  /** Comma-separated keywords. Falls back to site keywords. */
  keywords?: MaybeFn<string | undefined>
  /** Absolute or relative image URL for OG/Twitter cards. */
  image?: MaybeFn<string | undefined>
  /** og:type — 'website' (default) or 'article'. */
  type?: MaybeFn<'website' | 'article'>
  /** Exclude from indexing (admin, 404, search, etc.). */
  noindex?: MaybeFn<boolean>
  /** ISO published / modified timestamps (article type). */
  publishedTime?: MaybeFn<string | undefined>
  modifiedTime?: MaybeFn<string | undefined>
  /** JSON-LD structured data object(s). */
  jsonLd?: () => object | object[] | null | undefined
}

function resolve<T>(v: MaybeFn<T> | undefined): T | undefined {
  return typeof v === 'function' ? (v as () => T)() : v
}

/** Upsert <meta name=".."> or <meta property=".."> by content; remove if empty. */
function setMeta(attr: 'name' | 'property', key: string, content: string | undefined) {
  const selector = `meta[${attr}="${key}"]`
  let el = document.head.querySelector<HTMLMetaElement>(selector)
  if (!content) {
    el?.remove()
    return
  }
  if (!el) {
    el = document.createElement('meta')
    el.setAttribute(attr, key)
    document.head.appendChild(el)
  }
  el.setAttribute('content', content)
}

function setLink(rel: string, href: string | undefined) {
  let el = document.head.querySelector<HTMLLinkElement>(`link[rel="${rel}"]`)
  if (!href) {
    el?.remove()
    return
  }
  if (!el) {
    el = document.createElement('link')
    el.setAttribute('rel', rel)
    document.head.appendChild(el)
  }
  el.setAttribute('href', href)
}

const LD_ID = 'ld-route'
function setJsonLd(data: object | object[] | null | undefined) {
  let el = document.getElementById(LD_ID) as HTMLScriptElement | null
  if (!data) {
    el?.remove()
    return
  }
  if (!el) {
    el = document.createElement('script')
    el.id = LD_ID
    el.type = 'application/ld+json'
    document.head.appendChild(el)
  }
  el.textContent = JSON.stringify(data)
}

/**
 * Reactive SEO head manager. Sets title, description, canonical, Open Graph,
 * Twitter card, robots and JSON-LD for the current route. Re-runs whenever its
 * reactive inputs (or the site config) change.
 */
export function useSeo(options: SeoOptions) {
  const route = useRoute()
  const site = useSiteConfigStore()

  watchEffect(() => {
    const siteName = site.siteName
    const title = resolve(options.title)
    const description = resolve(options.description) || site.siteDescription
    const keywords = resolve(options.keywords) || site.config?.site_keywords
    const type = resolve(options.type) || 'website'
    const noindex = resolve(options.noindex) || false
    const baseUrl = (site.config?.site_url || '').replace(/\/$/, '')
    const url = baseUrl ? baseUrl + route.path : route.path
    const image =
      resolve(options.image) || site.config?.logo || (baseUrl ? baseUrl + '/apple-touch-icon.png' : '/apple-touch-icon.png')

    // title
    document.title = title ? `${title} · ${siteName}` : siteName

    // robots
    setMeta('name', 'robots', noindex ? 'noindex, nofollow' : 'index, follow')

    // basics
    setMeta('name', 'description', description)
    setMeta('name', 'keywords', keywords)
    setLink('canonical', url)

    // Open Graph
    setMeta('property', 'og:site_name', siteName)
    setMeta('property', 'og:locale', 'zh_CN')
    setMeta('property', 'og:type', type)
    setMeta('property', 'og:title', title || siteName)
    setMeta('property', 'og:description', description)
    setMeta('property', 'og:url', url)
    setMeta('property', 'og:image', image)

    // Twitter
    setMeta('name', 'twitter:card', 'summary_large_image')
    setMeta('name', 'twitter:title', title || siteName)
    setMeta('name', 'twitter:description', description)
    setMeta('name', 'twitter:image', image)

    // article timestamps (cleared when not an article)
    setMeta('property', 'article:published_time', type === 'article' ? resolve(options.publishedTime) : undefined)
    setMeta('property', 'article:modified_time', type === 'article' ? resolve(options.modifiedTime) : undefined)

    // JSON-LD
    setJsonLd(options.jsonLd ? options.jsonLd() : undefined)
  })
}

/**
 * Mark non-public routes (admin, login) as noindex without touching the title,
 * restoring index on leave. Use where rich SEO is not wanted.
 */
export function useNoindex() {
  onMounted(() => setMeta('name', 'robots', 'noindex, nofollow'))
  onUnmounted(() => setMeta('name', 'robots', 'index, follow'))
}
