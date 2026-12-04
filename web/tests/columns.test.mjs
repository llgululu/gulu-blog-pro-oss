import { test } from 'node:test'
import assert from 'node:assert/strict'
import { membershipDelta, saveMembershipDelta, restoreMembershipSelection, persistArticleWithMembership } from '../src/utils/column-membership.ts'
import { columnSlugFromQuery, articleColumnLocation, createColumnRequestGuard } from '../src/utils/column-context.ts'

test('membership edits send only the intended additions and removals', () => {
  assert.deepEqual(membershipDelta(['A', 'B'], ['B', 'C', 'C']), { add: ['C'], remove: ['A'] })
  assert.deepEqual(membershipDelta(['A'], ['A']), { add: [], remove: [] })
})

test('partial membership failure keeps the actual confirmed state and retries only failures', async () => {
  const remote = new Set(['A', 'B'])
  let fail = true
  const attempted = []
  const write = async (id, include) => {
    attempted.push([id, include])
    if (id === 'C' && fail) throw new Error('temporary failure')
    if (include) remote.add(id)
    else remote.delete(id)
  }
  const first = await saveMembershipDelta(['A', 'B'], ['B', 'C'], write)
  assert.deepEqual([...remote], ['B'])
  assert.deepEqual(first.confirmed, ['B'])
  assert.deepEqual(first.failed, [{ columnID: 'C', include: true, message: 'temporary failure' }])
  fail = false
  attempted.length = 0
  const second = await saveMembershipDelta(first.confirmed, ['B', 'C'], write)
  assert.deepEqual([...remote], ['B', 'C'])
  assert.deepEqual(second.failed, [])
  assert.deepEqual(attempted, [['C', true]])
})

test('legacy draft or unread memberships never become an accidental clear', () => {
  assert.deepEqual(restoreMembershipSelection({ title: 'old draft' }, ['A'], true), { ready: true, selected: ['A'] })
  assert.deepEqual(restoreMembershipSelection({ column_ids: [] }, ['A'], true), { ready: true, selected: [] })
  assert.deepEqual(restoreMembershipSelection({ column_ids: null }, ['A'], true), { ready: true, selected: ['A'] })
  assert.equal(restoreMembershipSelection({ column_ids: [] }, ['A'], false).ready, false)
})

test('a created article ID survives partial failure without creating or publishing again on relation retry', async () => {
  let creates = 0, updates = 0, fail = true
  const state = { articleID: undefined, confirmed: [], selected: ['A', 'B'] }
  const remote = new Set()
  const ops = {
    create: async () => { creates++; return { id: 'article-one', slug: 'one' } },
    update: async () => { updates++ },
    write: async (column, article, include) => {
      assert.equal(article, 'article-one')
      if (column === 'B' && fail) throw new Error('retry B')
      if (include) remote.add(column)
    },
  }
  const first = await persistArticleWithMembership(state, { content: 'body', status: 'published' }, ops)
  assert.equal(first.complete, false)
  assert.equal(state.articleID, 'article-one')
  assert.deepEqual(state.confirmed, ['A'])
  fail = false
  const retry = await saveMembershipDelta(state.confirmed, state.selected, (column, include) => ops.write(column, state.articleID, include))
  assert.deepEqual(retry.failed, [])
  assert.deepEqual([...remote], ['A', 'B'])
  assert.equal(creates, 1)
  assert.equal(updates, 0)
})

test('failed article save does not mutate membership or invent an article ID', async () => {
  const state = { articleID: undefined, confirmed: [], selected: ['A'] }
  await assert.rejects(() => persistArticleWithMembership(state, {}, {
    create: async () => { throw new Error('article save failed') },
    update: async () => {},
    write: async () => { throw new Error('must not reach membership') },
  }), /article save failed/)
  assert.equal(state.articleID, undefined)
  assert.deepEqual(state.confirmed, [])
})

test('column context ignores ambiguous or invalid query values', () => {
  for (const value of [undefined, null, '', [], ['a', 'b'], '../a', 'a b', 'x'.repeat(129)]) assert.equal(columnSlugFromQuery(value), undefined)
  assert.equal(columnSlugFromQuery('Go_01-series'), 'Go_01-series')
})

test('article links retain legacy slugs and encode query values through router objects', () => {
  assert.deepEqual(articleColumnLocation('旧文章', 'go-series'), { path: '/article/%E6%97%A7%E6%96%87%E7%AB%A0', query: { column: 'go-series' } })
  assert.deepEqual(articleColumnLocation('article-one'), { path: '/article/article-one', query: {} })
})

test('late request responses cannot replace a newer context, including after disposal', async () => {
  const guard = createColumnRequestGuard()
  const first = guard.next()
  const second = guard.next()
  const committed = []
  await Promise.resolve().then(() => { if (guard.isCurrent(second)) committed.push('new') })
  await Promise.resolve().then(() => { if (guard.isCurrent(first)) committed.push('old') })
  guard.invalidate()
  assert.equal(guard.isCurrent(second), false)
  assert.deepEqual(committed, ['new'])
})

const { appendColumnArticles, removeColumnArticles, moveColumnArticle, reorderColumnPage } = await import('../src/utils/column-directory.ts')
const { columnDescriptionText } = await import('../src/utils/column-description.ts')
test('transfer preserves selection order and duplicates never move existing chapters', () => {
 assert.deepEqual(appendColumnArticles(['A','B'], ['B','D','C','D']), ['A','B','D','C'])
 assert.deepEqual(removeColumnArticles(['A','B','C'], ['B']), ['A','C'])
})
test('keyboard and drag reordering preserve all other pages', () => {
 const ids = Array.from({length:35}, (_,i)=>String(i))
 const moved=moveColumnArticle(ids,'30',-1)
 assert.equal(moved[29],'30');assert.equal(moved[30],'29');assert.equal(moved.length,35)
 assert.deepEqual(moveColumnArticle(ids,'0',-1),ids)
 assert.deepEqual(reorderColumnPage(ids,30,['34','33','32','31','30']), [...ids.slice(0,30),'34','33','32','31','30'])
 assert.throws(()=>reorderColumnPage(ids,30,['34','33','32','31','31']))
 assert.deepEqual(ids,Array.from({length:35}, (_,i)=>String(i)))
})
test('Markdown summaries use readable labels and legacy descriptions remain literal', () => {
 assert.equal(columnDescriptionText('## 介绍\n\n**开始** [指南](https://example.com)\n- 一\n- 二','markdown'),'介绍 开始 指南 一 二')
 assert.equal(columnDescriptionText('literal * and #\nnext','text'),'literal * and # next')
})
