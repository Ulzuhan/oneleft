import fs from 'node:fs'
import './gifts.mjs'
import ts from 'typescript'
import evidence from '../internal/library/evidence.json' with { type: 'json' }
import assert from 'node:assert/strict'
import { translations, formatMessage } from '../src/words.ts'
import { parseFile } from '../src/steamFiles.ts'
import {
  genres,
  states,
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
  systems,
  hardware,
  findPlatforms,
  platformTotals,
  splitTitle,
  switchEdition,
  copyMatch,
} from '../src/library.ts'
assert.equal(norm('Picross S+'), norm('PICROSS S Plus'))
assert.equal(norm('Picross S＋'), norm('Picross S Plus'))
assert.notEqual(norm('Picross S+'), norm('Picross S'))
assert.equal(norm('Mario + Rabbids'), norm('Mario Rabbids'))
assert.equal(norm('1+2 Double Pack'), norm('1 2 Double Pack'))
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
const sampleTotals = [
  ['1 título · 2 copias', '1 title · 2 copies', '1 titre · 2 exemplaires', '1 Titel · 2 Exemplare'],
  ['0 títulos · 1 copia', '0 titles · 1 copy', '0 titre · 1 exemplaire', '0 Titel · 1 Exemplar'],
]
for (const [i, lang] of languages.entries()) {
  assert.equal(formatMessage(i, 'inventorySub', 1, 2), sampleTotals[0][i], lang)
  assert.equal(formatMessage(i, 'inventorySub', '0', '1'), sampleTotals[1][i], lang)
  assert.ok(formatMessage(i, 'lastImport', 1, 2).endsWith(sampleTotals[0][i]), lang)
  assert.equal(formatMessage(i, 'batchAdd', 1), translations.batchAddOne[i].replace('{0}', '1'))
  assert.equal(formatMessage(i, 'batchAdd', 10), translations.batchAdd[i].replace('{0}', '10'))
  assert.equal(
    formatMessage(i, 'restoreAssets', 1, 2),
    ['1 imagen · 2 listas', '1 image · 2 lists', '1 image · 2 listes', '1 Bild · 2 Listen'][i],
  )
}
assert.equal(formatMessage(0, 'inventorySub', '1.000', '1.001'), '1.000 títulos · 1.001 copias')
assert.equal(formatMessage(0, 'yearTotal', 1, 2026), '1 compra en 2026')
assert.equal(formatMessage(0, 'undoList', '1'), 'Se revertirán los cambios en 1 juego')
assert.equal(formatMessage(2, 'batchReady', 1), '1 prêt')
assert.equal(formatMessage(3, 'shortCount', 5, 1), 'Offene Spiele bis 5 Std. · 1 Vorschlag')
for (const lang of languages) {
  assert.ok(app.langs[lang])
  for (const tool of app.services) assert.ok(app.labels[lang][tool.slug + '.desc'])
}
assert.equal(app.services.filter((t) => t.slug === 'oneleft').length, 1)
assert.ok(app.services.some((t) => t.slug === 'statusdrop'))
assert.ok(!app.services.some((t) => t.slug === 'nook'))
for (const key of [
  ...genres,
  ...states,
  ...[
    'owned',
    'subscription',
    'sealed',
    'opened',
    'yes',
    'no',
    'na',
    'cartridge',
    'disc',
    'keyCard',
    'code',
    'other',
  ].map((k) => 'item_' + k),
  'new',
  'mint',
  'good',
  'wear',
  'physical',
  'digital',
  'invite',
  'link',
  'public',
  'badgeSet',
  'badgePhysical',
  'big',
  'shelf',
  'played',
  'regular',
]) {
  assert.ok(translations[key], 'runtime translation: ' + key)
}
for (const ref of Object.values(evidence))
  if (ref.id) assert.ok(translations['edition' + ref.id], 'summary for ' + ref.id)
const files = fs.readdirSync('src').filter((file) => file.endsWith('.tsx'))
for (const file of files) {
  const text = fs.readFileSync('src/' + file, 'utf8')
  const node = ts.createSourceFile(file, text, ts.ScriptTarget.Latest, true, ts.ScriptKind.TSX)
  const check = (e) => {
    if (ts.isConditionalExpression(e)) {
      check(e.whenTrue)
      check(e.whenFalse)
    } else if (ts.isStringLiteral(e)) assert.ok(translations[e.text], file + ' translation ' + e.text)
  }
  function walk(e) {
    if (
      ts.isCallExpression(e) &&
      ts.isIdentifier(e.expression) &&
      e.expression.text === 't' &&
      e.arguments[0]
    )
      check(e.arguments[0])
    ts.forEachChild(e, walk)
  }
  walk(node)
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
assert.equal(
  systems.length,
  Object.keys(JSON.parse(fs.readFileSync('internal/catalog/release.json')).platforms).length,
)
const refs = new Set()
for (const s of systems) {
  assert.equal(hardware(s.id).name, s.name)
  for (const alias of [s.id, s.name, s.short, ...s.aliases])
    assert.equal(findPlatforms(alias)[0].id, s.id, alias)
  for (const ref of s.refs) {
    assert.ok(!refs.has(ref))
    refs.add(ref)
  }
}
assert.equal(hardware('xbox').name, 'Xbox Series X|S')
assert.equal(findPlatforms('switch 2')[0].id, 'sw2')
assert.equal(findPlatforms('GENESIS')[0].id, 'md')
assert.deepEqual(splitTitle('Leyendas Pokémon: Z-A (Edición para Nintendo Switch 2)'), {
  title: 'Leyendas Pokémon: Z-A',
  edition: switchEdition,
})
assert.equal(splitTitle('Super Mario Bros. 2').edition, '')
const two = emptyGame(10002, 'Example', 'sw2')
two.copies.push({ ...blankCopy('sw2'), edition: switchEdition })
assert.equal(copyMatch(two, { ...blankCopy('sw2'), edition: 'Nintendo Switch 2-Edition' }), 'identicalCopy')
assert.equal(copyMatch(two, blankCopy('sw2')), 'possibleCopy')
assert.equal(copyMatch(two, blankCopy('sw')), '')
assert.equal(copyMatch(two, blankCopy('sw2', 'digital')), '')
two.copies.push(blankCopy('sw2', 'digital'), blankCopy('sw', 'physical'))
assert.deepEqual(
  [...platformTotals({ ...emptyAccount(), games: [two] })],
  [
    ['sw2', 1],
    ['sw', 1],
  ],
)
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
