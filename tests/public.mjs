// Offline visitor regression. The same static client as production runs without
// any account, private media, cookies or external IGDB access.
import assert from 'node:assert/strict'
import { emptyAccount } from '../src/library.ts'
import { chromium, webkit, firefox } from 'playwright'
const engine = process.argv[2] || 'chromium'
const browser = await { chromium, webkit, firefox }[engine].launch()
const origin = 'https://oneleft.test'
const token = 'A'.repeat(43),
  broken = 'B'.repeat(43)
const view = {
  name: 'Célia',
  label: 'Switch',
  audience: 'public',
  expires: 0,
  wishes: [],
  owned: Array.from({ length: 61 }, (_, n) => ({
    title: n ? 'Gallery ' + String(n).padStart(2, '0') : 'A Double Pack',
    kind: 'physical',
    sys: 'sw',
    art: 1,
    poster: n === 2 ? broken : n === 3 ? undefined : token,
  })),
}
view.owned.push({ ...view.owned[0], kind: 'digital' })
try {
  for (const lang of ['es', 'en', 'fr', 'de']) {
    const p = await browser.newPage({ reducedMotion: 'reduce' })
    p.setDefaultTimeout(5400)
    const errors = []
    let sessions = 0,
      owner = false
    p.on('pageerror', (e) => errors.push(e.message))
    await p.route('**/*', (r) => {
      const req = r.request(),
        u = new URL(req.url()),
        path = decodeURIComponent(u.pathname)
      if (req.method() !== 'GET' || u.origin !== origin) {
        errors.push(path)
        return r.abort()
      }
      if (path === '/api/v1/session') {
        sessions++
        return r.fulfill({
          json: {
            signedIn: owner,
            csrf: owner ? 'fixture' : '',
            account: origin,
            handle: 'demo-owner',
            version: 1,
          },
        })
      }
      if (owner && path === '/api/v1/library')
        return r.fulfill({ json: { ...emptyAccount(), version: 1, alias: view.name } })
      if (owner && path === '/api/v1/showcases')
        return r.fulfill({
          json: [{ id: 'public', label: view.label, alias: 'player', titles: 61, artworkTitles: 60 }],
        })
      if (path === '/api/v1/directory')
        return r.fulfill({
          json: [
            {
              id: 'public',
              alias: 'player',
              poster: token,
              name: view.name,
              n: 61,
              label: view.label,
              kind: 'showcase',
            },
          ],
        })
      if (path === '/api/v1/showcases/@player')
        return r.fulfill({ json: { id: 'public', revision: 'first', published: 1750000000, view } })
      if (path === '/api/v1/artwork/' + token) return r.fulfill({ path: 'public/art/sol.webp' })
      if (path === '/api/v1/artwork/' + broken) return r.fulfill({ status: 404 })
      if (path === '/') return r.fulfill({ path: 'public/index.html' })
      if (
        /^\/(?:app\.js|app\.css|preferences\.js|fonts\/[\w-]+\.woff2|art\/[\w-]+\.webp|favicon\.svg)$/.test(
          path,
        )
      )
        return r.fulfill({ path: 'public' + path })
      if (path.startsWith('/api/')) errors.push(path)
      return r.abort()
    })
    const fits = async (where) => {
      assert.equal(await p.evaluate(() => document.documentElement.lang), lang)
      assert.equal(
        await p.evaluate(() => document.documentElement.scrollWidth > window.innerWidth + 1),
        false,
        where + ' overflow ' + lang,
      )
    }
    async function directoryCover() {
      const image = p.locator('.dir-entry img')
      await image.waitFor()
      await image.evaluate(async (img) => {
        await img.decode()
        await new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)))
      })
      const rect = await image.boundingBox()
      assert.ok(rect && rect.width > 30 && rect.height > 40)
    }
    for (const [theme, width] of [
      ['dark', 360],
      ['light', 1280],
      ['light', 390],
      ['dark', 1366],
    ]) {
      await p.setViewportSize({ width, height: 810 })
      await p.goto(origin + '/?lang=' + lang + '&theme=' + theme)
      await p.locator('.public-directory').waitFor()
      await fits('home')
      const initial = sessions
      await p.locator('.public-directory').click()
      await p.locator('.dir-entry').waitFor()
      assert.match(await p.locator('.dir-entry').innerText(), /61/)
      await directoryCover()
      await fits('directory')
      const input = p.locator('.dir-search input')
      await input.fill('nobody')
      await p.locator('.dir-entry').waitFor({ state: 'detached' })
      await input.fill('celia')
      await p.locator('.dir-entry').waitFor()
      await input.fill('@player')
      await p.locator('.dir-entry').click()
      await p.locator('.gx-rows .owned-cover img').first().waitFor()
      await p.waitForFunction(() => document.querySelector('.gx-rows img')?.naturalWidth > 0)
      await p.locator('.gx-rows .title-cover').nth(1).waitFor()
      await fits('profile')
      assert.equal(await p.locator('html').getAttribute('data-theme'), theme)
      assert.equal(await p.locator('.gx-rows .gx-row').count(), 24)
      if (process.env.QA_SHOTS && lang === 'es' && width === 360)
        await p.screenshot({ path: process.env.QA_SHOTS + '/profile.png' })
      await p.locator('input[type=search]').first().fill('Double Pack')
      await p.waitForFunction(() => document.querySelectorAll('.gx-rows .gx-row').length === 1)
      assert.equal(await p.locator('.gx-row .gx-edition').count(), 2)
      await p.locator('.dir-link').click()
      await p.locator('.dir-entry').waitFor()
      await directoryCover()
      if (process.env.QA_SHOTS && lang === 'es' && width === 360)
        await p.screenshot({ path: process.env.QA_SHOTS + '/directory.png' })
      assert.equal(sessions, initial)
      owner = true
      await p.goto(origin + '/?page=profile&lang=' + lang + '&theme=' + theme)
      const shortcut = p.locator('.my-public-pages a')
      await shortcut.waitFor()
      assert.match(await shortcut.innerText(), /60/)
      assert.match(await shortcut.innerText(), /61/)
      assert.match(await shortcut.getAttribute('href'), /show=@player/)
      await fits('owner')
      owner = false
      assert.deepEqual(errors, [])
    }
    console.log(
      engine,
      lang,
      'anonymous · directory · 61 titles · 62 copies · image fallback · mobile + desktop · light + dark',
    )
    await p.close()
  }
} finally {
  await browser.close()
}
