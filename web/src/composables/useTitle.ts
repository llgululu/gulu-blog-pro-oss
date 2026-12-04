import { useSiteConfigStore } from '@/stores/siteConfig'

/**
 * Set document.title as "<page> · <site name>".
 * Call with no argument to show just the site name.
 */
export function useTitle() {
  const site = useSiteConfigStore()
  function setTitle(pageTitle?: string) {
    const name = site.siteName
    document.title = pageTitle ? `${pageTitle} · ${name}` : name
  }
  return { setTitle }
}
