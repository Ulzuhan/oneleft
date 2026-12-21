import { useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import {
  ArrowRight,
  BookmarkCheck,
  Check,
  ChevronRight,
  Copy,
  ExternalLink,
  Flag,
  Gift,
  Globe,
  Heart,
  Link2,
  LockKeyhole,
  Search,
  SlidersHorizontal,
  Star,
  X,
} from 'lucide-react'
import { api, Fault } from './api'
import { SimpleHeader } from './Shell'
import { Ctx, Modal, Artwork, ArtCredit, useApp, clipboard } from './context'
import { hardware, norm, systems } from './library'
import {
  type BoardView,
  type Ship,
  type PublicGame,
  type PublicOffer,
  type Idea,
  type Service,
  type Quote,
  giftPath,
  dayText,
  total,
  cost,
  bandText,
  fullEdition,
  forSearch,
  giftUrl,
  searchTitles,
  isCode,
} from './gifts'
export function GiftModal({
  heading,
  close,
  children,
  footer,
  wide = false,
}: {
  heading: string
  close: () => void
  children: ReactNode
  footer?: ReactNode
  wide?: boolean
}) {
  const app = useApp()
  // A toast belonging to the previous dialog must not cover the next action.
  const previous = useRef(app.feedback)
  useEffect(() => {
    if (previous.current !== app.feedback) previous.current = ''
  }, [app.feedback])
  return (
    <Ctx.Provider
      value={{ ...app, close, feedback: app.feedback === previous.current ? '' : app.feedback }}
    >
      <Modal heading={heading} footer={footer} wide={wide}>
        {children}
      </Modal>
    </Ctx.Provider>
  )
}
export function QuoteText({ v }: { v: Omit<Quote, 'state'> & { state?: string; uncertain?: boolean } }) {
  const { lang, t } = useApp(),
    amount = total(v)
  return (
    <strong
      className={
        (v.state && v.state !== 'seen') || v.uncertain
          ? 'gx-inactive'
          : amount == null
            ? 'gx-incomplete'
            : 'gx-total'
      }
    >
      {amount != null
        ? t('gxTotal', cost(amount, v.currency, lang))
        : v.price != null
          ? t('gxPlus', cost(v.price, v.currency, lang))
          : t('gxNoPrice')}
    </strong>
  )
}
export function PriceDetails({ v }: { v: Omit<Quote, 'state'> }) {
  const { lang, t } = useApp()
  return (
    <small>
      {(['price', 'shipping', 'fees'] as const)
        .map(
          (key, i) =>
            t(['gxAsking', 'gxShipping', 'gxFees'][i]) +
            ' ' +
            (v[key] != null ? cost(v[key], v.currency, lang) : '—'),
        )
        .join(' · ')}
    </small>
  )
}
export function Poster({ e }: { e: { title: string; art?: number; poster?: string } }) {
  return <Artwork item={e} />
}
function randomSecret() {
  const data = crypto.getRandomValues(new Uint8Array(32))
  return btoa(String.fromCharCode(...data))
    .replaceAll('+', '-')
    .replaceAll('/', '_')
    .replace(/=+$/, '')
}
// Only opaque management credentials are stored locally, never titles or
// other people's choices. Recover in memory if storage is blocked.
const localKeys = new Map<string, string>()
const tokenPattern = /^[\w-]{43}$/
function stored(id: string, value?: string) {
  const key = 'oneleft.gift.' + id
  try {
    if (value !== undefined) {
      if (value) localStorage.setItem(key, value)
      else localStorage.removeItem(key)
    } else return localStorage.getItem(key) || localKeys.get(key) || ''
  } catch {}
  if (value !== undefined) localKeys.set(key, value)
  return localKeys.get(key) || ''
}
function readManagement() {
  const u = new URL(location.href),
    secret = new URLSearchParams(u.hash.slice(1)).get('manage') || ''
  if (secret) {
    u.hash = ''
    history.replaceState(null, '', u)
  }
  return tokenPattern.test(secret) ? secret : ''
}
const incoming = { value: readManagement() }
function browserKey() {
  let id = stored('device')
  if (!tokenPattern.test(id)) {
    id = randomSecret()
    stored('device', id)
  }
  return id
}
function keysFor(view: BoardView, active: string) {
  const keys: Record<string, string> = {}
  const listed = view.wishes.map((w) => w.id)
  const ids = active && listed.includes(active) ? [active, ...listed.filter((id) => id !== active)] : listed
  for (const id of ids) {
    const secret = stored(id)
    if (tokenPattern.test(secret)) {
      keys[id] = secret
      if (Object.keys(keys).length >= 32) break
    }
  }
  return keys
}
export function PublicGifts({ slug }: { slug: string }) {
  const { t, toast } = useApp()
  const [ship, setShip] = useState<Ship>(),
    [error, warn] = useState(''),
    [service, setService] = useState<Service>(),
    [busy, setBusy] = useState(false)
  const [attempt, again] = useState(0)
  const latest = useRef<Ship | undefined>(undefined),
    mutating = useRef(false),
    epoch = useRef(0)
  const item = new URLSearchParams(location.search).get('item') || ''
  const path = giftPath + '/' + encodeURIComponent(slug)
  useEffect(() => {
    let active = true,
      running = false
    async function recheck() {
      if (!active || running || document.hidden || mutating.current) return
      running = true
      const stamp = epoch.current
      const live = () => active && stamp === epoch.current
      try {
        const prev = latest.current
        const response = await api<Ship>(path + (prev ? '?known=' + prev.revision : ''))
        if (!live()) return
        const next = response.view ? response : prev
        if (!next) throw Error()
        if (next.view.expires && next.view.expires * 1000 <= Date.now()) throw new Fault(404)
        latest.current = next
        setShip(next)
        warn('')
        if (next.view.audience === 'family') {
          const keys = keysFor(next.view, item)
          const recover = !!incoming.value && next.view.wishes.some((w) => w.id === item)
          if (recover) keys[item] = incoming.value
          const v = await api<Service>(path + '/guest', { action: 'status', keys })
          if (!live()) return
          if (recover) {
            if (v.holds?.some((h) => h.wish === item && h.mine)) stored(item, incoming.value)
            else if (!v.owner) toast(t('gxCheckLink'))
            incoming.value = ''
          }
          setService(v)
        }
      } catch (e) {
        if (!live()) return
        setService(undefined)
        if (e instanceof Fault && [403, 404].includes(e.status)) {
          latest.current = undefined
          setShip(undefined)
          warn('gxNoView')
        } else warn('gxOffline')
      } finally {
        running = false
      }
    }
    recheck()
    const timer = window.setInterval(recheck, 12000)
    window.addEventListener('focus', recheck)
    window.addEventListener('online', recheck)
    document.addEventListener('visibilitychange', recheck)
    return () => {
      active = false
      clearInterval(timer)
      window.removeEventListener('focus', recheck)
      window.removeEventListener('online', recheck)
      document.removeEventListener('visibilitychange', recheck)
    }
  }, [slug, attempt])
  useEffect(() => {
    if (!ship?.view.expires) return
    const left = ship.view.expires * 1000 - Date.now()
    if (left > 2147483000) return
    const timer = setTimeout(
      () => {
        setShip(undefined)
        latest.current = undefined
        warn('gxNoView')
      },
      Math.max(0, left),
    )
    return () => clearTimeout(timer)
  }, [ship])
  async function act(action: string, wish: string) {
    if (!ship || mutating.current || service?.owner) return
    mutating.current = true
    setBusy(true)
    epoch.current++
    try {
      if (!ship.view.wishes.some((w) => w.id === wish)) return
      let secret = stored(wish)
      if (!tokenPattern.test(secret)) {
        secret = randomSecret()
        stored(wish, secret)
      }
      const data = await api<Service>(path + '/guest', {
        action,
        wish,
        secret,
        browser: browserKey(),
        keys: keysFor(ship.view, wish),
      })
      if (action === 'release') stored(wish, '')
      setService(data)
      warn('')
    } catch (e) {
      if (e instanceof Fault && e.status === 409) {
        toast(t('gxConflict'))
        stored(wish, '')
      } else toast(t(e instanceof Fault && e.status === 429 ? 'gxLimit' : 'gxOffline'))
      again((n) => n + 1)
    } finally {
      mutating.current = false
      setBusy(false)
    }
  }
  return (
    <>
      <SimpleHeader directory />
      <main className="bounds gx-guest">
        {error && (
          <div className="panel gx-alert" role="alert">
            {t(error)}{' '}
            {error !== 'gxNoView' && (
              <button className="btn" onClick={() => again((v) => v + 1)}>
                {t('retry')}
              </button>
            )}
          </div>
        )}
        {ship ? (
          <GiftSnapshot
            data={ship.view}
            published={ship.published}
            board={ship.id}
            initial={item}
            service={service}
            act={act}
            busy={busy}
          />
        ) : (
          !error && <p role="status">{t('loading')}</p>
        )}
      </main>
    </>
  )
}
type SnapshotProps = {
  data: BoardView
  published?: number
  initial?: string
  board?: string
  service?: Service
  busy?: boolean
  act?: (action: string, id: string) => void
}
function Purchase({ item, f, board }: { item: Idea; f: PublicOffer; board?: string }) {
  const { t, lang, toast } = useApp(),
    [reported, mark] = useState(false)
  return (
    <article className="gx-purchase">
      <div className="gx-flex">
        <b>{new URL(f.url).hostname.replace(/^www\./, '')}</b>
        <QuoteText v={f} />
      </div>
      <p>{fullEdition(f, t)}</p>
      <PriceDetails v={f} />
      <div className="gx-flex">
        <small>{t('gxSeen', dayText(f.seen, lang, true))}</small>
        <a className="btn slim" href={f.url} target="_blank" rel="noopener noreferrer nofollow ugc">
          {t('gxOpen')}
          <ExternalLink />
        </a>
      </div>
      {board && (
        <button
          className="quiet gx-report"
          disabled={reported}
          onClick={async () => {
            try {
              await api(giftPath + '/' + board + '/guest', { action: 'report', wish: item.id, offer: f.id })
              mark(true)
            } catch {
              toast(t('error'))
            }
          }}
        >
          {reported ? <Check /> : <Flag />}
          {t(reported ? 'gxReported' : 'gxReport')}
        </button>
      )}
    </article>
  )
}
function GiftDetail({ item, close, snapshot }: { item: Idea; close: () => void; snapshot: SnapshotProps }) {
  const { board, data, service, busy, act } = snapshot
  const { t, lang, toast } = useApp()
  const hold = service?.holds?.find((h) => h.wish === item.id)
  return (
    <GiftModal close={close} heading={item.title}>
      <div className="gx-stack">
        <div className="gx-detail-head">
          <Poster e={item} />
          <div>
            <strong>{fullEdition(item, t) || t('gxAnyEdition')}</strong>
            {item.kind === 'physical' && <p>{t(item.allowUsed ? 'gxUsed' : 'gxNewOnly')}</p>}
            {!!item.band && (
              <p>
                {t('gxTarget')} · {bandText(item.band, item.currency!, lang)}
              </p>
            )}
            {item.barcode && <small>{item.barcode}</small>}
          </div>
        </div>
        {data.audience === 'family' && (
          <div className="gx-reserve" aria-live="polite">
            {!board || service?.owner ? (
              <span>{t('gxOwner')}</span>
            ) : !service ? (
              <span>{t('gxChecking')}</span>
            ) : hold?.mine ? (
              <>
                <strong>
                  <BookmarkCheck />
                  {t(hold.purchased ? 'gxBought' : 'gxMine')}
                </strong>
                <p>{t('gxHeldUntil', dayText(hold.expires!, lang, true))}</p>
                <div className="actions">
                  {!hold.purchased && (
                    <button className="btn primary" disabled={busy} onClick={() => act?.('buy', item.id)}>
                      {t('gxBuy')}
                    </button>
                  )}
                  <button className="btn" disabled={busy} onClick={() => act?.('release', item.id)}>
                    {t('gxRelease')}
                  </button>
                </div>
                <button
                  className="quiet"
                  onClick={() => clipboard(giftUrl(board, item.id, stored(item.id)), toast, t)}
                >
                  <LockKeyhole />
                  {t('gxManage')}
                </button>
                <small>{t('gxKeepSecret')}</small>
              </>
            ) : hold ? (
              <strong>
                <Check />
                {t('gxHeld')}
              </strong>
            ) : (
              <>
                <button className="btn primary" disabled={busy} onClick={() => act?.('hold', item.id)}>
                  <Gift />
                  {t('gxHold')}
                </button>
                <small>{t('gxReserveHelp')}</small>
              </>
            )}
          </div>
        )}
        <section className="gx-stack">
          <h3>{t('gxShop')}</h3>
          {item.offers.length ? (
            <>
              <small>{t('gxAskCheck')}</small>
              {item.offers.map((f) => (
                <Purchase item={item} key={f.id + f.seen} board={board} f={f} />
              ))}
            </>
          ) : (
            <p>{t('gxNoOffers')}</p>
          )}
          <div className="actions">
            <button className="btn slim" onClick={() => clipboard(forSearch(item, t), toast, t)}>
              <Copy />
              {t('gxCopySearch')}
            </button>
            {board && data.audience === 'public' && (
              <button className="quiet" onClick={() => clipboard(giftUrl(board, item.id), toast, t)}>
                <Link2 />
                {t('copyLink')}
              </button>
            )}
          </div>
        </section>
      </div>
    </GiftModal>
  )
}

export function GiftSnapshot(props: SnapshotProps) {
  const { data, published, initial = '', service } = props
  const { t, lang, num } = useApp()
  const [q, query] = useState(''),
    [tab, change] = useState<'all' | 'owned' | 'wants'>('all')
  const [sys, platform] = useState(''),
    [kind, format] = useState(''),
    [more, expand] = useState(false)
  const [region, area] = useState(''),
    [language, tongue] = useState(''),
    [edition, version] = useState(''),
    [order, sort] = useState('fav'),
    [band, budget] = useState('')
  const [n, count] = useState(24),
    [item, select] = useState(initial),
    [single, focus] = useState(initial)
  const [compact, resize] = useState(() => window.matchMedia('(max-width:630px)').matches)
  useEffect(() => {
    const target = window.matchMedia('(max-width:630px)')
    const adapt = () => resize(target.matches)
    target.addEventListener('change', adapt)
    return () => target.removeEventListener('change', adapt)
  }, [])
  const groups = useMemo(() => searchTitles(data), [data])
  const options = useMemo(() => {
    const entries: PublicGame[] = [...data.owned, ...data.wishes]
    const set = (k: 'region' | 'boxLanguage' | 'edition') =>
      [...new Set(entries.map((e) => e[k] || '').filter(Boolean))].sort()
    const available = new Set(entries.map((e) => e.sys))
    return {
      platforms: systems.filter((s) => available.has(s.id)),
      regions: set('region'),
      languages: set('boxLanguage'),
      editions: set('edition'),
      bands: [
        ...new Set(data.wishes.map((w) => (w.band ? w.band + ' ' + w.currency : '')).filter(Boolean)),
      ].sort(),
    }
  }, [data])
  const pick = data.wishes.find((w) => w.id === item)
  const advanced = [region, language, edition, band].filter(Boolean).length
  function reset(all = false) {
    change('all')
    platform('')
    format('')
    area('')
    tongue('')
    version('')
    budget('')
    focus('')
    if (all) query('')
  }
  const term = norm(q),
    code = isCode(q)
  const filtered = useMemo(() => {
    const games = groups.filter(
      (g) =>
        (!single || g.ideas.some((w) => w.id === single)) &&
        (code ? [...g.owned, ...g.ideas].some((e) => e.barcode === q.trim()) : g.terms.includes(term)),
    )
    const matches = (x: PublicGame) =>
      (!code || x.barcode === q.trim()) &&
      (!sys || sys === x.sys) &&
      (!kind ||
        (kind === 'subscription'
          ? x.access === 'subscription'
          : x.kind === kind && x.access !== 'subscription')) &&
      (!language || x.boxLanguage === language) &&
      (!region || x.region === region) &&
      (!edition || x.edition === edition)
    const list = games
      .map((g) => {
        const ideas = g.ideas.filter(
          (w) =>
            (!single || w.id === single) && matches(w) && (!band || w.band + ' ' + w.currency === band),
        )
        const owned = band ? [] : g.owned.filter(matches)
        const rank =
          Number(ideas.some((w) => w.highlight)) * 4 +
          Number(owned.some((g) => g.pinned)) * 2 +
          Number(ideas.length > 0)
        return {
          ...g,
          poster:
            tab === 'wants' || !owned.length
              ? ideas.find((w) => w.poster)?.poster
              : owned.find((o) => o.poster)?.poster,
          ideas,
          owned,
          rank,
          other: !single && (ideas.length < g.ideas.length || owned.length < g.owned.length),
        }
      })
      .filter((g) => g.ideas.length || g.owned.length)
    const collator = new Intl.Collator(lang, { numeric: true, sensitivity: 'base' })
    list.sort((a, b) => (order === 'fav' ? b.rank - a.rank : 0) || collator.compare(a.title, b.title))
    const owns = list.filter((g) => g.owned.length),
      wants = list.filter((g) => g.ideas.length)
    const countCodes = code
      ? games.reduce((s, g) => s + [...g.owned, ...g.ideas].filter((e) => e.barcode === q.trim()).length, 0)
      : 0
    return {
      countCodes,
      total: games.length,
      counts: { all: list.length, owned: owns.length, wants: wants.length },
      rows: tab === 'owned' ? owns : tab === 'wants' ? wants : list,
    }
  }, [groups, term, code, single, sys, kind, language, region, edition, order, band, lang, tab])
  useEffect(() => count(24), [q, sys, kind, tab, language, region, edition, band, single, order])
  const mainOptions = (label: string, v: string, set: (x: string) => void, items: string[]) => (
    <select aria-label={t(label)} value={v} onChange={(e) => set(e.target.value)}>
      <option value="">{t(label)}</option>
      {items.map((k) => (
        <option key={k}>{k}</option>
      ))}
    </select>
  )
  return (
    <div className="gx-view">
      <header className="gx-profile">
        <div className="gx-monogram" aria-hidden="true">
          {[...data.name][0]?.toUpperCase() || '1'}
        </div>
        <div className="gx-name">
          <div className="gx-kicker">
            {data.audience === 'public' ? <Globe /> : <Link2 />}
            {t(data.audience === 'public' ? 'gxPublic' : 'gxFamily')}
          </div>
          <h1>{data.name}</h1>
          <p>
            {data.label}
            {published && <> · {t('gxUpdated', dayText(published, lang))}</>}
            {!!data.expires && <> · {t('gxUntil', dayText(data.expires, lang))}</>}
          </p>
          {(data.owned.some((g) => g.poster) || data.wishes.some((w) => w.poster)) && <ArtCredit />}
        </div>
        <div className="gx-deck" aria-hidden="true">
          <div>
            <Heart />
          </div>
          <div>
            <Gift />
          </div>
        </div>
      </header>
      {single && (
        <div className="gx-flex">
          <span>{data.wishes.some((w) => w.id === single) ? t('gxWantDetails') : t('gxWithdrawn')}</span>
          <button
            className="quiet"
            onClick={() => {
              reset(true)
              const u = new URL(location.href)
              u.searchParams.delete('item')
              history.replaceState(null, '', u)
            }}
          >
            {t('gxViewAll')}
            <ArrowRight />
          </button>
        </div>
      )}
      <div className="gx-public-filters">
        <div className="gx-query">
          <label className="gx-search">
            <Search />
            <input
              type="search"
              placeholder={t('gxFind')}
              aria-label={t('gxFind')}
              value={q}
              onChange={(e) => {
                query(e.target.value)
                focus('')
              }}
            />
          </label>
          <select aria-label={t('platform')} value={sys} onChange={(e) => platform(e.target.value)}>
            <option value="">{t(compact ? 'platform' : 'gxAnySystem')}</option>
            {options.platforms.map((s) => (
              <option key={s.id} value={s.id}>
                {compact ? hardware(s.id).short : hardware(s.id).name}
              </option>
            ))}
          </select>
          <select aria-label={t('format')} value={kind} onChange={(e) => format(e.target.value)}>
            <option value="">{t(compact ? 'format' : 'gxAnyFormat')}</option>
            <option value="physical">{t('physical')}</option>
            <option value="digital">{t('digital')}</option>
            <option value="subscription">{t('item_subscription')}</option>
          </select>
          <button
            aria-label={t('filters')}
            className="btn"
            aria-expanded={more}
            onClick={() => expand(!more)}
          >
            <SlidersHorizontal />
            {advanced || null}
          </button>
        </div>
        {more && (
          <div className="gx-advanced">
            {mainOptions('gxAnyRegion', region, area, options.regions)}
            {mainOptions('gxAnyLanguage', language, tongue, options.languages)}
            {mainOptions('gxAnyEdition', edition, version, options.editions)}
            <select aria-label={t('gxTarget')} value={band} onChange={(e) => budget(e.target.value)}>
              <option value="">{t('gxAnyBudget')}</option>
              {options.bands.map((b) => (
                <option key={b} value={b}>
                  {bandText(+b[0], b.slice(2), lang)}
                </option>
              ))}
            </select>
            <select aria-label={t('gxSort')} value={order} onChange={(e) => sort(e.target.value)}>
              <option value="fav">{t('gxFavoritesFirst')}</option>
              <option value="az">{t('gxAz')}</option>
            </select>
          </div>
        )}
      </div>
      <div className="gx-flex">
        <div className="gx-tabs">
          {(['all', 'owned', 'wants'] as const).map((v, i) => (
            <button key={v} aria-pressed={tab === v} onClick={() => change(v)}>
              {t(['gxAll', 'gxHas', 'gxWants'][i])}
              <span>{num(filtered.counts[v])}</span>
            </button>
          ))}
        </div>
        {!!(term || sys || kind || advanced) && (
          <button className="quiet" onClick={() => reset(true)}>
            <X />
            {t('clear')}
          </button>
        )}
      </div>
      <div className="gx-flex gx-result" role="status">
        <span>{t('gxResults', num(filtered.rows.length))}</span>
        <span>{t('gxPublicHelp')}</span>
      </div>
      {filtered.countCodes > 1 && <p className="gx-alert">{t('gxBarcodeMany')}</p>}
      {!filtered.rows.length && (
        <div className="panel gx-empty">
          <Search />
          <h2>{filtered.total ? t('gxFilterNone') : t('gxNothing', data.name)}</h2>
          {code && <p>{t('gxNoCode')}</p>}
          {!!published && <p>{t('gxUpdated', dayText(published, lang))}</p>}
          <button className="btn" onClick={() => reset(!filtered.total)}>
            {t(filtered.total ? 'gxOther' : 'clear')}
          </button>
        </div>
      )}
      <div className="gx-rows">
        {filtered.rows.slice(0, n).map((g) => (
          <article className="panel gx-row" key={g.title}>
            <Poster e={g} />
            <div className="gx-row-info">
              <h2>
                {g.title}
                {g.owned.some((v) => v.pinned) && <Star aria-label={t('gxPinned')} />}
              </h2>
              {g.owned.map((o, i) => (
                <div className="gx-edition" key={i}>
                  <span className="gx-status">
                    <Check />
                    {t(o.access === 'subscription' ? 'gxSubscription' : 'gxHas')}
                  </span>
                  <span>{fullEdition(o, t)}</span>
                </div>
              ))}
              {g.ideas.map((w) => {
                const hold = service?.holds?.find((h) => h.wish === w.id)
                return (
                  <button key={w.id} className="gx-idea" onClick={() => select(w.id)}>
                    <span className="gx-edition">
                      <span className="gx-status gx-want">
                        <Heart fill={w.highlight ? 'currentColor' : 'none'} />
                        {t(w.highlight ? 'gxSpecial' : 'gxWants')}
                      </span>
                      <span>
                        {fullEdition(w, t) || t('gxAnyEdition')}
                        {!!w.band && <> · {bandText(w.band, w.currency!, lang)}</>}
                      </span>
                    </span>
                    <span className="gx-choice">
                      {hold ? (
                        <>
                          <Check />
                          {t(hold.mine ? 'gxMine' : 'gxHeld')}
                        </>
                      ) : w.offers.length === 1 ? (
                        <QuoteText v={w.offers[0]} />
                      ) : (
                        t(w.offers.length ? 'gxShop' : 'gxWantDetails')
                      )}
                      <ChevronRight />
                    </span>
                  </button>
                )
              })}
              {g.other && (
                <button
                  className="quiet gx-other"
                  onClick={() => {
                    reset()
                    query(g.title)
                  }}
                >
                  {t('gxOther')}
                  <ArrowRight />
                </button>
              )}
            </div>
          </article>
        ))}
      </div>
      {n < filtered.rows.length && (
        <button className="btn gx-more" onClick={() => count(n + 36)}>
          {t('moreGames')}
        </button>
      )}
      {pick && <GiftDetail item={pick} close={() => select('')} snapshot={props} />}
    </div>
  )
}
