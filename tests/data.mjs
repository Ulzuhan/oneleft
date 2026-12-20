import fs from 'node:fs'
import assert from 'node:assert/strict'
import { translations } from '../src/words.ts'
import { parseFile } from '../src/steamFiles.ts'
import {
  emptyAccount,
  emptyGame,
  blankCopy,
  detach,
  attach,
  sets,
  formatCount,
  owned,
  unlocked,
  norm,
} from '../src/library.ts'
const app = JSON.parse(fs.readFileSync('src/catalog.json'))
const languages = ['es', 'en', 'fr', 'de']
for (const [key, phrases] of Object.entries(translations)) {
  assert.equal(phrases.length, 4, key)
  const placeholders = (s) => [...s.matchAll(/\{(\d+)\}/g)].map((m) => m[1]).sort()
  for (const phrase of phrases) {
    assert.ok(phrase.trim() && !phrase.includes('undefined'), key)
    assert.deepEqual(placeholders(phrase), placeholders(phrases[0]), key)
  }
}
for (const lang of languages) {
  assert.ok(app.langs[lang])
  for (const tool of app.services) assert.ok(app.labels[lang][tool.slug + '.desc'])
}
assert.ok(app.services.some((t) => t.slug === 'statusdrop'))
assert.ok(!app.services.some((t) => t.slug === 'nook'))
const files = fs.readdirSync('src').filter((file) => file.endsWith('.tsx'))
for (const file of files) {
  const text = fs.readFileSync('src/' + file, 'utf8')
  for (const [, key] of text.matchAll(/\bt\(\s*['"]([^'"]+)['"]\s*[,)]/g))
    assert.ok(translations[key], file + ' · ' + key)
}
const example = parseFile('sample.json', fs.readFileSync('tests/steam-example.json', 'utf8'))
assert.equal(example.length, 5)
const acf = String.raw`"AppState"
{
  "appid" "123456"
  "name" "A \"new\" world"
  "LastOwner" "PRIVATE"
  "installdir" "/ignore"
}`
const cleaned = parseFile('appmanifest_123456.acf', '\uFEFF' + acf)
assert.equal(cleaned[0].name, 'A "new" world')
assert.ok(!/private|ignore/i.test(JSON.stringify(cleaned)))
for (const name of ['appmanifest_2.acf', 'bad.json']) assert.throws(() => parseFile(name, acf), /steamBad/)
assert.throws(() => parseFile('owned.json', '{"response":{}}'), /steamPrivate/)
assert.throws(
  () => parseFile('owned.json', '{"response":{"game_count":3,"games":[{"appid":2,"name":"A"}]}}'),
  /steamIncomplete/,
)
assert.throws(() => parseFile('owned.json', '{"response":{"games":[{"appid":2}]}}'), /steamIncomplete/)
for (const bad of [
  null,
  {},
  [],
  [{ name: '', appid: 1 }],
  [{ name: 'a', appid: 0 }],
  [{ name: 'a', appid: 15, playtime_forever: -1 }],
]) {
  assert.throws(() => parseFile('bad.json', JSON.stringify(bad)), /steamBad/)
}
assert.equal(norm('FiRé   Bluë®'), 'fire blue')
const account = emptyAccount(),
  game = emptyGame(100001, 'Fox', 'sw')
account.games.push(game)
const c = blankCopy('sw', 'physical')
attach(account, game.id, c)
attach(account, game.id, c)
attach(account, game.id, blankCopy('pc', 'digital'))
assert.equal(formatCount(account), 2)
assert.equal(owned(account).length, 1)
assert.equal(sets(account, 'sw').n, 0)
assert.ok(!unlocked({ max: 0, n: 0 }))
account.pins.push(game.id)
detach(account, game.id, c.id)
assert.equal(account.pins.length, 1)
detach(account, game.id, game.copies[0].id)
assert.equal(account.pins.length, 0)
console.log('i18n ·', Object.keys(translations).length, '× 4 · menu, Steam manifests and collection rules')
