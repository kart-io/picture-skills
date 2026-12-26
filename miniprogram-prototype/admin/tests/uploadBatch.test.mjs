import test from 'node:test'
import assert from 'node:assert/strict'
import { uploadBatch } from '../src/uploadBatch.mjs'
import { createNavigationGuard } from '../src/navigationGuard.mjs'

test('continues after an upload fails and reports each file result', async () => {
  const files = ['first.jpg', 'broken.png', 'last.mp3']
  const uploaded = []
  const results = await uploadBatch(files, async file => {
    if (file === 'broken.png') throw new Error('network error')
    uploaded.push(file)
  })

  assert.deepEqual(uploaded, ['first.jpg', 'last.mp3'])
  assert.deepEqual(results.map(result => result.ok), [true, false, true])
  assert.equal(results[1].error.message, 'network error')
})

test('returns an empty result for an empty selection', async () => {
  assert.deepEqual(await uploadBatch([], async () => {}), [])
})

test('blocks navigation when the unsaved-change guard rejects it', () => {
  let hash = '#/story/12'
  let prompts = 0
  const navigation = createNavigationGuard(() => hash, path => { hash = `#${path}` })
  navigation.register(() => { prompts += 1; return false })

  assert.equal(navigation.navigate('/stories'), false)
  assert.equal(hash, '#/story/12')
  assert.equal(prompts, 1)
  assert.equal(navigation.consumeApproval(), false)
})

test('allows same-route navigation without prompting and marks approved route changes', () => {
  let hash = '#/story/12'
  let prompts = 0
  const navigation = createNavigationGuard(() => hash, path => { hash = `#${path}` })
  navigation.register(() => { prompts += 1; return true })

  assert.equal(navigation.navigate('/story/12'), true)
  assert.equal(prompts, 0)
  assert.equal(navigation.navigate('/stories'), true)
  assert.equal(prompts, 1)
  assert.equal(navigation.consumeApproval(), true)
  assert.equal(navigation.consumeApproval(), false)
})
