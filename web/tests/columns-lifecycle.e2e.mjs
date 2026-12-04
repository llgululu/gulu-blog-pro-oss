const { chromium } = await import(process.env.GULU_PLAYWRIGHT_MODULE || 'playwright-core')
import assert from 'node:assert/strict'
import fs from 'node:fs/promises'
const browser = await chromium.launch({ executablePath: process.env.GULU_CHROMIUM_EXECUTABLE || undefined, headless: true, args: ['--no-sandbox'] })
try {
  const fixture = JSON.parse(await fs.readFile(process.env.GULU_COLUMNS_FIXTURE_FILE || '/tmp/gulu-columns-fixture.json', 'utf8'))
  const context = await browser.newContext({ viewport: { width: 1440, height: 1000 }, reducedMotion: 'reduce', colorScheme: 'dark' })
  await context.addCookies([{ name: 'access_token', value: fixture.token, url: 'http://127.0.0.1:5186', httpOnly: true }])
  await context.addInitScript(() => localStorage.setItem('blog-auth', JSON.stringify({ username: 'columns-test', nickname: '验收管理员', avatar: '' })))
  const page = await context.newPage(), errors = []
  page.on('pageerror', e => errors.push(e.message))
  const api = async (method, path, data) => {
    const response = await context.request.fetch('http://127.0.0.1:5186/api' + path, { method, data })
    assert.equal(response.ok(), true, await response.text())
    return (await response.json()).data
  }
  const name = `跨页与冲突验收 ${Date.now()}`
  const column = await api('POST', '/admin/columns', { name, kind: 'tutorial', status: 'draft', progress: 'ongoing' })
  const ids = fixture.articles.map(x => typeof x === 'string' ? x : x.$oid)
  await api('PUT', `/admin/columns/${column.id}/articles`, { article_ids: ids, revision: column.revision })
  await page.goto(`http://127.0.0.1:5186/admin/columns/${column.id}/edit?tab=directory`, { waitUntil: 'domcontentloaded' })
  await page.getByRole('button', { name: '下移 环境与项目初始化', exact: true }).waitFor()
  assert.equal(await page.locator('html').evaluate(e => e.classList.contains('dark')), true)
  await page.getByRole('region', { name: /^已选文章/ }).getByRole('navigation', { name: '分页' }).getByRole('button', { name: '2', exact: true }).click()
  const up = page.getByRole('button', { name: /^上移 / }).first()
  const movedTitle = (await up.getAttribute('aria-label')).replace(/^上移 /, '')
  await up.click() // first on page 2 moves across the page boundary to position 30
  await page.getByRole('button', { name: `下移 ${movedTitle}`, exact: true }).waitFor()
  await page.getByRole('navigation', { name: '面包屑' }).getByRole('link', { name: '专栏管理', exact: true }).click()
  const leave = page.getByRole('dialog', { name: '离开编辑页面', exact: true })
  for (let i = 0; i < 8; i++) { await page.keyboard.press('Tab'); assert.equal(await leave.evaluate(e => e.contains(document.activeElement) || document.activeElement === document.body), true) }
  await page.keyboard.press('Escape')
  await leave.waitFor({ state: 'hidden' })
  assert.match(page.url(), new RegExp(column.id + '/edit'))
  // A real concurrent member removal increments the server revision.
  await api('DELETE', `/admin/columns/${column.id}/articles/${ids.at(-1)}`)
  await page.getByRole('button', { name: '存草稿', exact: true }).click()
  await page.getByText('目录已被其他操作修改，本次专栏信息和目录均未保存。请重新加载目录后再保存。', { exact: true }).waitFor()
  assert.equal(await page.getByRole('button', { name: `下移 ${movedTitle}`, exact: true }).isVisible(), true)
  await page.getByRole('button', { name: '重新加载目录', exact: true }).click()
  const reload = page.getByRole('dialog', { name: '重新加载目录', exact: true })
  await reload.getByRole('button', { name: '重新加载', exact: true }).click()
  await page.getByRole('button', { name: '重新加载目录', exact: true }).waitFor({ state: 'hidden' })
  assert.equal(await page.getByRole('button', { name: '存草稿', exact: true }).isEnabled(), true)
  // Exercise the actual admin list's status-chip publish toggle and delete action.
  await page.getByRole('navigation', { name: '面包屑' }).getByRole('link', { name: '专栏管理', exact: true }).click()
  await page.getByLabel('搜索专栏').fill(name)
  const row = page.getByRole('row').filter({ hasText: name })
  await row.getByRole('button', { name: '草稿', exact: true }).click()
  await row.getByRole('button', { name: '已发布', exact: true }).waitFor()
  await api('GET', `/columns/${column.slug}`)
  await row.getByRole('button', { name: '已发布', exact: true }).click()
  await row.getByRole('button', { name: '草稿', exact: true }).waitFor()
  assert.equal((await context.request.get(`http://127.0.0.1:5186/api/columns/${column.slug}`)).status(), 404)
  await row.getByRole('button', { name: '删除', exact: true }).click()
  await page.getByRole('dialog').getByRole('button', { name: '删除专栏', exact: true }).click()
  await page.getByRole('heading', { name: '没有符合条件的专栏', exact: true }).waitFor()
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto('http://127.0.0.1:5186/columns/go-blog', { waitUntil: 'domcontentloaded' })
  await page.getByRole('heading', { name: '从零搭建 Go 博客', exact: true }).waitFor()
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth), false)
  await page.screenshot({ path: '/tmp/gulu-columns-detail-mobile-dark.png', fullPage: true })
  assert.deepEqual(errors, [])
  console.log('PASS dark theme, dialog focus/Tab/Escape, cross-page keyboard order, cancel leaving, real revision conflict, publish/unpublish/delete')
} finally { await browser.close() }
