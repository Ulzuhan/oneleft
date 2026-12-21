import { type Account, type System, type Game, type Copy, hardware, norm } from './library.ts'
import type { Lang, T } from './context'
export type Audience = 'public' | 'family' | 'private'
export type Edition = {
  title: string
  wikidata?: string
  art?: number
  sys?: System
  kind?: 'physical' | 'digital'
  medium?: string
  box?: string
  boxLanguage?: string
  region?: string
  edition?: string
  barcode?: string
  condition?: Copy['condition']
}
export type Wish = Edition & {
  id: string
  audience: Audience
  priority?: boolean
  highlight?: boolean
  allowUsed?: boolean
  budget?: number
  currency?: string
  band?: number
  complete?: boolean
  legacy?: number
}
export type Quote = {
  price?: number
  shipping?: number
  fees?: number
  currency: string
  state: 'seen' | 'sold' | 'removed' | 'unknown'
}
export type OfferInput = Edition & Quote & { url: string; listing?: string; uncertain?: boolean }
export type Offer = OfferInput & {
  id: string
  wish?: string
  saved: boolean
  audience: Audience
  stamp: number
  seen?: number
  history?: (Quote & { stamp: number })[]
  batch?: string
}
export type GiftPlan = {
  system?: System | ''
  kind?: 'physical' | 'digital' | ''
  unlisted?: boolean
  id?: string
  audience: 'public' | 'family'
  label: string
  alias?: string
  expires: number
  collection: 'all' | 'none' | 'selected' | 'pins'
  games?: number[]
  wishes?: string[]
  allWishes?: boolean
  offers?: boolean
  details?: boolean
  steam?: boolean
  codes?: boolean
}
export type Board = GiftPlan & {
  base?: string
  id: string
  version: number
  revision: number
  published: number
  items: string[]
  links: string[]
  owned: number
  titles?: number
  artworkTitles?: number
}
export type GiftData = {
  gameIds?: Record<string, number>
  version: number
  shelf: {
    revision: number
    wishes: Wish[]
    offers: Offer[]
    drafts: Offer[]
    lists: { id: string; wishes: string[]; stamp: number }[]
  }
  boards: Board[]
  reports: Record<string, number>
}
export type Update = (action: Record<string, unknown>, note?: string) => Promise<string | undefined>
export type PublicGame = Omit<Edition, 'wikidata'> & {
  poster?: string
  aliases?: string[]
  access?: string
  steam?: boolean
  pinned?: boolean
}
export type PublicOffer = Omit<Quote, 'state'> &
  Omit<Edition, 'title' | 'wikidata' | 'barcode' | 'art'> & { id: string; url: string; seen: number }
export type Idea = PublicGame & {
  id: string
  highlight?: boolean
  allowUsed?: boolean
  currency?: string
  band?: number
  offers: PublicOffer[]
}
export type BoardView = {
  name: string
  label: string
  audience: 'public' | 'family'
  expires: number
  owned: PublicGame[]
  wishes: Idea[]
}
export type Ship = { revision: string; published: number; id: string; view: BoardView }
export type Hold = { wish: string; mine?: boolean; expires?: number; purchased?: boolean }
export type Service = { holds?: Hold[]; owner?: boolean }
export const giftPath = '/api/v1/showcases'
export function editionOf(e: Edition): Edition {
  const { title, art, wikidata, sys, kind, medium, box, boxLanguage, region, edition, barcode, condition } =
    e
  return { title, art, wikidata, sys, kind, medium, box, boxLanguage, region, edition, barcode, condition }
}
export function giftUrl(key: string, item = '', secret = '') {
  const u = new URL('/', location.href)
  u.searchParams.set('show', key)
  if (item) u.searchParams.set('item', item)
  if (secret) u.hash = 'manage=' + secret
  return u.href
}
export function total(v: Omit<Quote, 'state'>) {
  return v.price != null && v.shipping != null && v.fees != null ? v.price + v.shipping + v.fees : undefined
}
export const cost = (n: number, code: string, lang: Lang) =>
  new Intl.NumberFormat(lang, {
    style: 'currency',
    currency: code,
    minimumFractionDigits: 0,
    maximumFractionDigits: 2,
  }).format(n / 100)
export function parseAmount(a: string) {
  if (!a.trim()) return undefined
  if (!/^\d{1,6}([.,]\d{1,2})?$/.test(a.trim())) return NaN
  return Math.round(Number(a.replace(',', '.')) * 100)
}
export const dayText = (n: number, lang: Lang, clock = false) =>
  new Intl.DateTimeFormat(lang, { dateStyle: 'medium', timeStyle: clock ? 'short' : undefined }).format(
    n * 1000,
  )
export const platformName = (e: Pick<Edition, 'sys'>) => (e.sys ? hardware(e.sys).name : '')
export const fullEdition = (e: Omit<Edition, 'title'> & { access?: string; steam?: boolean }, t: T) =>
  [
    e.sys && hardware(e.sys).name,
    e.kind && t(e.kind),
    e.steam && 'Steam',
    e.access === 'subscription' && t('item_subscription'),
    e.edition,
    e.medium && t('item_' + e.medium),
    e.box === 'yes' && !e.boxLanguage && t('gxBoxed'),
    e.box === 'no' && t('gxLoose'),
    e.box !== 'no' && e.boxLanguage && t('gxLang', e.boxLanguage),
    e.region,
    e.condition && t(e.condition),
  ]
    .filter(Boolean)
    .join(' · ')
export const forSearch = (e: Edition, t: T) => [e.title, fullEdition(e, t)].filter(Boolean).join(' · ')
export function bandText(band: number, currency: string, lang: Lang) {
  const n = (v: number) => cost(v * 100, currency, lang)
  const bands = ['', '≤ ' + n(20), n(20) + ' – ' + n(40), n(40) + ' – ' + n(70), '> ' + n(70)]
  return bands[band]
}
export function sameTitle(a: Edition, b: Edition) {
  return a.wikidata && b.wikidata ? a.wikidata === b.wikidata : norm(a.title) === norm(b.title)
}
export const compatible = (w: Edition, f: Edition) =>
  sameTitle(w, f) &&
  (
    ['sys', 'kind', 'medium', 'box', 'edition', 'region', 'boxLanguage', 'barcode', 'condition'] as const
  ).every((k) => !w[k] || w[k]?.toLowerCase() === f[k]?.toLowerCase())
export const matchesWish = (w: Wish, f: Offer) =>
  !f.uncertain &&
  !w.complete &&
  compatible(w, f) &&
  (w.allowUsed || w.kind !== 'physical' || f.condition === 'new')
export const include = (a: Audience, target: Audience) =>
  a === 'public' || a === target || target === 'private'

export function indexOwned(acc: Account) {
  const games = new Map<string, Game[]>()
  for (const g of acc.games)
    if (g.copies.length) {
      for (const name of [g.name, ...(acc.search?.[g.id] ?? [])]) {
        const key = norm(name)
        const group = games.get(key) || []
        if (!group.includes(g)) group.push(g)
        games.set(key, group)
      }
      if (g.wikidata) games.set(g.wikidata, [g])
    }
  const candidates = (w: Edition) => (w.wikidata && games.get(w.wikidata)) || games.get(norm(w.title)) || []
  const check = (w: Edition & { allowUsed?: boolean; url?: string }) => {
    let possible = false
    for (const g of candidates(w)) {
      if (g.wikidata && w.wikidata && g.wikidata !== w.wikidata) continue
      for (const c of g.copies) {
        if (c.access === 'subscription' || (w.sys && w.sys !== c.sys) || (w.kind && w.kind !== c.kind))
          continue
        if (
          compatible(w, { title: w.title, wikidata: g.wikidata, ...c }) &&
          (w.kind !== 'physical' || w.url || w.allowUsed || c.condition === 'new')
        )
          return 'match'
        possible = true
      }
    }
    return possible ? 'check' : undefined
  }
  return Object.assign(check, { candidates })
}
export function comparePrice(f: Offer, w?: Wish) {
  if (f.state !== 'seen') return 'gxState' + f.state
  if (f.uncertain) return 'gxUnsure'
  if (!w) return 'gxStateseen'
  if (!matchesWish(w, f)) return 'gxDifferent'
  if (!w.budget) return 'gxStateseen'
  if (f.currency !== w.currency) return 'gxCurrencyMismatch'
  const amount = total(f)
  return amount == null ? 'gxIncomplete' : amount <= w.budget ? 'gxWithin' : 'gxOver'
}
export function wishFromGame(g: Game, sys?: System, physical = false): Wish {
  return {
    id: '',
    title: g.name,
    art: g.art,
    wikidata: g.wikidata,
    sys: sys || (g.platforms.length === 1 ? g.platforms[0] : undefined),
    kind: physical ? 'physical' : undefined,
    audience: 'private',
    allowUsed: true,
  }
}
export const forShelf = (s: GiftData) => ({ version: s.version, revision: s.shelf.revision })
export const describeGift = (e: PublicGame) =>
  norm([e.title, ...(e.aliases || []), e.barcode].filter(Boolean).join(' '))
export const isCode = (s: string) => /^(?:[0-9]{8}|[0-9]{12,14})$/.test(s.trim())
export function searchTitles(view: BoardView) {
  type Group = {
    title: string
    art?: number
    poster?: string
    owned: PublicGame[]
    ideas: Idea[]
    names: Set<string>
    terms: string
  }
  const groups = new Map<string, Group>()
  function group(e: PublicGame) {
    const key = norm(e.title) || e.title
    if (!groups.has(key))
      groups.set(key, { title: e.title, art: e.art, owned: [], ideas: [], names: new Set(), terms: '' })
    const x = groups.get(key)!
    if (e.poster && !x.poster) x.poster = e.poster
    x.names.add(e.title)
    for (const name of e.aliases || []) x.names.add(name)
    return x
  }
  for (const g of view.owned) group(g).owned.push(g)
  for (const idea of view.wishes) group(idea).ideas.push(idea)
  return [...groups.values()].map((g) => ({ ...g, terms: norm([...g.names].join(' ')) }))
}
