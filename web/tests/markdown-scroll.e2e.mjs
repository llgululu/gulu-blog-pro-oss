// Exercise real editor scroll containers; only backend requests are intercepted.
import assert from 'node:assert/strict'

const { chromium } = await import(process.env.GULU_PLAYWRIGHT_MODULE || 'playwright-core')
const browser = await chromium.launch({ executablePath: process.env.GULU_CHROMIUM_EXECUTABLE || undefined, headless: true, args: ['--no-sandbox'] })
const base = process.env.GULU_UI_TEST_URL || 'http://127.0.0.1:5186'
const articleID = '000000000000000000000002'
const longContent = Array.from({ length: 60 }, (_, i) => `## 标题 ${i + 1}\n\n用于验证滚动跟随的段落，包含 **粗体正文**。\n`).join('\n')
const errors = []

// Let native scroll events and their resulting updates settle across frames.
const settle = page => page.evaluate(() => new Promise(resolve => {
  requestAnimationFrame(() => requestAnimationFrame(() => requestAnimationFrame(resolve)))
}))
const position = locator => locator.evaluate(el => ({ top: el.scrollTop, range: el.scrollHeight - el.clientHeight }))
async function scrollTo(page, locator, ratio) {
  await locator.evaluate((el, value) => { el.scrollTop = (el.scrollHeight - el.clientHeight) * value }, ratio)
  await settle(page)
}
async function assertAligned(input, preview, ratio) {
  for (const pane of [input, preview]) {
    const { top, range } = await position(pane)
    assert.ok(range > 0, 'long content must overflow both real panes')
    assert.ok(Math.abs(top / range - ratio) < 0.01, `expected scroll ratio ${ratio}, got ${top / range}`)
  }
}

try {
  const context = await browser.newContext({ viewport: { width: 1440, height: 1000 }, reducedMotion: 'reduce' })
  await context.addInitScript(() => localStorage.setItem('blog-auth', JSON.stringify({ username: 'ui-test', nickname: '验收管理员', avatar: '' })))
  await context.route('https://**', route => route.abort())
  await context.route(`${base}/api/**`, route => {
    const path = new URL(route.request().url()).pathname
    let data = { list: [], total: 0, page: 1, page_size: 10 }
    if (path === `/api/admin/articles/${articleID}`) data = { id: articleID, title: '滚动验收', content: '', status: 'draft', tags: [] }
    else if (path === `/api/admin/articles/${articleID}/columns` || path === '/api/categories' || path.includes('nav-menu')) data = []
    else if (path.includes('config')) data = { about_content: '' }
    else if (path.includes('/auth/')) data = { username: 'ui-test', nickname: '验收管理员', avatar: '' }
    return route.fulfill({ json: { code: 0, data, message: 'ok' } })
  })

  for (const [path, label] of [[`/admin/articles/${articleID}/edit`, '文章正文'], ['/admin/columns/new', '专栏介绍']]) {
    const page = await context.newPage()
    page.on('pageerror', error => errors.push(error.message))
    await page.goto(`${base}${path}`, { waitUntil: 'networkidle' })
    const input = page.getByRole('textbox', { name: label, exact: true })
    const preview = page.getByRole('region', { name: `${label}预览`, exact: true })
    const toggle = page.getByRole('button', { name: '滚动跟随', exact: true })
    await input.waitFor({ timeout: 10000 }).catch(async error => {
      console.error({ url: page.url(), errors, body: await page.locator('body').innerText() })
      throw error
    })
    assert.equal(await toggle.count(), 1, 'shared toolbar must expose the scroll-follow toggle')
    assert.equal(await toggle.getAttribute('aria-pressed'), 'true', 'follow is enabled by default')
    await input.fill(longContent)
    await preview.getByRole('heading', { name: /^标题 60/ }).waitFor()
    await settle(page)

    // Unequal content heights must align by progress, in either direction.
    assert.notEqual((await position(input)).range, (await position(preview)).range)
    for (const [pane, ratio] of [[input, 0.3], [preview, 0.7], [input, 1], [preview, 0], [input, 0.45]]) {
      await scrollTo(page, pane, ratio)
      await assertAligned(input, preview, ratio)
    }
    const before = await position(input)
    await settle(page)
    assert.equal((await position(input)).top, before.top, 'programmatic scroll feedback must settle without drift')

    await toggle.click()
    assert.equal(await toggle.getAttribute('aria-pressed'), 'false')
    const previewBefore = await position(preview)
    await scrollTo(page, input, 0.2)
    assert.equal((await position(preview)).top, previewBefore.top, 'disabled follow leaves preview untouched')
    const inputBefore = await position(input)
    await scrollTo(page, preview, 0.8)
    assert.equal((await position(input)).top, inputBefore.top, 'disabled follow leaves editor untouched')

    // Re-enable with the keyboard and immediately align from the editor.
    await toggle.focus()
    await page.keyboard.press('Space')
    await settle(page)
    assert.equal(await toggle.getAttribute('aria-pressed'), 'true')
    await assertAligned(input, preview, 0.2)
    assert.equal(await input.inputValue(), longContent, 'the tool must not alter content')

    await page.evaluate(() => document.documentElement.classList.add('dark'))
    await scrollTo(page, preview, 0.6)
    await assertAligned(input, preview, 0.6)
    await page.screenshot({ path: `/tmp/gulu-scroll-${label === '文章正文' ? 'article' : 'column'}.png` })

    await input.fill('短内容')
    await settle(page)
    assert.equal((await position(input)).top, 0)
    assert.equal((await position(preview)).top, 0)
    await input.fill('')
    await settle(page)
    assert.equal((await position(input)).top, 0)

    await input.fill(longContent)
    await page.setViewportSize({ width: 390, height: 844 })
    assert.equal(await preview.isVisible(), false, 'narrow editor hides the preview')
    await scrollTo(page, input, 0.5)
    const narrowPosition = await position(input)
    assert.ok(narrowPosition.top > 0, 'hidden preview must not reset the editor')
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), 'toolbar must not overflow on mobile')
    await page.close()
  }

  const about = await context.newPage()
  about.on('pageerror', error => errors.push(error.message))
  await about.goto(`${base}/admin/about`, { waitUntil: 'networkidle' })
  const aboutToggle = about.getByRole('button', { name: '滚动跟随', exact: true })
  assert.equal(await aboutToggle.getAttribute('aria-pressed'), 'true', 'about page shares the same tool')
  await aboutToggle.click()
  assert.equal(await aboutToggle.getAttribute('aria-pressed'), 'false')
  assert.deepEqual(errors, [])
  console.log('PASS scroll follow: both directions, unequal heights, endpoints, no drift, off/on, keyboard, unchanged content, dark theme, empty/short content, mobile, and shared about toolbar')
} finally {
  await browser.close()
}
