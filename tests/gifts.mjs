import { Readable, Writable } from 'node:stream'
import assert from 'node:assert/strict'
import { blankCopy, emptyAccount, emptyGame, attach } from '../src/library.ts'
import {
  bandText,
  comparePrice,
  fullEdition,
  indexOwned,
  isCode,
  parseAmount,
  searchTitles,
  total,
  wishFromGame,
} from '../src/gifts.ts'
import { bridge } from '../tools/oneleft-stdio.mjs'

const a = emptyAccount()
const g = emptyGame(100000, 'Hades', 'pc')
a.games.push(g)
const copy = { ...blankCopy('pc', 'digital'), store: 'Steam' }
attach(a, g.id, copy)
const w = { ...wishFromGame(g, 'sw', true), budget: 4000, currency: 'EUR', box: 'yes', boxLanguage: 'ES' }
assert.equal(w.audience, 'private')
assert.equal(indexOwned(a)(w), undefined)
const physical = { ...blankCopy('sw', 'physical'), box: 'yes' }
attach(a, g.id, physical)
assert.equal(indexOwned(a)(w), 'check')
g.copies.find((c) => c.kind === 'physical').boxLanguage = 'ES'
assert.equal(indexOwned(a)(w), 'match')
assert.equal(indexOwned(a)({ ...w, sys: 'sw2' }), undefined)
assert.equal(indexOwned(a)({ ...w, allowUsed: false }), 'check')
const offer = { ...w, state: 'seen', shipping: 400, price: 2900, fees: 0 }
assert.equal(total(offer), 3300)
assert.equal(comparePrice(offer, w), 'gxWithin')
for (const [changes, key] of [
  [{ state: 'unknown' }, 'gxStateunknown'],
  [{ state: 'sold' }, 'gxStatesold'],
  [{ currency: 'SGD' }, 'gxCurrencyMismatch'],
  [{ shipping: undefined }, 'gxIncomplete'],
  [{ box: 'no' }, 'gxDifferent'],
  [{ sys: 'sw2' }, 'gxDifferent'],
  [{ fees: 701 }, 'gxOver'],
  [{ uncertain: true }, 'gxUnsure'],
  [{ price: 0, shipping: 0 }, 'gxWithin'],
])
  assert.equal(comparePrice({ ...offer, ...changes }, w), key)
assert.equal(parseAmount('35,95'), 3595)
assert.equal(parseAmount(''), undefined)
assert.ok(Number.isNaN(parseAmount('1.20EUR')))
assert.ok(Number.isNaN(parseAmount('-1')))
assert.equal(isCode('004505005675'), true)
assert.equal(isCode('45555.3'), false)
assert.equal(bandText(2, 'EUR', 'de').includes('40'), true)
assert.ok(fullEdition({ sys: 'pc', kind: 'digital', steam: true }, (k) => k).includes('Steam'))
const publicRows = Array.from({ length: 10000 }, (_, k) => ({ title: 'Game ' + (k + 1) }))
const groups = searchTitles({
  owned: [...publicRows, { title: 'Pokémon Sword', aliases: ['Pokémon Espada'] }],
  wishes: [{ title: 'Game 10000' }],
})
assert.equal(groups.length, 10001)
assert.equal(groups.find((g) => g.terms === 'game 10000').ideas.length, 1)
assert.equal(groups.filter((g) => g.terms.includes('pokemon espada')).length, 1)

// Keep the local bridge test entirely offline. No user-supplied frame may
// change the endpoint or credentials. Notifications never create responses.
const fake = 'kc_pat_' + 'a'.repeat(43)
let transcript = '',
  i = 0
const input = Readable.from([
  '{oops}\n',
  'null\n',
  '{"jsonrpc":"2.0","method":"initialize","params":{},"id":1}\n',
  '{"jsonrpc":"2.0","method":"notifications/initialized"}\n',
  '{"jsonrpc":"2.0","method":"tools/list","id":"list"}\n',
  '{"jsonrpc":"2.0","method":"tools/call","id":3}\n',
  '{"jsonrpc":"2.0","method":"tools/call","id":4}\n',
])
const output = new Writable({
  write(data, encoding, next) {
    transcript += data.toString()
    next()
  },
})
const request = async (url, options) => {
  i++
  assert.equal(url, 'https://oneleft.kaicorplabs.com/mcp')
  assert.equal(options.headers.Authorization, 'Bearer ' + fake)
  assert.equal(options.redirect, 'error')
  const { id, method } = JSON.parse(options.body)
  if (id === 1) return Response.json({ jsonrpc: '2.0', id, result: { protocolVersion: '2025-11-25' } })
  assert.equal(options.headers['MCP-Protocol-Version'], '2025-11-25')
  if (method.startsWith('notifications/')) return new Response(null, { status: 202 })
  if (id === 'list') return Response.json({ jsonrpc: '2.0', id, result: { tools: [] } })
  if (id === 3) return new Response(fake, { status: 401 })
  throw new Error(fake)
}
await assert.rejects(bridge({ input, output, token: 'invalid', request }))
await bridge({ input, output, token: fake, request })
assert.equal(i, 5)
assert.ok(!transcript.includes(fake))
assert.deepEqual(
  transcript
    .trim()
    .split('\n')
    .map((line) => {
      const v = JSON.parse(line)
      return [v.id, v.error?.code ?? null]
    }),
  [
    [null, -32700],
    [null, -32600],
    [1, null],
    ['list', null],
    [3, -32001],
    [4, -32000],
  ],
)
console.log('gifts · editions, pricing, 10000 public titles and stdio transport')
