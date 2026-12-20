// Offline regression for the actual React bundle. All requests are intercepted.
// The Go transaction and duplicate rules are exercised in internal/server.
import assert from 'node:assert/strict'
import { chromium, webkit, firefox } from 'playwright'
import { emptyAccount } from '../src/library.ts'

const engine = process.argv[2] ?? 'chromium'
const browser = await { chromium, webkit, firefox }[engine].launch()
try {
  const page = await browser.newPage({ reducedMotion: 'reduce' })
  page.setDefaultTimeout(4500)
  const errors = [],
    writes = [],
    receipts = []
  const origin = 'https://oneleft.test'
  const proposals = ['One', 'Two', 'Three'].map((title, i) => ({
    id: String(i + 1),
    name: 'Local review',
    expires: Math.floor(Date.now() / 1000) + 900,
    stale: false,
    action: { op: 'add_copy', title, kind: 'physical', system: 'sw2' },
  }))
  const hold = Promise.withResolvers()
  const firstRead = Promise.withResolvers()
  const start = Promise.withResolvers()
  let malformed = false,
    reads = 0
  page.on('pageerror', (e) => errors.push(e.message))
  page.on('crash', () => errors.push('Page crashed'))
  await page.clock.install()
  await page.route('**/*', async (route) => {
    const req = route.request()
    const url = new URL(req.url())
    if (url.origin !== origin) return route.abort()
    const path = url.pathname
    if (path === '/api/v1/session')
      return route.fulfill({ json: { signedIn: true, csrf: 'test', version: 1, account: 'test' } })
    if (path === '/api/v1/library')
      return route.fulfill({ json: { ...emptyAccount(), alias: 'Demo', version: 1 } })
    if (path === '/api/v1/connections') {
      assert.equal(url.searchParams.get('review'), '3')
      if (++reads === 1) await firstRead.promise
      const rows = structuredClone(proposals)
      if (malformed) rows[0].action = null
      return route.fulfill({ json: { connections: [], events: [], proposals: rows } })
    }
    if (path.startsWith('/api/v1/proposals/')) {
      const id = path.split('/').at(-1)
      if (req.method() === 'GET') {
        receipts.push(id)
        return route.fulfill({ json: { status: 'approved' } })
      }
      writes.push([id, req.postDataJSON().approve])
      if (id === '1') {
        start.resolve()
        await hold.promise
        malformed = true
      }
      const index = proposals.findIndex((row) => row.id === id)
      assert.ok(index >= 0, 'second write on a settled proposal')
      proposals.splice(index, 1)
      if (id === '1') return route.abort('failed') // committed, response lost
      return route.fulfill({ json: { approved: req.postDataJSON().approve } })
    }
    if (path === '/') return route.fulfill({ path: 'public/index.html' })
    if (/^\/(?:app\.js|preferences\.js|app\.css|favicon\.svg|fonts\/[\w-]+\.woff2)$/.test(path))
      return route.fulfill({ path: 'public' + path })
    return route.abort()
  })
  await page.goto(origin + '/?lang=en&page=dots')
  await page.locator('h1').waitFor()
  // If a read is slow, the next poll must not discard it.
  await page.clock.fastForward(8000)
  firstRead.resolve()
  const approve = page.locator('.review-action button.primary:enabled')
  const refresh = page.getByRole('button', { name: 'Refresh proposals' })
  await approve.nth(2).waitFor()
  assert.equal(reads, 1)
  await approve.first().evaluate((b) => {
    b.click()
    b.click()
  })
  await start.promise
  const done = page.waitForResponse((r) => r.url().endsWith('/api/v1/connections?review=3'))
  await refresh.click()
  await done
  assert.ok(await page.locator('.review-action button.primary').first().isDisabled())
  assert.equal(await approve.count(), 2)
  hold.resolve()
  await page.locator('.review-items [role=alert]').waitFor()
  assert.deepEqual(receipts, ['1'])
  assert.equal(await approve.count(), 1)
  await approve.click()
  await page.locator('.review-action').waitFor({ state: 'detached' })
  malformed = false
  await refresh.click()
  await page.getByRole('button', { name: 'Reject' }).click()
  await page.locator('.review-queue').waitFor({ state: 'detached' })
  assert.deepEqual(writes, [
    ['1', true],
    ['3', true],
    ['2', false],
  ])
  assert.deepEqual(errors, [])
  console.log(
    engine,
    'independent decisions, malformed card, manual refresh, slow fetch and receipt recovery passed',
  )
} finally {
  await browser.close()
}
