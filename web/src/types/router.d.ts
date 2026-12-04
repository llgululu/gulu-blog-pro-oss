import 'vue-router'

// Module augmentation: typed route meta. The `import 'vue-router'` above keeps
// this file a module so the declaration merges instead of shadowing.
declare module 'vue-router' {
  interface RouteMeta {
    requiresAuth?: boolean
    title?: string
    /** Named list/parent page for the admin breadcrumb, independent of sidebar groups. */
    breadcrumbParent?: string
    /** A viewport-bounded editor; other admin routes keep document scrolling. */
    workspace?: 'column-editor' | 'article-editor' | 'about-editor'
  }
}
