const { chromium } = await import(process.env.GULU_PLAYWRIGHT_MODULE || 'playwright-core')
import assert from 'node:assert/strict'
import fs from 'node:fs/promises'
const browser = await chromium.launch({executablePath:process.env.GULU_CHROMIUM_EXECUTABLE || undefined,headless:true,args:['--no-sandbox']})
try {
 const context = await browser.newContext({viewport:{width:1440,height:1000},reducedMotion:'reduce'})
 const page = await context.newPage();page.setDefaultTimeout(12000)
 const errors=[];page.on('pageerror',e=>errors.push(e.message))
 await page.goto('http://127.0.0.1:5186/article/chapter-34?column=go-blog', { waitUntil: 'domcontentloaded' })
 await page.locator('input[type="password"]').fill('columns-test')
 await page.getByRole('button',{name:'解锁文章',exact:true}).click()
 await page.getByRole('heading',{name:/^准备环境/}).waitFor()
 await page.getByRole('navigation',{name:'专栏阅读导航'}).waitFor()
 assert.equal(await page.getByRole('combobox',{name:'所属专栏',exact:true}).count(),0)
 assert.equal(await page.getByRole('navigation',{name:'返回导航'}).count(),0)
 assert.equal(await page.getByRole('heading',{name:/^准备环境/}).isVisible(),true)
 console.log('PASS unlocked article keeps column reading navigation without a membership dropdown')

 // Hold an actual successful password response while navigating within the SPA.
 await page.goto('http://127.0.0.1:5186/article/chapter-34?column=engineering', { waitUntil: 'domcontentloaded' })
 let release, held
 const gate=new Promise(resolve=>{release=resolve})
 const started=new Promise(resolve=>{held=resolve})
 await page.route('**/api/articles/chapter-34/verify',async route=>{const response=await route.fetch();held();await gate;await route.fulfill({response})})
 await page.locator('input[type="password"]').fill('columns-test')
 await page.getByRole('button',{name:'解锁文章',exact:true}).click()
 await started
 await page.getByRole('link',{name:/环境与项目初始化/}).first().click()
 await page.getByRole('heading',{name:'环境与项目初始化',exact:true}).waitFor()
 const finished=page.waitForEvent('requestfinished',r=>r.url().endsWith('/chapter-34/verify'))
 release();await finished
 await page.evaluate(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r))))
 assert.equal(await page.locator('h1').textContent(),'环境与项目初始化','late unlock response overwrote the new article')
 await page.unroute('**/api/articles/chapter-34/verify')
 console.log('PASS late password response cannot overwrite another article')

 const fixture=JSON.parse(await fs.readFile(process.env.GULU_COLUMNS_FIXTURE_FILE || '/tmp/gulu-columns-fixture.json','utf8'))
 await context.addCookies([{name:'access_token',value:fixture.token,url:'http://127.0.0.1:5186',httpOnly:true}])
 await context.addInitScript(()=>localStorage.setItem('blog-auth',JSON.stringify({username:'columns-test',nickname:'验收管理员',avatar:''})))
 const failPattern=`**/api/admin/columns/${fixture.collection}/articles/*`
 await page.route(failPattern,route=>route.fulfill({status:503,contentType:'application/json',body:JSON.stringify({code:50000,message:'注入关联失败',data:null})}))
 let creates=0,updates=0
 page.on('request',r=>{if(r.method()==='POST'&&r.url().endsWith('/api/admin/articles'))creates++;if(r.method()==='PUT'&&/\/api\/admin\/articles\/[a-f0-9]+$/.test(r.url()))updates++})
 await page.goto('http://127.0.0.1:5186/admin/articles/new', { waitUntil: 'domcontentloaded' })
 await page.getByPlaceholder('文章标题…').fill(`浏览器关联重试 ${Date.now()}`)
 await page.locator('textarea').first().fill('# 专栏关联验收\n\n正文保存成功后，失败关联应可独立重试。')
 const columnSelect = page.getByRole('combobox',{name:'搜索并选择所属专栏',exact:true})
 for (const name of ['从零搭建 Go 博客', '工程实践手记']) {
  await columnSelect.fill(name)
  await page.getByRole('option').filter({hasText:name}).click()
 }
 await columnSelect.press('Escape')
 await page.getByRole('button',{name:'发布',exact:true}).click()
 await page.waitForURL(/\/admin\/articles\/[a-f0-9]+\/edit/)
 await page.getByText(/文章已保存，.*个专栏尚未更新/).first().waitFor()
 const id=page.url().match(/articles\/([a-f0-9]+)\/edit/)[1]
 await page.unroute(failPattern)
 await page.getByRole('button',{name:'重试专栏关联',exact:true}).click()
 await page.getByText('专栏关联已保存',{exact:true}).first().waitFor()
 assert.equal(creates,1);assert.equal(updates,0)
 const associations=(await(await context.request.get(`http://127.0.0.1:5186/api/admin/articles/${id}/columns`)).json()).data
 assert.equal(associations.length,2)
 console.log('PASS new article partial failure retries relations only, one real article creation')
 await page.route(`**/api/admin/articles/${id}/columns`,route=>route.fulfill({status:503,contentType:'application/json',body:JSON.stringify({code:50000,message:'读取失败',data:null})}))
 await page.evaluate(({ id, column }) => localStorage.setItem(`blog-column-draft-${id}`, JSON.stringify({ column_ids: [column] })), { id, column: fixture.tutorial })
 await page.reload()
 await page.getByText(/文章仍可保存/).waitFor()
 await page.getByRole('button',{name:'发布',exact:true}).click()
 await page.waitForURL('**/admin/articles')
 await page.unroute(`**/api/admin/articles/${id}/columns`)
 const preserved=(await(await context.request.get(`http://127.0.0.1:5186/api/admin/articles/${id}/columns`)).json()).data
 assert.equal(preserved.length,2)
 assert.deepEqual(await page.evaluate(id => JSON.parse(localStorage.getItem(`blog-column-draft-${id}`)), id), { column_ids: [fixture.tutorial] }, 'body-only save must preserve unread pending membership draft')
 console.log('PASS unread membership fallback saves body without clearing server relationships')
 assert.deepEqual(errors,[])
 console.log('PASS resilience scenarios without page errors')
} finally {await browser.close()}
