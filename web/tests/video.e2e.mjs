// Browser coverage uses the actual editor, renderer and media-library pages;
// only API/storage boundaries are intercepted.
import assert from 'node:assert/strict'
const { chromium } = await import(process.env.GULU_PLAYWRIGHT_MODULE || 'playwright-core')
const browser = await chromium.launch({ executablePath: process.env.GULU_CHROMIUM_EXECUTABLE || undefined, headless: true, args: ['--no-sandbox'] })
const base = process.env.GULU_UI_TEST_URL || 'http://127.0.0.1:5178'
const id = '000000000000000000000002'
const article = { id, title: '视频测试文章', slug: 'video-test', summary: '', content: '原正文', status: 'draft', tags: [], category: null, cover: '', like_count: 0, comment_count: 0, view_count: 0, is_encrypted: false, created_at: '2026-10-22T00:00:00Z', updated_at: '2026-10-22T00:00:00Z' }
const pagination = { list: [], total: 0, page: 1, page_size: 20 }
let failUpload = false, releaseUpload, pendingUpload = null, writes = 0
const errors = []
try {
  const context = await browser.newContext({ viewport: { width: 1440, height: 1000 }, reducedMotion: 'reduce' })
  await context.addInitScript(() => localStorage.setItem('blog-auth', JSON.stringify({ username: 'ui-test', nickname: '验收管理员', avatar: '' })))
  const fixturePage = await context.newPage()
  const bytes = await fixturePage.evaluate(async () => {
    const canvas = document.createElement('canvas'); canvas.width = 320; canvas.height = 180
    const ctx = canvas.getContext('2d'); ctx.fillStyle = '#286478'; ctx.fillRect(0, 0, 320, 180)
    const stream = canvas.captureStream(10), recorder = new MediaRecorder(stream, { mimeType: 'video/webm' }), chunks = []
    const done = new Promise(resolve => { recorder.ondataavailable = event => chunks.push(event.data); recorder.onstop = resolve })
    recorder.start(); const frames = setInterval(() => { ctx.fillStyle = `hsl(${Date.now() % 360}, 40%, 40%)`; ctx.fillRect(0, 0, 320, 180) }, 50); await new Promise(resolve => setTimeout(resolve, 1000)); clearInterval(frames); recorder.stop(); await done
    stream.getTracks().forEach(track => track.stop())
    return Array.from(new Uint8Array(await new Blob(chunks).arrayBuffer()))
  })
  await fixturePage.close()
  const video = Buffer.from(bytes)
  await context.route('https://**', route => route.abort())
  await context.route('**/uploads/*.webm', route => route.fulfill({ contentType: 'video/webm', body: video }))
  await context.route(`${base}/api/**`, async route => {
    const path = new URL(route.request().url()).pathname
    let data = []
    if (path === '/api/admin/upload-policy') data = { image_max_size: 5242880, video_max_size: 104857600, image_formats: ['jpg', 'jpeg', 'png', 'gif', 'webp'] }
    else if (path === '/api/admin/upload') {
      if (pendingUpload) await pendingUpload
      if (failUpload) { failUpload = false; return route.fulfill({ status: 503, json: { code: 50000, message: '视频上传失败，请重试' } }) }
      data = { url: '/uploads/uploaded.webm', original_name: 'demo.webm', size: video.length, format: 'webm', width: 0, height: 0 }
    } else if (path === `/api/admin/articles/${id}`) {
      if (route.request().method() === 'PUT') { Object.assign(article, route.request().postDataJSON()); writes++ }
      data = article
    } else if (path === '/api/articles/video-test') data = article
    else if (path === '/api/admin/media') data = { ...pagination, total: 2, list: [{ id: 'video', url: '/uploads/uploaded.webm', original_name: 'demo.webm', format: 'webm', size: video.length, width: 0, height: 0 }, { id: 'external', url: 'https://cdn.example.com/demo.webm', original_name: 'external.webm', format: 'webm', size: video.length, width: 0, height: 0 }] }
    else if (['/api/admin/articles', '/api/admin/tags', '/api/admin/columns', '/api/comments'].includes(path)) data = pagination
    else if (path.includes('config')) data = {}
    return route.fulfill({ json: { code: 0, data, message: 'ok' } })
  })
  const page = await context.newPage()
  page.on('pageerror', error => errors.push(error.message))
  page.setDefaultTimeout(12000)
  await page.goto(`${base}/admin/articles/${id}/edit`)
  const editor = page.getByRole('textbox', { name: '文章正文', exact: true })
  await editor.waitFor()
  const open = () => page.getByRole('button', { name: '插入视频', exact: true }).first().click()
  const dialog = page.getByRole('dialog', { name: '插入视频', exact: true })
  await open()
  await page.screenshot({ path: '/tmp/gulu-video-editor-dialog.png' })
  await dialog.getByLabel('视频直链', { exact: true }).fill('javascript:alert(1)')
  await dialog.getByRole('button', { name: '插入视频', exact: true }).click()
  await dialog.getByRole('alert').waitFor()
  assert.equal(await editor.innerText(), '原正文')
  await dialog.getByLabel('视频直链', { exact: true }).fill('/uploads/direct.webm')
  await dialog.getByRole('button', { name: '插入视频', exact: true }).click()
  const preview = page.getByRole('region', { name: '文章正文预览', exact: true })
  await preview.locator('video').waitFor()
  await preview.locator('video').evaluate(async element => { await element.play(); element.pause() })
  assert.ok((await editor.innerText()).includes('/uploads/direct.webm'))
  await open()
  failUpload = true
  await dialog.getByLabel('上传 Markdown 视频', { exact: true }).setInputFiles({ name: 'demo.webm', mimeType: 'video/webm', buffer: video })
  await dialog.getByRole('alert').filter({ hasText: '视频上传失败' }).waitFor()
  assert.ok(!(await editor.innerText()).includes('uploaded.webm'))
  pendingUpload = new Promise(resolve => { releaseUpload = resolve })
  await dialog.getByLabel('上传 Markdown 视频', { exact: true }).setInputFiles({ name: 'demo.webm', mimeType: 'video/webm', buffer: video })
  await dialog.getByRole('button', { name: '取消上传', exact: true }).waitFor()
  assert.equal(await page.getByRole('button', { name: '存草稿', exact: true }).isDisabled(), true)
  releaseUpload(); pendingUpload = null
  await dialog.waitFor({ state: 'hidden' })
  assert.ok((await editor.innerText()).includes('/uploads/uploaded.webm'))
  const saved = page.waitForResponse(response => response.url().endsWith(`/api/admin/articles/${id}`) && response.request().method() === 'PUT')
  await page.getByRole('button', { name: '存草稿', exact: true }).click()
  await saved
  assert.ok(writes > 0 && article.content.includes('```video'))
  await page.reload(); await editor.waitFor(); assert.ok((await editor.innerText()).includes('uploaded.webm'))
  // Cancellation must release the save barrier without inserting a stale result.
  const beforeCancel = await editor.innerText()
  await open()
  pendingUpload = new Promise(resolve => { releaseUpload = resolve })
  await dialog.getByLabel('上传 Markdown 视频', { exact: true }).setInputFiles({ name: 'cancel.webm', mimeType: 'video/webm', buffer: video })
  await dialog.getByRole('button', { name: '取消上传', exact: true }).click()
  await dialog.getByRole('button', { name: '上传本地视频', exact: true }).waitFor()
  assert.equal(await page.getByRole('button', { name: '存草稿', exact: true }).isDisabled(), false)
  releaseUpload(); pendingUpload = null
  assert.equal(await editor.innerText(), beforeCancel)
  await page.keyboard.press('Escape'); await dialog.waitFor({ state: 'hidden' })
  assert.equal(await page.getByRole('button', { name: '插入视频', exact: true }).first().evaluate(el => el === document.activeElement), true)
  await page.goto(`${base}/article/video-test`)
  await page.locator('.blog-markdown video').first().waitFor()
  assert.equal(await page.locator('.blog-markdown video').count(), 2)
  for (const width of [1440, 390]) {
    await page.setViewportSize({ width, height: 844 })
    assert.ok(await page.locator('.blog-markdown video').first().evaluate(el => el.getBoundingClientRect().width <= document.documentElement.clientWidth))
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth))
  }
  await page.screenshot({ path: '/tmp/gulu-video-article-mobile.png', fullPage: true })
  await page.goto(`${base}/admin/media`)
  await page.getByRole('button', { name: '上传媒体', exact: true }).waitFor()
  assert.equal(await page.locator('video').count(), 2)
  assert.equal(await page.locator('video[src="https://cdn.example.com/demo.webm"]').count(), 1)
  assert.equal(await page.locator('video[controls]').count(), 0, 'library cards cannot play videos')
  const videoCard = page.getByRole('button', { name: '预览视频：demo.webm', exact: true })
  await videoCard.click()
  const videoPreview = page.getByRole('dialog', { name: 'demo.webm', exact: true })
  await videoPreview.waitFor()
  assert.equal(await videoPreview.getByRole('button', { name: '关闭弹窗', exact: true }).isEnabled(), true, 'video preview is dismissible by default')
  const previewPlayer = videoPreview.locator('video[controls]')
  await previewPlayer.evaluate(async element => { await element.play(); element.pause() })
  const previewBounds = await videoPreview.boundingBox()
  assert.ok(previewBounds && previewBounds.width >= 388 && previewBounds.height >= 842, 'video preview fills the viewport')
  await page.keyboard.press('Escape')
  await videoPreview.waitFor({ state: 'hidden' })
  assert.equal(await page.locator('video[controls]').count(), 0, 'closing the preview removes its player')
  assert.equal(await videoCard.evaluate(element => element === document.activeElement), true)
  // The same card must reopen after Escape, even across repeated cycles.
  for (let cycle = 0; cycle < 2; cycle++) {
    await videoCard.click()
    await videoPreview.waitFor()
    await page.keyboard.press('Escape')
    await videoPreview.waitFor({ state: 'hidden' })
    assert.equal(await page.locator('video[controls]').count(), 0)
  }
  await videoCard.click()
  await videoPreview.waitFor()
  // Exercise a native close event independently of the controlled cancel path.
  await videoPreview.evaluate(element => element.close())
  await videoPreview.waitFor({ state: 'hidden' })
  await page.waitForFunction(() => document.querySelectorAll('video[controls]').length === 0)
  await videoCard.click()
  await videoPreview.waitFor()
  await videoPreview.getByRole('button', { name: '关闭弹窗', exact: true }).click()
  await videoPreview.waitFor({ state: 'hidden' })
  assert.equal(await page.locator('video[controls]').count(), 0, 'close button releases the preview player')
  await page.getByRole('button', { name: '上传媒体', exact: true }).click()
  await page.getByRole('dialog', { name: '上传媒体', exact: true }).waitFor()
  await page.getByRole('dialog', { name: '上传媒体', exact: true }).locator('input[type="file"]').setInputFiles({ name: 'demo.webm', mimeType: 'video/webm', buffer: video })
  await page.getByRole('button', { name: '开始上传', exact: false }).click()
  await page.getByText('成功 1', { exact: true }).waitFor()
  assert.deepEqual(errors, [])
  console.log('PASS video links, real WebM playback, upload failure/retry/cancel, keyboard focus, save barrier, persisted content, frontend playback, 390px layout and media-library upload')
} finally { releaseUpload?.(); await browser.close() }
