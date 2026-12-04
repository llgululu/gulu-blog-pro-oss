// Layout and action regressions. All API requests are intercepted; no live data is used.
import assert from 'node:assert/strict'
const { chromium } = await import(process.env.GULU_PLAYWRIGHT_MODULE || 'playwright-core')
const browser = await chromium.launch({ executablePath: process.env.GULU_CHROMIUM_EXECUTABLE || undefined, headless: true, args: ['--no-sandbox'] })
const base = process.env.GULU_UI_TEST_URL || 'http://127.0.0.1:5186'
const shots = process.env.GULU_UI_SCREENSHOT_DIR
const id = '000000000000000000000001'
const category = { id, name: '已有分类', slug: 'go', description: '已有说明', article_count: 3 }
const article = { id, title: '已有文章', slug: 'existing', content: '现有正文', status: 'published', created_at: '2026-10-15T12:00:00Z', tags: [], view_count: 2, like_count: 0, comment_count: 0 }
const column = { id, name: '已有专栏', slug: 'existing', description: '介绍', description_format: 'markdown', kind: 'tutorial', status: 'published', progress: 'ongoing', sort_order: 0, article_count: 0, total_article_count: 0 }
const pipeline = { id, name: '已有流水线', trigger: 'article.create.after', code: '// script', enabled: true, timeout: 10 }
const empty = { list: [], total: 0, page: 1, page_size: 10 }
const paginated = list => ({ ...empty, list, total: list.length })
const requests = [], errors = []
let emptyLists = false, failRead = false, failSave = false, releaseRead
let pendingRead = null
const config = { site_name: '验收博客', site_url: 'https://example.test', author_name: '验收作者', comment_enabled: 'true', external_links: '[]' }
try {
  const context = await browser.newContext({ viewport: { width: 1440, height: 1000 }, reducedMotion: 'reduce' })
  await context.addInitScript(() => localStorage.setItem('blog-auth', JSON.stringify({ username: 'layout-test', nickname: '验收管理员', avatar: '' })))
  await context.route('https://**', route => route.abort())
  await context.route(`${base}/api/**`, async route => {
    const request = route.request(), url = new URL(request.url()), path = url.pathname, method = request.method()
    requests.push({ path, method, query: Object.fromEntries(url.searchParams), body: method === 'PUT' || method === 'POST' ? request.postDataJSON() : null })
    if (path === '/api/admin/site-config' && method === 'GET') {
      if (pendingRead) await pendingRead
      if (failRead) { failRead = false; return route.fulfill({ status: 503, json: { code: 50000, message: '读取配置失败验收' } }) }
    }
    if (path === '/api/admin/site-config' && method === 'PUT') {
      if (failSave) { failSave = false; return route.fulfill({ status: 503, json: { code: 50000, message: '保存配置失败验收' } }) }
      Object.assign(config, request.postDataJSON())
    }
    let data = {}
    if (path === '/api/site-config' || path === '/api/admin/site-config') data = config
    else if (path === `/api/admin/articles/${id}/columns`) data = []
    else if (path === `/api/admin/articles/${id}`) data = article
    else if (path === '/api/admin/articles') data = paginated(emptyLists ? [] : [article])
    else if (path === `/api/admin/columns/${id}/articles`) data = { ...empty, article_ids: [], revision: 1 }
    else if (path === `/api/admin/columns/${id}`) data = column
    else if (path === '/api/admin/columns') data = paginated(emptyLists ? [] : [column])
    else if (path === '/api/admin/categories' || path === '/api/admin/tags') data = method === 'GET' ? paginated(emptyLists ? [] : [category]) : { id }
    else if (path === '/api/categories' || path === '/api/tags') data = emptyLists ? [] : [category]
    else if (path.includes('nav-menus')) data = []
    else if (path === '/api/admin/donations') data = []
    else if (path === '/api/admin/pipelines') data = paginated(emptyLists ? [] : [pipeline])
    else if (path === `/api/admin/pipelines/${id}`) data = pipeline
    else if (path === '/api/admin/logs/system') data = { entries: [], latest: 0 }
    else if (['/api/admin/pipeline-logs', '/api/admin/media', '/api/admin/logs/login', '/api/admin/comments'].includes(path)) data = empty
    else if (path === '/api/admin/ai/config') data = { revision: 0, enabled: false, default_model_id: '', models: [] }
    else if (path === '/api/admin/backup/status') data = { storage_type: 'local' }
    return route.fulfill({ json: { code: 0, message: 'ok', data } })
  })
  const page = await context.newPage()
  page.on('pageerror', error => errors.push(error.message))
  page.on('dialog', dialog => dialog.accept())
  const go = async (path, title) => {
    await page.goto(`${base}${path}`, { waitUntil: 'domcontentloaded' })
    await page.getByRole('heading', { level: 1, name: title, exact: true }).waitFor()
    await page.waitForTimeout(150)
    assert.equal(await page.locator('h1').count(), 1, `${path} has a single page title in the breadcrumb`)
    assert.equal(await page.locator('main h1').count(), 0, `${path} has no repeated body title`)
    assert.equal(await page.getByRole('main').getAttribute('aria-labelledby'), 'admin-page-title')
  }
  const routes = [
    ['/admin/articles', '文章管理'], ['/admin/categories', '分类管理'], ['/admin/tags', '标签管理'], ['/admin/columns', '专栏管理'],
    ['/admin/comments', '评论管理'], ['/admin/media', '媒体库'], ['/admin/nav-menus', '导航配置'], ['/admin/donations', '捐赠管理'],
    ['/admin/external-links', '外链管理'], ['/admin/pipelines', '流水线'], ['/admin/pipeline-logs', '执行日志'], ['/admin/logs/login', '登录日志'], ['/admin/logs/system', '系统日志'],
    ['/admin/about', '关于页'], ['/admin/settings/site', '站点设置'], ['/admin/settings/image-hosting', '存储与上传'], ['/admin/settings/customization', '定制化'], ['/admin/settings/backup', '备份与迁移'],
    ['/admin/columns/new', '新建专栏'], [`/admin/columns/${id}/edit`, '编辑专栏'], ['/admin/articles/new', '新建文章'], ['/admin/pipelines/new', '新建流水线'],
  ]
  for (const [path, title] of routes) {
    await go(path, title)
    if (shots && ['/admin/articles', '/admin/categories', '/admin/settings/site', '/admin/settings/image-hosting'].includes(path)) await page.screenshot({ path: `${shots}/${path.split('/').at(-1)}-desktop.png`, fullPage: false })
  }
  assert.deepEqual(errors, [], 'all changed routes render without exceptions')
  // Leave backup through sidebar links so out-in transitions must actually finish.
  await go('/admin/settings/backup', '备份与迁移')
  for (let i = 0; i < 2; i++) {
    await page.getByRole('heading', { name: '创建备份', exact: true }).waitFor()
    await page.getByRole('link', { name: 'AI 设置', exact: true }).click()
    await page.getByRole('heading', { name: 'AI 创作功能', exact: true }).waitFor()
    await page.getByRole('link', { name: '导航配置', exact: true }).click()
    await page.getByRole('button', { name: '+ 新建菜单', exact: true }).waitFor()
    await page.getByRole('link', { name: '备份与迁移', exact: true }).click()
  }
  await page.getByRole('heading', { name: '创建备份', exact: true }).waitFor()

  // Search and filter handlers survive moving into shared slots.
  await go('/admin/articles', '文章管理')
  await page.getByLabel('名称搜索', { exact: true }).fill('验收关键词')
  const searchResult = page.waitForResponse(response => new URL(response.url()).pathname === '/api/admin/articles' && new URL(response.url()).searchParams.get('keyword') === '验收关键词')
  await page.getByRole('button', { name: '搜索', exact: true }).click()
  await searchResult
  assert.ok(requests.some(r => r.path === '/api/admin/articles' && r.query.keyword === '验收关键词'))
  const clearResult = page.waitForResponse(response => new URL(response.url()).pathname === '/api/admin/articles' && !new URL(response.url()).searchParams.has('keyword'))
  await page.getByRole('button', { name: '清空名称搜索', exact: true }).click()
  await clearResult
  await page.getByRole('link', { name: '+ 新建文章', exact: true }).click()
  await page.getByRole('heading', { level: 1, name: '新建文章', exact: true }).waitFor()
  await page.getByRole('navigation', { name: '面包屑' }).getByRole('link', { name: '文章管理', exact: true }).click()
  await page.getByRole('heading', { level: 1, name: '文章管理', exact: true }).waitFor()
  // Existing create dialogs and API payloads remain functional.
  await go('/admin/categories', '分类管理')
  await page.getByRole('button', { name: '+ 新建分类', exact: true }).click()
  await page.getByPlaceholder('分类名称', { exact: true }).fill('工具栏创建分类')
  await page.getByRole('button', { name: '保存', exact: true }).click()
  await page.getByText('已创建', { exact: true }).waitFor()
  assert.ok(requests.some(r => r.path === '/api/admin/categories' && r.method === 'POST' && r.body.name === '工具栏创建分类'))
  // Settings tabs, loading locks, retry and failed-save retention.
  pendingRead = new Promise(resolve => { releaseRead = resolve })
  await go('/admin/settings/site', '站点设置')
  assert.equal(await page.getByRole('button', { name: '保存配置', exact: true }).isDisabled(), true)
  assert.equal(await page.getByRole('tablist', { name: '站点设置分区' }).getByRole('tab').count(), 0, 'tabs wait for their content')
  releaseRead(); pendingRead = null
  await page.getByLabel('站点名称', { exact: true }).fill('修改后的站点')
  await page.getByRole('tab', { name: /基本信息\s*（有未保存修改）/ }).waitFor()
  await page.getByText('1 个分区有未保存修改', { exact: true }).waitFor()
  await page.getByRole('tab', { name: '备案信息', exact: true }).click()
  await page.locator('#site-icp-panel').waitFor()
  assert.equal(await page.locator('#site-basic-panel').isVisible(), false, 'inactive panels are hidden')
  await page.waitForURL(url => url.searchParams.get('tab') === 'icp')
  await page.getByLabel('公安备案号', { exact: true }).fill('京公网安备11000000000000号')
  await page.getByLabel('公安备案查询链接', { exact: true }).fill('https://example.test/registration')
  await page.getByRole('tab', { name: /备案信息\s*（有未保存修改）/ }).waitFor()
  failSave = true
  await page.getByRole('button', { name: '保存配置', exact: true }).click()
  await page.getByText('保存配置失败验收', { exact: true }).first().waitFor()
  assert.equal(await page.getByLabel('公安备案号', { exact: true }).inputValue(), '京公网安备11000000000000号')
  assert.equal(await page.getByLabel('站点名称', { exact: true }).inputValue(), '修改后的站点')
  await page.getByRole('button', { name: '保存配置', exact: true }).click()
  await page.getByText('配置已保存', { exact: true }).first().waitFor()
  assert.equal(await page.getByRole('tab', { name: /有未保存修改/ }).count(), 0, 'saved tabs drop their dirty dots')
  await page.getByText('所有修改已保存', { exact: true }).waitFor()
  assert.ok(requests.some(r => r.path === '/api/admin/site-config' && r.method === 'PUT' && r.body.site_name === '修改后的站点'))
  assert.equal(config.psb_number, '京公网安备11000000000000号')
  assert.equal(config.psb_link, 'https://example.test/registration')
  await go('/admin/settings/image-hosting', '存储与上传')
  await page.getByRole('tab', { name: '存储方式', exact: true }).click()
  await page.locator('#image-storage-panel').waitFor()
  assert.equal(await page.locator('#image-limits-panel').isVisible(), false, 'image hosting switches panels too')
  await page.waitForURL(url => url.searchParams.get('tab') === 'storage')
  failRead = true
  await go('/admin/settings/site', '站点设置')
  await page.getByRole('alert').filter({ hasText: '读取配置失败验收' }).first().waitFor()
  assert.equal(await page.getByRole('button', { name: '保存配置', exact: true }).isDisabled(), true)
  assert.equal(await page.getByRole('tablist', { name: '站点设置分区' }).getByRole('tab').count(), 0, 'failed loads do not render tabs')
  await page.getByRole('button', { name: '重新加载', exact: true }).click()
  await page.getByLabel('站点名称', { exact: true }).waitFor()
  await go('/admin/pipeline-logs', '执行日志')
  await page.getByLabel('执行状态', { exact: true }).selectOption('success')
  await page.waitForTimeout(100)
  assert.ok(requests.some(r => r.path === '/api/admin/pipeline-logs' && r.query.status === 'success'))
  await go('/admin/logs/system', '系统日志')
  await page.getByRole('button', { name: '暂停', exact: true }).click()
  await page.getByRole('button', { name: '继续', exact: true }).waitFor()
  await page.getByRole('button', { name: '清屏', exact: true }).click()
  // Narrow layouts: actions remain inside their toolbar and available to touch.
  await page.setViewportSize({ width: 390, height: 844 })
  await page.getByRole('button', { name: '收起侧栏', exact: true }).click()
  for (const [path, title] of routes) {
    await go(path, title)
    await page.waitForFunction(() => document.documentElement.scrollWidth <= innerWidth, null, { timeout: 5000 }).catch(async error => {
      console.error(path, await page.locator('body *').evaluateAll(elements => elements.filter(e => e.getBoundingClientRect().right > innerWidth + 2 && !e.closest('[class*="overflow"]')).slice(0, 8).map(e => ({ tag: e.tagName, cls: e.className, text: e.textContent.slice(0, 60) }))))
      throw error
    })
    const escaped = await page.locator('.admin-toolbar button, .admin-toolbar a').evaluateAll(elements => elements.filter(e => {
      const rect = e.getBoundingClientRect(); return rect.width && (rect.left < 0 || rect.right > innerWidth)
    }).map(e => e.textContent.trim()))
    assert.deepEqual(escaped, [], `${path} actions remain reachable`)
    if (shots && ['/admin/articles', '/admin/settings/site'].includes(path)) await page.screenshot({ path: `${shots}/${path.split('/').at(-1)}-mobile.png`, fullPage: false })
  }
  emptyLists = true
  await go('/admin/categories', '分类管理')
  await page.getByText('还没有分类', { exact: true }).waitFor()
  await page.getByRole('button', { name: '+ 新建分类', exact: true }).click()
  await page.getByRole('heading', { name: '新建分类', exact: true }).waitFor()
  await go('/admin/settings/site', '站点设置')
  await page.evaluate(() => document.documentElement.classList.add('dark'))
  await page.getByRole('tab', { name: '基本信息', exact: true }).focus()
  await page.keyboard.press('ArrowRight')
  assert.equal(await page.getByRole('tab', { name: '评论', exact: true }).getAttribute('aria-selected'), 'true')
  assert.equal(new URL(page.url()).searchParams.get('tab'), 'comments')
  assert.deepEqual(errors, [])
  console.log(`PASS ${routes.length} admin routes: single breadcrumb heading, action/filter/create/save/retry behavior, settings tabs, 390px layout, empty state, dark theme and keyboard navigation`)
} finally { await browser.close() }
