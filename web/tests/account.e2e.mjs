// API fixtures are isolated from live account data; browser exercises actual Vue views.
import assert from 'node:assert/strict'
const { chromium } = await import(process.env.GULU_PLAYWRIGHT_MODULE || 'playwright-core')
const browser = await chromium.launch({ executablePath: process.env.GULU_CHROMIUM_EXECUTABLE || undefined, headless: true, args: ['--no-sandbox'] })
const base = process.env.GULU_UI_TEST_URL || 'http://127.0.0.1:5186'
try {
  const context = await browser.newContext({ viewport: { width: 1366, height: 900 }, reducedMotion: 'reduce' })
  await context.addInitScript(() => localStorage.setItem('blog-auth', JSON.stringify({ username: 'admin', nickname: 'admin', avatar: '' })))
  let username = 'admin', failSave = true
  const config = { site_name: '验收博客', author_name: '博主昵称', author_avatar: '/test-avatar.svg', author_bio: '简介', external_links: '[]' }
  await context.route(`${base}/test-avatar.svg`, route => route.fulfill({ contentType: 'image/svg+xml', body: '<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32"><rect width="32" height="32" fill="teal"/></svg>' }))
  await context.route(`${base}/api/**`, async route => {
    const req = route.request(), path = new URL(req.url()).pathname
    let data = {}
    if (path.endsWith('/site-config')) {
      if (req.method() === 'PUT') Object.assign(config, req.postDataJSON())
      data = config
    } else if (path === '/api/auth/me') data = { username, nickname: username, avatar: '' }
    else if (path === '/api/auth/username') {
      const body = req.postDataJSON()
      if (failSave) return route.fulfill({ status: 400, json: { code: 40000, message: '当前密码错误' } })
      assert.equal(body.current_password, 'correct password')
      username = body.username
      data = { username, nickname: username, avatar: '' }
    } else if (path.includes('categories') || path.includes('articles')) data = { list: [], total: 0, page: 1, page_size: 10 }
    return route.fulfill({ json: { code: 0, message: 'ok', data } })
  })
  const page = await context.newPage()
  page.setDefaultTimeout(7000)
  const errors = []
  page.on('pageerror', e => errors.push(e.message))
  await page.goto(`${base}/admin/categories`)
  await page.getByRole('heading', { name: '分类管理', exact: true }).waitFor()
  await page.waitForFunction(() => document.querySelector('header img')?.getAttribute('src') === '/test-avatar.svg')
  assert.equal(await page.locator('header img').getAttribute('src'), '/test-avatar.svg', 'header uses blogger avatar')
  const trigger = () => page.getByRole('button', { name: /用户菜单/ })
  assert.ok((await trigger().innerText()).includes('博主昵称'), 'header uses blogger nickname')
  assert.equal(await page.getByRole('button', { name: '退出', exact: true }).count(), 0, 'standalone logout removed')
  await trigger().click()
  await page.getByRole('menuitem', { name: '个人中心', exact: true }).waitFor()
  await page.keyboard.press('Escape')
  assert.equal(await trigger().getAttribute('aria-expanded'), 'false')
  assert.equal(await trigger().evaluate(el => el === document.activeElement), true)
  await trigger().press('ArrowDown')
  await page.getByRole('menuitem', { name: '个人中心', exact: true }).press('Enter')
  await page.getByRole('heading', { level: 1, name: '个人中心', exact: true }).waitFor()
  await page.getByRole('tab', { name: '登录账号', exact: true }).click()
  assert.equal(await page.getByLabel('登录用户名', { exact: true }).inputValue(), 'admin')
  await page.getByLabel('登录用户名', { exact: true }).fill('new-admin')
  await page.getByLabel('当前密码', { exact: true }).fill('wrong')
  await page.getByRole('button', { name: '保存用户名', exact: true }).click()
  await page.getByRole('alert').filter({ hasText: '当前密码错误' }).first().waitFor()
  assert.equal(await page.getByLabel('登录用户名', { exact: true }).inputValue(), 'new-admin')
  failSave = false
  await page.getByLabel('当前密码', { exact: true }).fill('correct password')
  await page.getByRole('button', { name: '保存用户名', exact: true }).click()
  await page.getByText('用户名已更新', { exact: true }).first().waitFor()
  assert.equal(await page.getByLabel('当前密码', { exact: true }).inputValue(), '')
  assert.equal(await page.evaluate(() => JSON.parse(localStorage.getItem('blog-auth')).username), 'new-admin')
  assert.ok((await trigger().innerText()).includes('博主昵称'), 'login rename does not change blogger nickname')
  await page.getByRole('tab', { name: '基本信息', exact: true }).click()
  await page.getByLabel('昵称', { exact: true }).fill('更新后的博主')
  await page.getByRole('button', { name: '保存资料', exact: true }).click()
  await page.waitForFunction(() => document.querySelector('header').textContent.includes('更新后的博主'))
  await page.setViewportSize({ width: 390, height: 844 })
  await page.getByRole('button', { name: '收起侧栏', exact: true }).click()
  await page.evaluate(() => document.documentElement.classList.add('dark'))
  await trigger().click()
  const menu = page.getByRole('menu', { name: '用户菜单', exact: true })
  const box = await menu.boundingBox()
  assert.ok(box.x >= 0 && box.x + box.width <= 390, 'narrow menu stays in viewport')
  await page.getByRole('menuitem', { name: '退出登录', exact: true }).click()
  await page.waitForURL(`${base}/admin/login`)
  assert.equal(await page.evaluate(() => localStorage.getItem('blog-auth')), null)
  assert.deepEqual(errors, [])
  console.log('PASS account menu: blogger identity, keyboard, profile, rename failure/success, live blogger save, narrow dark menu and logout')
} finally { await browser.close() }
