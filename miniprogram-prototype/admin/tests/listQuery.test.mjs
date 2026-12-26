import test from 'node:test'
import assert from 'node:assert/strict'
import { queryChanged } from '../src/listQuery.mjs'

test('does not request data for an unchanged query', () => {
  assert.equal(queryChanged({ keyword: 'Milo', status: 'published', page: 1 }, { keyword: 'Milo', status: 'published', page: 1 }), false)
})

test('requests data when the filter changes or a page resets', () => {
  const current = { keyword: '', status: '', page: 3 }
  assert.equal(queryChanged(current, { keyword: '', status: 'draft', page: 1 }), true)
  assert.equal(queryChanged(current, { keyword: 'Milo', status: '', page: 1 }), true)
})

test('treats removed query keys as a change', () => {
  assert.equal(queryChanged({ type: 'audio', page: 1 }, { type: '', page: 1 }), true)
})
