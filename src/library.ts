// Domain DTOs mirror internal/library. Only the server assigns reviewed release data.
import registry from '../internal/platform/systems.json' with { type: 'json' }

export const systems = [
  { id: 'sw', name: 'Nintendo Switch', short: 'Switch', color: '#f56465', a: '#ff545d', year: 2017 },
  { id: 'ps5', name: 'PlayStation 5', short: 'PS5', color: '#629aff', a: '#79a6ff', year: 2020 },
  { id: 'xbox', name: 'Xbox Series X|S', short: 'Xbox', color: '#58c781', a: '#45cc77', year: 2020 },
  { id: 'pc', name: 'PC', short: 'PC', color: '#aa85ed', a: '#8868f2', year: 2002 },
  { id: 'ps4', name: 'PlayStation 4', short: 'PS4', color: '#4ccefe', a: '#4abdff', year: 2013 },
  { id: '3ds', name: 'Nintendo 3DS', short: '3DS', color: '#ff9c6e', a: '#f29045', year: 2011 },
  { id: 'cube', name: 'GameCube', short: 'GameCube', color: '#b599ff', a: '#b388ff', year: 2001 },
  { id: 'gba', name: 'Game Boy Advance', short: 'GBA', color: '#75d9cf', a: '#43cdb3', year: 2001 },
] as const
export type System = (typeof systems)[number]['id']
// The picker keeps the current generation. Following a rollback, existing
// copies and shared snapshots can reference the next generation's labels.
export const hardware = (id: System) => systems.find((s) => s.id === id) ?? registry[id]
export const isSystem = (id: string | null): id is System => systems.some((s) => s.id === id)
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
  condition: 'new' | 'mint' | 'good' | 'wear'
  photo?: string
}
export type Game = {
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
    .normalize('NFD')
    .replace(/\p{M}+/gu, '')
    .toLowerCase()
    .replace(/[^\p{L}\p{N}]+/gu, ' ')
    .trim()
export const has = (g: Game, sys?: System, physical = false) =>
  g.copies.some((c) => (!sys || c.sys === sys) && (!physical || c.kind === 'physical'))
export const only = (g: Game, sys?: System) =>
  g.verified && g.platforms.length === 1 && (!sys || g.platforms[0] === sys)
export const won = (g: Game) => g.state === 'completed' || g.state === 'mastered'
export const cardById = (a: Account, id: number) => a.games.find((g) => g.id === id)
export const owned = (a: Account) => a.games.filter((g) => has(g))
export const sets = (a: Account, sys: System, physical = false) => {
  const all = a.games.filter((g) => only(g, sys) && (!physical || g.physical))
  const missing = all.filter((g) => !has(g, sys, physical))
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
    date: today(),
    condition: 'good',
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
