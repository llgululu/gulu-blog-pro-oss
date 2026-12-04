// Isolated browser coverage for the production canvas controller and stylesheet.
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import ts from 'typescript'
import { parse, compileScript } from '@vue/compiler-sfc'
const { chromium } = await import(process.env.GULU_PLAYWRIGHT_MODULE || 'playwright-core')
const source = await readFile(new URL('../src/utils/mermaid-canvas.ts', import.meta.url), 'utf8')
const controller = ts.transpileModule(source, { compilerOptions: { target: ts.ScriptTarget.ES2020, module: ts.ModuleKind.ESNext } }).outputText.replace('export function bindMermaidCanvas', 'function bindMermaidCanvas')
const css = await readFile(new URL('../src/styles/markdown.css', import.meta.url), 'utf8')
const browser = await chromium.launch({ executablePath: process.env.GULU_CHROMIUM_EXECUTABLE || undefined, headless: true, args: ['--no-sandbox'] })
try {
  const page = await browser.newPage({ viewport: { width: 1000, height: 900 } })
  const errors = []
  page.on('pageerror', e => errors.push(e.message))
  await page.setContent(`<style>${css}</style><div class="prose-blog" style="width:700px;max-width:100%"><div class="mermaid-diagram"><div class="mermaid-viewport" tabindex="0" role="region" aria-label="图表画布"><div class="mermaid-preview" data-width="2000" data-height="1600"><svg viewBox="0 0 2000 1600" style="width:2000px;height:1600px"><rect width="2000" height="1600" fill="teal" /></svg></div></div><div class="mermaid-toolbar"><button data-canvas-action="out">缩小</button><button data-canvas-action="in">放大</button><output class="mermaid-scale"></output><button aria-label="查看大图">查看</button></div></div></div>`)
  await page.addScriptTag({ content: `${controller}\nwindow.disposeCanvas = bindMermaidCanvas(document.querySelector('.mermaid-diagram'));` })
  const viewport = page.locator('.mermaid-viewport')
  const measure = () => page.evaluate(() => {
    const v = document.querySelector('.mermaid-viewport'), svg = v.querySelector('svg')
    const box = v.getBoundingClientRect(), image = svg.getBoundingClientRect()
    return { width: v.clientWidth, height: v.clientHeight, scrollWidth: v.scrollWidth, scrollHeight: v.scrollHeight, x: image.x - box.x, y: image.y - box.y, imageWidth: image.width, imageHeight: image.height, transform: v.querySelector('.mermaid-preview').style.transform }
  })
  assert.deepEqual(errors, [], 'controller initializes without browser errors')
  await page.waitForFunction(() => document.querySelector('.mermaid-preview').style.transform, null, { timeout: 2000 })
  let fit = await measure()
  assert.ok(fit.imageWidth <= fit.width && fit.imageHeight <= fit.height, 'initial view fits the complete large diagram')
  assert.equal(await viewport.evaluate(el => getComputedStyle(el).overflow), 'hidden')
  // Drag must work immediately after initial fit, before any zoom.
  const initialBounds = await viewport.boundingBox()
  await page.mouse.move(initialBounds.x + initialBounds.width / 2, initialBounds.y + initialBounds.height / 2)
  await page.mouse.down()
  await page.mouse.move(initialBounds.x + initialBounds.width / 2 + 50, initialBounds.y + initialBounds.height / 2 + 35)
  await page.mouse.up()
  const fittedDrag = await measure()
  assert.ok(Math.abs(fittedDrag.x - fit.x - 50) < 2 && Math.abs(fittedDrag.y - fit.y - 35) < 2, 'initially fitted diagram pans freely in both directions')
  await viewport.focus(); await page.keyboard.press('0')
  await viewport.focus(); await page.keyboard.press('1')
  assert.equal(Math.round((await measure()).imageWidth), 2000)
  const before = await measure(), bounds = await viewport.boundingBox()
  await page.mouse.move(bounds.x + bounds.width / 2, bounds.y + bounds.height / 2)
  await page.mouse.down(); await page.mouse.move(bounds.x + bounds.width / 2 + 60, bounds.y + bounds.height / 2 + 40); await page.mouse.up()
  const dragged = await measure()
  assert.ok(Math.abs(dragged.x - before.x - 60) < 2 && Math.abs(dragged.y - before.y - 40) < 2, 'pointer drag pans the diagram')
  await viewport.focus(); await page.keyboard.press('ArrowLeft')
  assert.ok((await measure()).x < dragged.x, 'keyboard pans without dragging')
  await page.keyboard.press('+')
  assert.ok((await measure()).imageWidth > dragged.imageWidth, 'keyboard zoom')
  await viewport.dblclick()
  fit = await measure(); assert.ok(fit.imageWidth <= fit.width && fit.imageHeight <= fit.height)
  const unchanged = fit.transform
  await page.mouse.wheel(0, -100)
  assert.equal((await measure()).transform, unchanged, 'ordinary wheel remains available for article scrolling')
  await page.setViewportSize({ width: 390, height: 844 })
  await page.waitForTimeout(100)
  fit = await measure(); assert.ok(fit.imageWidth <= fit.width && fit.imageHeight <= fit.height, 'fit follows narrow container')
  await page.evaluate(() => {
    const v = document.querySelector('.mermaid-viewport')
    v.dispatchEvent(new PointerEvent('pointerdown', { pointerId: 10, pointerType: 'touch', clientX: 120, clientY: 100, bubbles: true }))
    v.dispatchEvent(new PointerEvent('pointerdown', { pointerId: 11, pointerType: 'touch', clientX: 220, clientY: 100, bubbles: true }))
    v.dispatchEvent(new PointerEvent('pointermove', { pointerId: 11, pointerType: 'touch', clientX: 300, clientY: 100, bubbles: true }))
    for (const pointerId of [10, 11]) v.dispatchEvent(new PointerEvent('pointerup', { pointerId, pointerType: 'touch', bubbles: true }))
  })
  assert.ok((await measure()).imageWidth > fit.imageWidth, 'two touch pointers zoom the canvas')
  await page.evaluate(() => window.disposeCanvas())
  const disposed = (await measure()).transform
  await page.getByRole('button', { name: '放大', exact: true }).click()
  assert.equal((await measure()).transform, disposed, 'dispose removes event handlers')
  assert.deepEqual(errors, [])
  // Mount the actual renderer with deterministic Mermaid and gallery adapters.
  // This covers cached v-html, icon markup, and preserving the shared preview path.
  const rendererSource = await readFile(new URL('../src/components/common/MarkdownRenderer.vue', import.meta.url), 'utf8')
  const compiled = compileScript(parse(rendererSource).descriptor, { id: 'canvas-integration', inlineTemplate: true }).content
  const script = ts.transpileModule(compiled, { compilerOptions: { target: ts.ScriptTarget.ES2020, module: ts.ModuleKind.ESNext } }).outputText
    .replace(/import\s*\{([^}]+)\}\s*from\s*['"]vue['"];?/g, (_, names) => `const {${names.replace(/ as /g, ': ')}} = Vue;`)
    .replace(/^import .*?from ['"].*?['"];?$/gm, '')
    .replace('export default', 'window.TestRenderer =')
  const imageSource = await readFile(new URL('../src/utils/mermaid-image.ts', import.meta.url), 'utf8')
  const iconsSource = await readFile(new URL('../src/utils/icons.ts', import.meta.url), 'utf8')
  const helpers = ts.transpileModule(`${imageSource}\n${iconsSource}`, { compilerOptions: { target: ts.ScriptTarget.ES2020, module: ts.ModuleKind.ESNext } }).outputText.replace(/export /g, '')
  const integration = await browser.newPage({ viewport: { width: 1000, height: 900 } })
  const integrationErrors = []
  integration.on('pageerror', e => integrationErrors.push(e.message))
  await integration.setContent(`<style>:root{--bg-primary:white;--bg-secondary:#f5fafa;--border:#ccd;--text-secondary:#456;--radius-md:8px;--radius-sm:4px}*{box-sizing:border-box}${css}</style><div id="app" style="max-width:700px;margin:auto"></div>`)
  await integration.addScriptTag({ path: new URL('../node_modules/vue/dist/vue.global.js', import.meta.url).pathname })
  await integration.addScriptTag({ content: `${controller}\n${helpers}\n
    window.previewCalls = [];
    window.canvasTheme = Vue.reactive({isDark:false});
    const useThemeStore = () => window.canvasTheme;
    const revealChildren = () => {};
    const useImagePreview = () => ({open: (...args) => window.previewCalls.push(args), close: () => {}});
    const renderMarkdown = content => '<pre class="mermaid-src"><code>' + content + '</code></pre>';
    const renderMermaidDiagram = async () => '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 2000 1600"><rect width="2000" height="1600" fill="teal"/><text x="100" y="100" font-size="48">Mermaid diagram</text></svg>';
    ${script}
    window.documentState = Vue.reactive({content:'graph TD; A --> B', streaming:false});
    window.testApp = Vue.createApp({render: () => Vue.h(window.TestRenderer, {...window.documentState, animate:false})});
    window.testApp.mount('#app');` })
  const toolbar = integration.getByRole('group', { name: '图表 1操作', exact: true })
  await integration.locator('.mermaid-viewport').waitFor()
  assert.equal(await integration.locator('.mermaid-diagram [title]').count(), 0, 'canvas and controls have no native title tooltips')
  await toolbar.waitFor()
  assert.equal(await toolbar.getByRole('button').count(), 3, 'only the three requested icon controls')
  assert.equal(await toolbar.innerText(), '', 'controls use icons rather than text buttons')
  const frame = await integration.locator('.mermaid-diagram').boundingBox(), tools = await toolbar.boundingBox()
  assert.ok(tools.x > frame.x + frame.width / 2 && tools.y < frame.y + 30, 'icons sit at the upper right of the canvas')
  await integration.getByRole('button', { name: '查看大图：图表 1', exact: true }).click()
  const preview = await integration.evaluate(() => window.previewCalls)
  assert.equal(preview.length, 1)
  assert.equal(preview[0][1], 0)
  assert.ok(preview[0][0][0].src.startsWith('data:image/svg+xml'), 'view opens the original gallery image')
  // First visit to an uncached theme reuses the same pending v-html string.
  // The live DOM already contains a canvas that asynchronous rendering replaces.
  for (const dark of [true, false, true, false]) {
    await integration.evaluate(dark => { window.canvasTheme.isDark = dark }, dark)
    await integration.evaluate(() => Vue.nextTick())
    await integration.waitForTimeout(30)
    const canvas = integration.locator('.mermaid-viewport')
    const state = await canvas.evaluate(el => {
      const image = el.querySelector('svg').getBoundingClientRect()
      return { width: el.clientWidth, height: el.clientHeight, imageWidth: image.width, imageHeight: image.height }
    })
    assert.ok(state.imageWidth <= state.width && state.imageHeight <= state.height, 'theme switch keeps the full diagram fitted')
    const initial = await integration.locator('.mermaid-preview').getAttribute('style')
    await integration.getByRole('button', { name: '放大：图表 1', exact: true }).click()
    assert.notEqual(await integration.locator('.mermaid-preview').getAttribute('style'), initial, 'zoom survives theme switch')
    await canvas.dblclick()
    assert.equal(await integration.locator('.mermaid-preview').getAttribute('style'), initial, 'double click restores fit after theme switch')
  }
  for (const content of ['graph TD; B --> C', 'graph TD; A --> B']) {
    await integration.evaluate(content => { window.documentState.content = content }, content)
    await integration.waitForFunction(() => document.querySelector('.mermaid-preview')?.style.transform)
  }
  // Streaming transitions can produce identical cached HTML without replacing DOM.
  for (const streaming of [true, false, true, false]) {
    await integration.evaluate(streaming => { window.documentState.streaming = streaming }, streaming)
    await integration.evaluate(() => Vue.nextTick())
  }
  const oldTransform = await integration.locator('.mermaid-preview').getAttribute('style')
  await integration.getByRole('button', { name: '放大：图表 1', exact: true }).click()
  assert.notEqual(await integration.locator('.mermaid-preview').getAttribute('style'), oldTransform, 'cached rerenders rebind canvas controls')
  await integration.setViewportSize({ width: 390, height: 844 })
  await integration.waitForTimeout(100)
  assert.equal(await integration.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true)
  await integration.screenshot({ path: '/tmp/gulu-mermaid-canvas-mobile.png' })
  await integration.evaluate(() => window.testApp.unmount())
  assert.deepEqual(integrationErrors, [])
  console.log('PASS Mermaid canvas: fit, original size, drag, keyboard, page wheel, responsive resize, pinch, cleanup')
} finally { await browser.close() }
