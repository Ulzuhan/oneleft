// Domain DTOs mirror internal/library. Only the server assigns reviewed release data.
import evidence from '../internal/library/evidence.json' with { type: 'json' }
import registry from '../internal/platform/systems.json' with { type: 'json' }

export type System = keyof typeof registry
export const systems = (Object.keys(registry) as System[]).map((id) => ({ id, ...registry[id] }))
export type Platform = (typeof systems)[number]
export const hardware = (id: System) => registry[id]
export const isSystem = (id: string | null): id is System => id !== null && Object.hasOwn(registry, id)
export const states = ['playing', 'pending', 'completed', 'paused', 'mastered', 'dropped'] as const
export type Status = (typeof states)[number]
export const genres = [
  'adventure',
  'mystery',
  'racing',
  'explore',
  'rpg',
  'sim',
  'action',
  'puzzle',
  'platformer',
  'strategy',
  'sport',
  'unknown',
] as const
export type Genre = (typeof genres)[number]
export type Copy = {
  id: string
  sys: System
  kind: 'physical' | 'digital'
  price: string
  store: string
  edition: string
  date: string
  added?: number
  condition: '' | 'new' | 'mint' | 'good' | 'wear'
  medium?: string
  region?: string
  boxLanguage?: string
  barcode?: string
  access?: string
  seal?: string
  box?: string
  manual?: string
  photo?: string
}
export type Game = {
  artChosen?: boolean
  cover?: string
  wikidata?: string
  id: number
  touched?: number
  name: string
  art: number
  platforms: System[]
  verified: boolean
  physical?: boolean
  steam?: { appid: number; minutes: number; copyId: string }
  year: number
  genre: Genre
  studio: string
  duration: number
  description?: string
  copies: Copy[]
  state: Status
  hrs: number
  rating: number
  note: string
  review: string
  fav: boolean
}
export type CollectionList = { id: string; label: string; games: number[] }
export type Share = {
  ref: string
  created: number
  id: string
  invite: string
  scope: string
  audience: 'link' | 'invite' | 'public'
  label: string
}
export type Badge = {
  key: string
  type: 'set' | 'physical' | 'big' | 'played' | 'shelf' | 'regular'
  sys?: System
  n: number
  max: number
}
export type Account = {
  search?: Record<number, string[]>
  focus?: System | ''
  milestones?: Record<string, { at: number; selection: string; target: number; previous?: boolean }>
  version: number
  rewards: Badge[]
  games: Game[]
  pins: number[]
  lists: CollectionList[]
  bio: string
  alias: string
  visibleBadges: string[]
  links: Share[]
  wish: number[]
}
export const norm = (s: string) =>
  s
    .replace(/([\p{L}\p{N}])[+＋](?=$|[^\p{L}\p{N}+＋])/gu, '$1 plus ')
    .normalize('NFD')
    .replace(/\p{M}+/gu, '')
    .toLowerCase()
    .replace(/[^\p{L}\p{N}]+/gu, ' ')
    .trim()
export const has = (g: Game, sys?: System, physical = false) =>
  g.copies.some((c) => (!sys || c.sys === sys) && (!physical || c.kind === 'physical'))
type ReleaseEvidence = {
  id: number
  native: string
  format: string
  reviewed: string
  source: string
  secondary?: string
  region?: string
  update?: string
  sharedCard?: string
  boxedCode?: boolean
  accessory?: boolean
}
export const releaseFor = (g: Game): ReleaseEvidence | undefined =>
  g.wikidata && Object.hasOwn(evidence, g.wikidata)
    ? evidence[g.wikidata as keyof typeof evidence]
    : undefined
export function packageMedium(g: Game) {
  if (!g.verified || g.physical) return
  const ref = releaseFor(g)
  return ref?.boxedCode ? 'code' : ref?.accessory ? 'other' : undefined
}
export const nativePlatform = (g: Game) => {
  const ref = releaseFor(g)
  if (ref && ref.id && isSystem(ref.native)) return ref.native
  return g.verified && g.platforms.length === 1 ? g.platforms[0] : undefined
}
export const only = (g: Game, sys?: System) => {
  const native = nativePlatform(g)
  return !!native && (!sys || native === sys)
}
export const collected = (g: Game, sys: System, physical = false) =>
  g.copies.some(
    (c) =>
      c.sys === sys &&
      c.access !== 'subscription' &&
      (!physical || (c.kind === 'physical' && c.medium !== 'code')),
  )
export const won = (g: Game) => g.state === 'completed' || g.state === 'mastered'
export const cardById = (a: Account, id: number) => a.games.find((g) => g.id === id)
export const owned = (a: Account) => a.games.filter((g) => has(g))
export const sets = (a: Account, sys: System, physical = false) => {
  const all = a.games.filter((g) => only(g, sys) && (!physical || g.physical))
  const missing = all.filter((g) => !collected(g, sys, physical))
  return { all, missing, max: all.length, n: all.length - missing.length }
}
export const formatCount = (a: Account) => a.games.reduce((n, g) => n + g.copies.length, 0)
export const badges = (a: Account) => a.rewards.filter((b) => b.max > 0)
export const unlocked = (b: Badge) => b.max > 0 && b.n >= b.max
export const today = () => {
  const d = new Date()
  return [
    d.getFullYear(),
    String(d.getMonth() + 1).padStart(2, '0'),
    String(d.getDate()).padStart(2, '0'),
  ].join('-')
}
export function blankCopy(sys: System, kind: Copy['kind'] = sys === 'pc' ? 'digital' : 'physical'): Copy {
  return {
    id: crypto.randomUUID(),
    sys,
    kind,
    store: '',
    price: '',
    date: '',
    condition: '',
    edition: '',
  }
}
export function attach(a: Account, id: number, c: Copy) {
  const game = cardById(a, id)!
  if (game.copies.some((row) => c.id === row.id)) return
  game.copies.unshift(c)
  game.touched = Date.now()
  if (!game.platforms.includes(c.sys)) {
    game.platforms.push(c.sys)
    game.verified = false
  }
  a.wish = a.wish.filter((k) => k !== id)
}
export function detach(a: Account, id: number, copy: string) {
  const game = cardById(a, id)!
  game.copies = game.copies.filter((c) => c.id !== copy)
  if (!has(game)) {
    a.pins = a.pins.filter((k) => k !== id)
    for (const l of a.lists) l.games = l.games.filter((k) => k !== id)
  }
}
export const flip = <T>(list: T[], id: T) =>
  list.includes(id) ? list.filter((k) => k !== id) : [...list, id]
export const listRows = (a: Account, scope: string) =>
  scope === 'profile'
    ? a.pins
    : scope === 'favorites'
      ? a.games.filter((g) => has(g) && g.fav).map((g) => g.id)
      : scope === 'wish'
        ? a.wish
        : a.lists.find((l) => l.id === scope)?.games || []
export const hasScope = (a: Account, scope: string) =>
  ['profile', 'favorites', 'wish'].includes(scope) || a.lists.some((l) => l.id === scope)
export const emptyGame = (id: number, title: string, sys: System): Game => ({
  id,
  name: title,
  art: 7,
  studio: '',
  genre: 'unknown',
  duration: 0,
  year: 0,
  verified: false,
  platforms: [sys],
  copies: [],
  state: 'pending',
  hrs: 0,
  rating: 0,
  note: '',
  review: '',
  fav: false,
})
export function nextID(a: Account) {
  return a.games.reduce((n, g) => Math.max(n, g.id + 1), 100000)
}
export const emptyAccount = (): Account => ({
  version: 0,
  games: [],
  rewards: [],
  pins: [],
  lists: [],
  bio: '',
  alias: '',
  visibleBadges: [],
  links: [],
  wish: [],
})
const platformKey = (value: string) => norm(value).replaceAll(' ', '')
const titles = systems.map((s) => ({
  ...s,
  terms: [s.id, s.name, s.short, ...s.aliases].map(platformKey),
  maker: platformKey(s.family),
}))
export function findPlatforms(query: string) {
  const key = platformKey(query)
  if (!key) return systems
  const order = (s: (typeof titles)[number]) =>
    s.terms.includes(key) ? 0 : s.terms.some((v) => v.startsWith(key)) ? 1 : 2
  return titles
    .filter(
      (s) =>
        s.terms.some((v) => v.includes(key)) ||
        s.maker.includes(key) ||
        (s.maker + s.terms[1]).includes(key),
    )
    .sort((a, b) => order(a) - order(b))
}

// Count a title once per platform even when multiple editions are on the shelf.
export function platformTotals(acc: Account) {
  const totals = new Map<System, number>()
  for (const game of acc.games) {
    for (const id of new Set(game.copies.map((c) => c.sys))) totals.set(id, (totals.get(id) ?? 0) + 1)
  }
  return totals
}

export const switchEdition = 'Nintendo Switch 2 Edition'
export function splitTitle(value: string) {
  const s = value.trim()
  const title = s
    .replace(
      /[\s(–—:·-]+(?:(?:edici[oó]n|[eé]dition)(?: para| pour)?\s+(?:nintendo\s+)?switch\s*2|(?:nintendo\s+)?switch\s*2[-\s]+(?:edition|[eé]dition|edici[oó]n))\s*\)?\s*$/iu,
      '',
    )
    .trim()
  return title && title !== s ? { title, edition: switchEdition } : { title: s, edition: '' }
}
export function editionKey(value: string) {
  const key = norm(value)
  if (
    ['standard', 'standard edition', 'edicion estandar', 'edition standard', 'standardedition'].includes(
      key,
    )
  )
    return ''
  if (splitTitle('x ' + value).edition) return norm(switchEdition)
  return key
}
export function copyMatch(game: Game, copy: Copy) {
  let result = ''
  for (const c of game.copies) {
    if (c.id === copy.id || c.sys !== copy.sys || c.kind !== copy.kind) continue
    const a = editionKey(c.edition),
      b = editionKey(copy.edition)
    if (a !== b) {
      if (!a || !b) result = 'possibleCopy'
      else if (!result) result = 'diffEdition'
    } else if (c.kind === 'digital' && norm(c.store) !== norm(copy.store)) {
      if (!norm(c.store) || !norm(copy.store)) result = 'possibleCopy'
    } else return 'identicalCopy'
  }
  return result
}
export function focusSystem(acc: Account): System | undefined {
  if (acc.focus && isSystem(acc.focus)) return acc.focus
  const counts = platformTotals(acc)
  const candidates = badges(acc).filter((b) => b.sys && b.type === 'set' && counts.has(b.sys))
  const current = candidates.sort(
    (a, b) =>
      Number(unlocked(a)) - Number(unlocked(b)) ||
      b.n / b.max - a.n / a.max ||
      (counts.get(b.sys!) || 0) - (counts.get(a.sys!) || 0),
  )[0]
  return current?.sys || [...counts.keys()].sort((a, b) => counts.get(b)! - counts.get(a)!)[0]
}
