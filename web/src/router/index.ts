import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import FrontLayout from '@/layouts/FrontLayout.vue'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { setupGuards } from './guards'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    component: FrontLayout,
    children: [
      { path: '', name: 'home', component: () => import('@/pages/frontend/HomePage.vue') },
      { path: 'articles', name: 'articles', component: () => import('@/pages/frontend/ArticleList.vue') },
      { path: 'article/:slug', name: 'article', component: () => import('@/pages/frontend/ArticleDetail.vue') },
      { path: 'columns', name: 'columns', component: () => import('@/pages/frontend/ColumnList.vue') },
      { path: 'columns/:slug', name: 'column', component: () => import('@/pages/frontend/ColumnDetail.vue') },
      { path: 'categories', name: 'categories', component: () => import('@/pages/frontend/CategoryPage.vue') },
      { path: 'tags', name: 'tags', component: () => import('@/pages/frontend/TagPage.vue') },
      { path: 'about', name: 'about', component: () => import('@/pages/frontend/AboutPage.vue') },
      { path: 'search', name: 'search', component: () => import('@/pages/frontend/SearchPage.vue') },
      { path: '403', name: 'forbidden', component: () => import('@/pages/frontend/ErrorPage.vue'), props: { status: 403 } },
      { path: '404', name: 'error-not-found', component: () => import('@/pages/frontend/NotFound.vue') },
      { path: '500', name: 'server-error', component: () => import('@/pages/frontend/ErrorPage.vue'), props: { status: 500 } },
      { path: '503', name: 'service-unavailable', component: () => import('@/pages/frontend/ErrorPage.vue'), props: { status: 503 } },
    ],
  },
  {
    path: '/admin/login',
    name: 'admin-login',
    component: () => import('@/pages/admin/AdminLogin.vue'),
  },
  {
    path: '/admin',
    component: AdminLayout,
    meta: { requiresAuth: true },
    children: [
      { path: '', name: 'dashboard', component: () => import('@/pages/admin/Dashboard.vue'), meta: { title: '仪表盘' } },
      { path: 'columns', name: 'admin-columns', component: () => import('@/pages/admin/ColumnManager.vue'), meta: { title: '专栏管理' } },
      { path: 'columns/new', name: 'admin-column-new', component: () => import('@/pages/admin/ColumnEditor.vue'), meta: { title: '新建专栏', breadcrumbParent: 'admin-columns', workspace: 'column-editor' } },
      { path: 'columns/:id/edit', name: 'admin-column-edit', component: () => import('@/pages/admin/ColumnEditor.vue'), meta: { title: '编辑专栏', breadcrumbParent: 'admin-columns', workspace: 'column-editor' } },
      { path: 'articles', name: 'admin-articles', component: () => import('@/pages/admin/ArticleManager.vue'), meta: { title: '文章管理' } },
      { path: 'articles/new', name: 'admin-article-new', component: () => import('@/pages/admin/ArticleEditor.vue'), meta: { title: '新建文章', breadcrumbParent: 'admin-articles', workspace: 'article-editor' } },
      { path: 'articles/:id/edit', name: 'admin-article-edit', component: () => import('@/pages/admin/ArticleEditor.vue'), meta: { title: '编辑文章', breadcrumbParent: 'admin-articles', workspace: 'article-editor' } },
      { path: 'categories', name: 'admin-categories', component: () => import('@/pages/admin/CategoryManager.vue'), meta: { title: '分类管理' } },
      { path: 'tags', name: 'admin-tags', component: () => import('@/pages/admin/TagManager.vue'), meta: { title: '标签管理' } },
      { path: 'comments', name: 'admin-comments', component: () => import('@/pages/admin/CommentManager.vue'), meta: { title: '评论管理' } },
      { path: 'media', name: 'admin-media', component: () => import('@/pages/admin/MediaManager.vue'), meta: { title: '媒体库' } },
      { path: 'pipelines', name: 'admin-pipelines', component: () => import('@/pages/admin/PipelineManager.vue'), meta: { title: '流水线' } },
      { path: 'pipelines/new', name: 'admin-pipeline-new', component: () => import('@/pages/admin/PipelineEditor.vue'), meta: { title: '新建流水线', breadcrumbParent: 'admin-pipelines' } },
      { path: 'pipelines/:id/edit', name: 'admin-pipeline-edit', component: () => import('@/pages/admin/PipelineEditor.vue'), meta: { title: '编辑流水线', breadcrumbParent: 'admin-pipelines' } },
      { path: 'pipeline-logs', name: 'admin-pipeline-logs', component: () => import('@/pages/admin/PipelineLogs.vue'), meta: { title: '执行日志' } },
      { path: 'about', name: 'admin-about', component: () => import('@/pages/admin/AboutEditor.vue'), meta: { title: '关于页', workspace: 'about-editor' } },
      { path: 'profile', name: 'admin-profile', component: () => import('@/pages/admin/ProfileCenter.vue'), meta: { title: '个人中心' } },
      { path: 'settings/ai', name: 'settings-ai', component: () => import('@/pages/admin/settings/AISettings.vue'), meta: { title: 'AI 设置' } },
      { path: 'settings/site', name: 'settings-site', component: () => import('@/pages/admin/settings/SiteSettings.vue'), meta: { title: '站点设置' } },
      // 合并前的独立设置页跳转到站点设置对应标签页
      { path: 'settings/basic', redirect: { name: 'settings-site', query: { tab: 'basic' } } },
      { path: 'settings/comment', redirect: { name: 'settings-site', query: { tab: 'comments' } } },
      { path: 'settings/icp', redirect: { name: 'settings-site', query: { tab: 'icp' } } },
      { path: 'settings/analytics', redirect: { name: 'settings-site', query: { tab: 'analytics' } } },
      { path: 'settings/customization', name: 'settings-customization', component: () => import('@/pages/admin/settings/SiteCustomizationConfig.vue'), meta: { title: '定制化' } },
      { path: 'settings/ssl', redirect: { name: 'settings-site' } },
      { path: 'settings/image-hosting', name: 'settings-image-hosting', component: () => import('@/pages/admin/settings/ImageHostingSettings.vue'), meta: { title: '存储与上传' } },
      { path: 'settings/backup', name: 'settings-backup', component: () => import('@/pages/admin/settings/BackupRestore.vue'), meta: { title: '备份与迁移' } },
      { path: 'analytics/visitors', name: 'analytics-visitors', component: () => import('@/pages/admin/VisitorAnalytics.vue'), meta: { title: '访客统计' } },
      { path: 'analytics/articles', name: 'analytics-articles', component: () => import('@/pages/admin/ArticleAnalytics.vue'), meta: { title: '文章分析' } },
      { path: 'external-links', name: 'admin-external-links', component: () => import('@/pages/admin/ExternalLinkManager.vue'), meta: { title: '外链管理' } },
      { path: 'donations', name: 'admin-donations', component: () => import('@/pages/admin/Donations.vue'), meta: { title: '捐赠管理' } },
      { path: 'nav-menus', name: 'admin-nav-menus', component: () => import('@/pages/admin/NavConfig.vue'), meta: { title: '导航配置' } },
      { path: 'logs/login', name: 'admin-logs-login', component: () => import('@/pages/admin/LoginLogs.vue'), meta: { title: '登录日志' } },
      { path: 'logs/system', name: 'admin-logs-system', component: () => import('@/pages/admin/SystemLogs.vue'), meta: { title: '系统日志' } },
    ],
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: FrontLayout,
    children: [{ path: '', component: () => import('@/pages/frontend/NotFound.vue') }],
  },
]

export const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior(to, from, saved) {
    if (to.path === from.path && to.query.column !== from.query.column) return false
    if (to.path === from.path && to.query.tab !== from.query.tab) return false
    if (saved) return saved
    if (to.hash) return { el: to.hash, top: 80 }
    return { top: 0 }
  },
})

setupGuards(router)

export default router
