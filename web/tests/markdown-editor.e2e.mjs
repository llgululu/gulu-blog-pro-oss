// UI-only regression checks: API responses are intercepted; no database is used.
import assert from 'node:assert/strict'
const { chromium } = await import(process.env.GULU_PLAYWRIGHT_MODULE || 'playwright-core')
const browser = await chromium.launch({ executablePath: process.env.GULU_CHROMIUM_EXECUTABLE || undefined, headless: true, args: ['--no-sandbox'] })
const base = process.env.GULU_UI_TEST_URL || 'http://127.0.0.1:5186'
const emptyPage = { list: [], total: 0, page: 1, page_size: 10 }
const columnID = '000000000000000000000001'
const articleID = '000000000000000000000002'
const legacyText = '&copy;\n$x$\n::: tip\n# literal heading'
const column = { id: columnID, name: '历史专栏', slug: 'legacy', description: legacyText, cover: '', kind: 'tutorial', progress: 'ongoing', status: 'draft', sort_order: 0 }
const article = { id: articleID, title: '原文章', slug: 'original', content: '原正文', status: 'draft', tags: [] }
const writes = [], errors = []
let uploadCount = 0, failUpload = false, pendingUpload = null
try {
  const context = await browser.newContext({ viewport: { width: 1440, height: 1000 }, reducedMotion: 'reduce' })
  await context.addInitScript(() => localStorage.setItem('blog-auth', JSON.stringify({ username: 'ui-test', nickname: '验收管理员', avatar: '' })))
  await context.route('https://**', route => route.abort())
  await context.route('**/uploads/editor-test.png', route => route.fulfill({ contentType: 'image/png', body: Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+aV1sAAAAASUVORK5CYII=', 'base64') }))
  await context.route(`${base}/api/**`, async route => {
    const request = route.request(), path = new URL(request.url()).pathname
    const write = request.method() === 'PUT' || request.method() === 'POST'
    let data = []
    if (path === '/api/admin/upload-policy') data = { image_max_size: 5242880, video_max_size: 104857600, image_formats: ['jpg', 'jpeg', 'png', 'gif', 'webp'] }
    else if (path === '/api/admin/upload') {
      uploadCount++
      if (pendingUpload) await pendingUpload
      if (failUpload) { failUpload = false; return route.fulfill({ status: 503, json: { code: 50000, message: '图片上传失败验收' } }) }
      data = { url: '/uploads/editor-test.png' }
    } else if (path === '/api/admin/columns' || path === '/api/admin/articles' || path === '/api/admin/tags') data = emptyPage
    else if (path === `/api/admin/columns/${columnID}/articles`) data = { ...emptyPage, article_ids: [], revision: 1 }
    else if (path === `/api/admin/columns/${columnID}`) {
      if (write) { writes.push({ path, body: request.postDataJSON() }); Object.assign(column, request.postDataJSON()) }
      data = column
    } else if (path === `/api/admin/articles/${articleID}`) {
      if (write) writes.push({ path, body: request.postDataJSON() })
      data = article
    } else if (path.includes('config')) data = {}
    return route.fulfill({ json: { code: 0, data, message: 'ok' } })
  })
  const page = await context.newPage()
  page.on('pageerror', error => errors.push(error.message))
  const go = path => page.goto(`${base}${path}`, { waitUntil: 'domcontentloaded' })
  let originalToolbar
  for (const [path, label] of [[`/admin/articles/${articleID}/edit`, '文章正文'], ['/admin/columns/new', '专栏介绍']]) {
    await go(path)
    const input = page.getByRole('textbox', { name: label, exact: true })
    await input.waitFor({ timeout: 10000 }).catch(async error => { console.error({ url: page.url(), errors, body: await page.locator('body').innerText() }); throw error })
    if (label === '文章正文') await page.waitForFunction(() => document.querySelector('textarea[aria-label="文章正文"]').value === '原正文')
    const toolbar = page.getByRole('group', { name: 'Markdown 格式', exact: true })
    await toolbar.waitFor()
    const names = await toolbar.locator('button').evaluateAll(buttons => buttons.map(b => b.getAttribute('aria-label') || b.textContent.trim()))
    if (!originalToolbar) originalToolbar = names
    else assert.deepEqual(names, originalToolbar, 'article and column use the same full toolbar')
    for (const name of ['表格', '图片', '公式', '容器', 'Mermaid', '插入表情']) assert.ok(names.includes(name), name)
    await input.fill('第一行\n最后一行')
    await toolbar.getByRole('button', { name: '标题', exact: true }).click()
    await toolbar.getByRole('button', { name: 'H2', exact: true }).click()
    assert.equal(await input.inputValue(), '第一行\n## 最后一行')
    await input.fill('粗体文字')
    await input.press('ControlOrMeta+a')
    await input.press('ControlOrMeta+b')
    assert.equal(await input.inputValue(), '**粗体文字**')
    await page.getByRole('region', { name: `${label}预览`, exact: true }).locator('strong', { hasText: '粗体文字' }).waitFor()
    await input.fill('先写一段')
    await page.waitForTimeout(600)
    await input.fill('后写一段')
    await page.waitForTimeout(600)
    await toolbar.getByRole('button', { name: '撤销 Ctrl+Z', exact: true }).click()
    assert.equal(await input.inputValue(), '先写一段')
    await toolbar.getByRole('button', { name: '重做 Ctrl+Shift+Z', exact: true }).click()
    assert.equal(await input.inputValue(), '后写一段')
    await input.fill('')
    await toolbar.getByRole('button', { name: '公式', exact: true }).click()
    await toolbar.getByRole('button', { name: '行内公式', exact: true }).click()
    assert.equal(await input.inputValue(), '$x^2$')
    await input.fill('')
    const chooserPromise = page.waitForEvent('filechooser')
    await toolbar.getByRole('button', { name: '图片', exact: true }).click()
    await (await chooserPromise).setFiles({ name: 'test.png', mimeType: 'image/png', buffer: Buffer.from('test') })
    await page.waitForFunction(label => document.querySelector(`textarea[aria-label="${label}"]`).value.includes('![test.png](/uploads/editor-test.png)'), label)
    await input.fill('图片之前')
    await input.evaluate(element => {
      element.focus(); element.setSelectionRange(element.value.length, element.value.length)
      const transfer = new DataTransfer()
      transfer.items.add(new File(['image'], 'pasted.png', { type: 'image/png' }))
      element.dispatchEvent(new ClipboardEvent('paste', { clipboardData: transfer, bubbles: true, cancelable: true }))
    })
    await page.waitForFunction(label => document.querySelector(`textarea[aria-label="${label}"]`).value.includes('![pasted.png](/uploads/editor-test.png)'), label)
    const previousUploads = uploadCount
    await page.locator('input[placeholder$="名称…"], input[placeholder="文章标题…"]').first().evaluate(element => {
      const transfer = new DataTransfer(); transfer.items.add(new File(['image'], 'outside.png', { type: 'image/png' }))
      element.dispatchEvent(new ClipboardEvent('paste', { clipboardData: transfer, bubbles: true, cancelable: true }))
    })
    await page.waitForTimeout(100)
    assert.equal(uploadCount, previousUploads, 'paste outside the editor must not change its content')
    await input.fill('上传失败保留')
    failUpload = true
    await page.getByLabel('上传 Markdown 图片', { exact: true }).setInputFiles({ name: 'retry.png', mimeType: 'image/png', buffer: Buffer.from('test') })
    await page.getByText('图片上传失败验收', { exact: true }).first().waitFor()
    assert.equal(await input.inputValue(), '上传失败保留')
    await page.getByLabel('上传 Markdown 图片', { exact: true }).setInputFiles({ name: 'retry.png', mimeType: 'image/png', buffer: Buffer.from('test') })
    await page.waitForFunction(label => document.querySelector(`textarea[aria-label="${label}"]`).value.includes('![retry.png]'), label)
    let releaseUpload
    pendingUpload = new Promise(resolve => { releaseUpload = resolve })
    await page.getByLabel('上传 Markdown 图片', { exact: true }).setInputFiles({ name: 'pending.png', mimeType: 'image/png', buffer: Buffer.from('test') })
    const saveAction = page.getByRole('button', { name: label === '文章正文' ? '存草稿' : '创建专栏', exact: true })
    await page.waitForFunction(name => Array.from(document.querySelectorAll('button')).some(button => button.textContent.trim() === name && button.disabled), label === '文章正文' ? '存草稿' : '创建专栏', { timeout: 3000 })
    assert.equal(await saveAction.isDisabled(), true, 'saving waits for image upload')
    if (label === '文章正文') {
      const previousWrites = writes.length
      await input.press('ControlOrMeta+s')
      await page.waitForTimeout(100)
      assert.equal(writes.length, previousWrites, 'Ctrl+S must also wait for images')
    }
    releaseUpload()
    pendingUpload = null
    await page.waitForFunction(label => document.querySelector(`textarea[aria-label="${label}"]`).value.includes('![pending.png]'), label)
    assert.equal(await saveAction.isDisabled(), false, 'saving resumes when upload completes')
    if (label === '文章正文') {
      await input.fill('## 保存共享编辑器正文')
      await input.press('ControlOrMeta+s')
      await page.getByText('已保存', { exact: true }).first().waitFor()
      assert.ok(page.url().endsWith(`/admin/articles/${articleID}/edit`))
      assert.equal(writes.at(-1).body.content, '## 保存共享编辑器正文')
    } else {
      assert.equal(await input.getAttribute('maxlength'), '4000')
      await page.setViewportSize({ width: 390, height: 844 })
      await page.getByRole('button', { name: '收起侧栏', exact: true }).click()
      await page.waitForFunction(() => document.documentElement.scrollWidth <= innerWidth)
      await toolbar.getByRole('button', { name: '标题', exact: true }).click()
      await toolbar.getByRole('button', { name: 'H2', exact: true }).click()
      await page.screenshot({ path: process.env.GULU_UI_SCREENSHOT_DIR ? `${process.env.GULU_UI_SCREENSHOT_DIR}/editor-mobile.png` : '/tmp/gulu-columns-shared-editor-mobile.png', fullPage: true })
    }
  }
  await page.setViewportSize({ width: 1440, height: 1000 })
  await go(`/admin/columns/${columnID}/edit`)
  const legacyInput = page.getByRole('textbox', { name: '专栏介绍', exact: true })
  await page.waitForFunction(text => document.querySelector('textarea[aria-label="专栏介绍"]')?.value === text, legacyText)
  assert.equal(await page.getByRole('group', { name: 'Markdown 格式', exact: true }).count(), 0)
  assert.equal(await page.getByRole('region', { name: '专栏介绍预览' }).locator('p').textContent(), legacyText)
  await page.getByLabel('专栏名称', { exact: true }).fill('仅改历史专栏名称')
  await page.getByRole('button', { name: '保存专栏信息', exact: true }).click()
  await page.getByText('专栏信息已保存', { exact: true }).first().waitFor()
  assert.equal(writes.at(-1).body.description, legacyText)
  assert.equal(writes.at(-1).body.description_format, 'text')
  await page.getByRole('button', { name: '使用 Markdown', exact: true }).click()
  await legacyInput.fill('## 明确转换')
  await page.getByRole('region', { name: '专栏介绍预览' }).getByRole('heading', { name: /^明确转换/ }).waitFor()
  await page.getByRole('button', { name: '保存专栏信息', exact: true }).click()
  await page.waitForFunction(() => !document.querySelector('button[type="submit"]').disabled)
  assert.equal(writes.at(-1).body.description_format, 'markdown')
  await go('/admin/columns')
  const heading = page.getByRole('heading', { name: '还没有专栏', exact: true })
  await heading.waitFor()
  const assertCentered = async () => {
    const metrics = await heading.evaluate(element => {
      const description = element.nextElementSibling.getBoundingClientRect(), title = element.getBoundingClientRect(), card = element.closest('.card').getBoundingClientRect()
      const left = Math.min(title.left, description.left), right = Math.max(title.right, description.right)
      return { textMid: (left + right) / 2, cardMid: card.left + card.width / 2 }
    })
    assert.ok(Math.abs(metrics.textMid - metrics.cardMid) <= 2, `empty text block is centered: ${JSON.stringify(metrics)}`)
  }
  await assertCentered()
  await page.setViewportSize({ width: 390, height: 844 })
  await assertCentered()
  await page.evaluate(() => document.documentElement.classList.add('dark'))
  await assertCentered()
  assert.deepEqual(errors, [])
  console.log('PASS shared full toolbar, heading, shortcuts, preview, undo/redo, images, paste scope, upload failure/retry, article save, legacy compatibility, 390px layout, centered empty state in both themes')
} finally { await browser.close() }
