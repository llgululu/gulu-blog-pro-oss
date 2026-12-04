const { chromium } = await import(process.env.GULU_PLAYWRIGHT_MODULE || 'playwright-core')
import fs from 'node:fs/promises'
import assert from 'node:assert/strict'
const browser = await chromium.launch({ executablePath:process.env.GULU_CHROMIUM_EXECUTABLE || undefined, headless:true, args:['--no-sandbox'] })
try {
  const context = await browser.newContext()
  const fixture = JSON.parse(await fs.readFile(process.env.GULU_COLUMNS_FIXTURE_FILE || '/tmp/gulu-columns-fixture.json','utf8'))
  await context.addCookies([{ name:'access_token',value:fixture.token,url:'http://127.0.0.1:5186',httpOnly:true }])
  await context.addInitScript(() => localStorage.setItem('blog-auth',JSON.stringify({username:'columns-test',nickname:'验收管理员',avatar:''})))
  const before = (await (await context.request.get('http://127.0.0.1:5186/api/articles/chapter-34')).json()).data
  assert.equal(before.is_encrypted,true)
  const page = await context.newPage()
  const loaded = page.waitForResponse(r=>r.url().endsWith(`/api/admin/articles/${before.id}`)&&r.request().method()==='GET')
  await page.goto(`http://127.0.0.1:5186/admin/articles/${before.id}/edit`, { waitUntil: 'domcontentloaded' })
  await loaded
  await page.getByPlaceholder('文章标题…').waitFor()
  await page.getByRole('button',{name:'发布',exact:true}).click()
  await page.waitForURL('**/admin/articles')
  const after = (await (await context.request.get('http://127.0.0.1:5186/api/articles/chapter-34')).json()).data
  assert.equal(after.is_encrypted,true,'saving an encrypted article with an empty password field must preserve protection')
  console.log('PASS encrypted existing article stays protected on manual save')
} finally { await browser.close() }
