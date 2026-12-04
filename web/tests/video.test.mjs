import { test } from 'node:test'
import assert from 'node:assert/strict'
import { build } from 'esbuild'
import { createRequire } from 'node:module'

const { outputFiles } = await build({ entryPoints: [new URL('../src/utils/markdown.ts', import.meta.url).pathname], bundle: true, write: false, platform: 'node', format: 'cjs' })
const module = { exports: {} }
new Function('require', 'module', 'exports', outputFiles[0].text)(createRequire(import.meta.url), module, module.exports)
const { renderMarkdown } = module.exports

test('video blocks render local and signed external sources with native controls only', () => {
  for (const url of ['/uploads/demo.mp4', 'https://cdn.example.com/stream?token=a&expires=42']) {
    const html = renderMarkdown('```video\n' + url + '\n```')
    assert.match(html, /<video\b/)
    assert.match(html, /controls/)
    assert.match(html, /playsinline/)
    assert.match(html, /preload="metadata"/)
    assert.doesNotMatch(html, /<a\b/)
    assert.ok(html.includes(url.replaceAll('&', '&amp;')))
    assert.doesNotMatch(html, /autoplay/)
  }
})
test('video blocks reject executable, malformed and multiline URLs without enabling raw HTML', () => {
  for (const url of ['javascript:alert(1)', 'data:video/mp4,x', '//evil.example/a.mp4', '/\\evil.example/a.mp4', 'https://', 'https://user:pass@example.com/a.mp4', 'https://example.com/a.mp4\nhttps://evil.example/b.mp4']) {
    assert.doesNotMatch(renderMarkdown('```video\n' + url + '\n```'), /<video\b/, url)
  }
  assert.doesNotMatch(renderMarkdown('<video src="x" onerror="alert(1)"></video>'), /<video\b/)
  assert.match(renderMarkdown('```js\nconst a = 1\n```'), /md-code/)
  assert.match(renderMarkdown('![photo](/uploads/a.png)'), /<img/)
})

test('editor and library validate format and separate image/video limits before uploading', async () => {
  const { mediaValidationError, videoMarkdown, isVideoFormat } = await import('../src/utils/media.ts')
  const policy = { image_max_size: 5242880, video_max_size: 104857600, image_formats: ['jpg', 'jpeg', 'png', 'gif', 'webp'] }
  assert.equal(mediaValidationError({ name: 'clip.MP4', size: 100 * 1024 * 1024 }, policy), '')
  assert.match(mediaValidationError({ name: 'clip.webm', size: 100 * 1024 * 1024 + 1 }, policy), /100MB/)
  assert.match(mediaValidationError({ name: 'photo.png', size: 5 * 1024 * 1024 + 1 }, policy), /5MB/)
  assert.equal(mediaValidationError({ name: 'large.webm', size: 150 * 1024 * 1024 }), '')
  assert.equal(mediaValidationError({ name: 'large.webm', size: 150 * 1024 * 1024 }, { ...policy, video_max_size: 209715200 }), '')
  assert.ok(mediaValidationError({ name: 'clip.mov', size: 1 }))
  assert.ok(mediaValidationError({ name: 'empty.webm', size: 0 }))
  assert.equal(isVideoFormat('WEBM'), true)
  assert.equal(videoMarkdown('/uploads/demo.webm'), '\n```video\n/uploads/demo.webm\n```\n')
  assert.throws(() => videoMarkdown('javascript:alert(1)'))
})

test('image-only upload callers reject video files while general media uploads accept them', async () => {
  const { outputFiles } = await build({
    entryPoints: [new URL('../src/api/upload.ts', import.meta.url).pathname], bundle: true, write: false, platform: 'node', format: 'cjs',
    plugins: [{ name: 'storage-boundary', setup(builder) {
      builder.onResolve({ filter: /^@\/utils\/request$/ }, () => ({ path: 'request', namespace: 'test' }))
      builder.onLoad({ filter: /.*/, namespace: 'test' }, () => ({ contents: 'export const http = { get: async () => ({image_max_size:5242880,video_max_size:104857600,image_formats:["jpg","jpeg","png","gif","webp"]}), post: async () => ({url: "/uploads/result"}) }' }))
    } }],
  })
  const module = { exports: {} }
  new Function('require', 'module', 'exports', outputFiles[0].text)(createRequire(import.meta.url), module, module.exports)
  const file = new File(['video bytes'], 'clip.mp4', { type: 'video/mp4' })
  await assert.rejects(module.exports.uploadImage(file), /图片/)
  await assert.doesNotReject(module.exports.uploadMedia(file))
  await assert.doesNotReject(module.exports.uploadImage(new File(['image bytes'], 'photo.png', { type: 'image/png' })))
})
