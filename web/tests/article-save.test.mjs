import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import vm from 'node:vm'
import ts from 'typescript'

// Execute the actual page save and shortcut handlers with API/router boundaries stubbed.
const source = readFileSync(new URL('../src/pages/admin/ArticleEditor.vue', import.meta.url), 'utf8')
const handlers = source.slice(source.indexOf('async function save('), source.indexOf('function parseDraft('))
const ref = value => ({ value })
function editor(status = 'published', existing = true) {
  const writes = [], messages = [], navigation = []
  const form = ref({ title: 'Title', slug: 'title', content: 'Body', status })
  const context = {
    form, hydrating: ref(false), loadError: ref(''), saving: ref(false),
    membership: { saving: ref(false), ready: ref(false), state: {} },
    aiEditingLocked: ref(false), editorUploading: ref(false), uploading: ref(false),
    isEdit: ref(existing), id: ref(existing ? 'article-id' : undefined),
    isValidSlug: () => true, SLUG_CHARACTERS_HINT: '',
    window: { clearTimeout() {} }, serverSaveTimer: 0, autosaveTimer: 0,
    draftKey: ref('draft'), articleVersion: 0, tagNames: ref([]), editingEncrypted: ref(false),
    updateArticle: async (id, payload) => { writes.push(payload) },
    createArticle: async payload => { writes.push(payload); return { id: 'new-id', slug: 'title' } },
    articleGuard: { isCurrent: () => true }, formSnapshot: ref(''),
    ai: { markSaved() {} }, saveBarrier: { markExplicitSaveSucceeded() {} },
    pendingDraft: ref(null), pendingDraftRaw: null, retainedCreatedID: undefined,
    relocating: ref(false), localStorage: { setItem() {}, removeItem() {} },
    router: { replace: async path => navigation.push(path), push: async path => navigation.push(path) },
    toast: Object.fromEntries(['success', 'warning', 'error'].map(key => [key, text => messages.push(text)])),
  }
  vm.createContext(context)
  vm.runInContext(ts.transpile(handlers, { target: ts.ScriptTarget.ES2022 }), context)
  return { context, writes, navigation, messages }
}
for (const [status, existing] of [['published', true], ['draft', true], ['draft', false]]) {
  test(`Ctrl+S preserves ${status} status (${existing ? 'existing' : 'new'}) and keeps editing`, async () => {
    const { context, writes, navigation } = editor(status, existing)
    let prevented = false
    context.onGlobalSave({ ctrlKey: true, key: 's', preventDefault() { prevented = true } })
    await new Promise(resolve => setImmediate(resolve))
    assert.equal(prevented, true)
    assert.equal(writes.length, 1)
    assert.equal(writes[0].status, status)
    assert.ok(!navigation.includes('/admin/articles'))
  })
}
test('explicit draft and publish buttons still change status', async () => {
  for (const publish of [false, true]) {
    const { context, writes } = editor(publish ? 'draft' : 'published')
    await context.save(publish)
    assert.equal(writes[0].status, publish ? 'published' : 'draft')
  }
})
test('uploading blocks shortcut saves', async () => {
  const { context, writes } = editor()
  context.editorUploading.value = true
  context.onGlobalSave({ metaKey: true, key: 's', preventDefault() {} })
  await new Promise(resolve => setImmediate(resolve))
  assert.equal(writes.length, 0)
})
test('failed explicit status change does not affect the next shortcut save', async () => {
  const { context, writes } = editor('published')
  const update = context.updateArticle
  context.updateArticle = async () => { throw new Error('Save failed') }
  await context.save(false)
  assert.equal(context.form.value.status, 'published')
  context.updateArticle = update
  context.onGlobalSave({ metaKey: true, key: 's', preventDefault() {} })
  await new Promise(resolve => setImmediate(resolve))
  assert.equal(writes[0].status, 'published')
})
