import { createContext, useContext, useEffect, useRef, useState, type ReactNode } from 'react'
import { Check, ChevronRight, Heart, X, Search } from 'lucide-react'
import {
  type Account,
  type System,
  type Game,
  type Badge,
  has,
  hardware,
  norm,
  only,
  nativePlatform,
  collected,
} from './library'
import { formatMessage } from './words'
import type { Session } from './api'
export const languages = { es: 'Español', en: 'English', fr: 'Français', de: 'Deutsch' }
export type Lang = keyof typeof languages
export type Theme = 'dark' | 'light'
export type Page =
  | 'library'
  | 'systems'
  | 'console'
  | 'ledger'
  | 'awards'
  | 'stats'
  | 'profile'
  | 'lists'
  | 'dots'
  | 'guest'
  | 'directory'
  | 'gifts'
export type Route = { page: Page; system?: System; filter?: string; phys?: boolean; list?: string }
export type Overlay = {
  csv?: () => void
  draft?: Game
  edition?: string
  ids?: number[]
  type:
    | 'files'
    | 'bulk'
    | 'merge'
    | 'covers'
    | 'archive'
    | 'pickSystem'
    | 'add'
    | 'copy'
    | 'detail'
    | 'steam'
    | 'demo'
    | 'share'
    | 'links'
    | 'refreshShare'
    | 'pick'
    | 'badges'
    | 'profile'
    | 'auth'
    | 'api'
    | 'organize'
    | 'createList'
    | 'rename'
    | 'removeList'
    | 'badge'
  id?: number
  copy?: string
  sys?: System
  tab?: string
  scope?: string
  badge?: string
  physical?: boolean
}
export type T = (key: string, ...args: (number | string)[]) => string
export const locale = (lang: Lang) => ({ es: 'es-ES', en: 'en-GB', fr: 'fr-FR', de: 'de-DE' })[lang]
export function translate(lang: Lang): T {
  const i = Object.keys(languages).indexOf(lang)
  return (key, ...args) => formatMessage(i, key, ...args)
}
export const compact = (n: number, lang: Lang) =>
  new Intl.NumberFormat(locale(lang), { useGrouping: 'always', maximumFractionDigits: 1 }).format(n)
export const money = (n: string | number, lang: Lang) =>
  n === ''
    ? '—'
    : new Intl.NumberFormat(locale(lang), { style: 'currency', currency: 'EUR' }).format(Number(n))
export const dateFmt = (s: string, lang: Lang) =>
  s ? new Intl.DateTimeFormat(locale(lang), { dateStyle: 'medium' }).format(new Date(s + 'T12:00:00')) : '—'
export const badgeTitle = (b: Badge, t: T) =>
  b.sys ? hardware(b.sys).name + ' · ' + t(b.type === 'physical' ? 'badgePhysical' : 'badgeSet') : t(b.type)
export type AppContext = {
  acc: Account
  feedback: string
  lang: Lang
  theme: Theme
  t: T
  num: (n: number) => string
  route: Route
  overlay: Overlay | null
  navigate: (target: Route, replace?: boolean) => void
  open: (o: Overlay) => void
  close: () => void
  back: () => void
  toast: (txt: string) => void
  setLang: (l: Lang) => void
  mode: Theme | 'system'
  setMode: (value: Theme | 'system') => void
  mutate: (fn: (v: Account) => void, msg?: string) => Promise<boolean>
  session: Session
  reload: (announce?: boolean) => Promise<void>
  logout: () => Promise<void>
  busy: boolean
}
export const Ctx = createContext<AppContext>(null!)
export const useApp = () => useContext(Ctx)
export function Modal({
  heading,
  children,
  wide = false,
  sub,
  footer,
  back = false,
}: {
  heading: string
  children: ReactNode
  wide?: boolean
  sub?: ReactNode
  footer?: ReactNode
  back?: boolean
}) {
  const { t, close, back: pop, feedback } = useApp()
  const dialog = useRef<HTMLDialogElement>(null)
  const down = useRef(false)
  useEffect(() => {
    const node = dialog.current!,
      active = document.activeElement as HTMLElement
    node.showModal()
    const lock = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    const focus = node.querySelector<HTMLElement>('[data-autofocus]')
    if (focus) focus.focus()
    return () => {
      node.close()
      document.body.style.overflow = lock
      if (active?.isConnected) active.focus({ preventScroll: true })
    }
  }, [])
  function outside(e: React.MouseEvent<HTMLDialogElement>) {
    const r = dialog.current!.getBoundingClientRect()
    return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom
  }
  return (
    <dialog
      className={'dialog' + (wide ? ' wide' : '')}
      ref={dialog}
      aria-labelledby="dialog-title"
      onCancel={(e) => {
        e.preventDefault()
        back ? pop() : close()
      }}
      onMouseDown={(e) => (down.current = outside(e))}
      onClick={(e) => {
        if (e.target === dialog.current && down.current && outside(e)) close()
      }}
    >
      <div className="dialog-shell">
        <div className="dialog-top">
          {back && (
            <button className="iconBtn" onClick={pop} aria-label={t('back')}>
              <ChevronRight style={{ transform: 'rotate(180deg)' }} />
            </button>
          )}
          <div>
            <h2 id="dialog-title">{heading}</h2>
            {sub && <p className="muted mini">{sub}</p>}
          </div>
          <button
            type="button"
            className="iconBtn last"
            onClick={close}
            title={t('close')}
            aria-label={t('close')}
          >
            <X />
          </button>
        </div>
        <div className="dialog-content" tabIndex={0} role="region" aria-labelledby="dialog-title">
          {children}
        </div>
        {footer && <div className="dialog-foot">{footer}</div>}
        {feedback && (
          <div className="toast" role="status">
            {feedback}
          </div>
        )}
      </div>
    </dialog>
  )
}
export function Choice<TK extends string>({
  label,
  value,
  options,
  onChange,
}: {
  label: string
  value: TK
  options: [TK, string][]
  onChange: (value: TK) => void
}) {
  return (
    <div className="choices" role="group" aria-label={label}>
      {options.map(([k, label]) => (
        <button key={k} type="button" aria-pressed={k === value} onClick={() => onChange(k)}>
          {label}
        </button>
      ))}
    </div>
  )
}
export function SearchInput({
  v,
  change,
  hint,
  auto = false,
}: {
  v: string
  change: (v: string) => void
  hint?: string
  auto?: boolean
}) {
  const { t } = useApp()
  return (
    <label className="search">
      <Search />
      <input
        type="search"
        placeholder={hint || t('search')}
        aria-label={hint || t('search')}
        data-autofocus={auto || undefined}
        value={v}
        onChange={(e) => change(e.target.value)}
      />
    </label>
  )
}
export function PageTop({
  title,
  sub,
  children,
}: {
  title: string
  sub?: ReactNode
  children?: ReactNode
}) {
  return (
    <div className="page-top">
      <div>
        <h1>{title}</h1>
        {sub && <div className="muted page-sub">{sub}</div>}
      </div>
      <div className="actions">{children}</div>
    </div>
  )
}
export function Field({ label, children, cls = '' }: { label: string; children: ReactNode; cls?: string }) {
  return (
    <label className={'field ' + cls}>
      <span>{label}</span>
      {children}
    </label>
  )
}
export function Progress({
  value,
  total,
  label,
  fill,
}: {
  value: number
  total: number
  label: string
  fill?: string
}) {
  return (
    <div
      className="progress"
      aria-label={label}
      role="progressbar"
      aria-valuemax={total || 1}
      aria-valuemin={0}
      aria-valuenow={Math.min(value, total)}
    >
      <span style={{ width: Math.min(100, (100 * value) / (total || 1)) + '%', background: fill }} />
    </div>
  )
}
import { TitleCover } from './Posters'
export function Cover({
  g,
  small = false,
}: {
  g: Pick<Game, 'art' | 'name'> &
    Partial<Pick<Game, 'id' | 'cover' | 'artChosen' | 'year' | 'platforms' | 'copies' | 'wikidata'>>
  small?: boolean
}) {
  if (g.cover)
    return (
      <span aria-hidden="true" className={'cover owned-cover' + (small ? ' tiny' : '')}>
        <img decoding="async" loading="lazy" alt="" src={g.cover} />
      </span>
    )
  if (g.name && !g.artChosen && (!g.id || g.id > 1536 || g.wikidata))
    return <TitleCover g={g} small={small} />
  const id = g.id || 0,
    art = g.art
  const key = art < 8,
    j = key ? art : art - 8,
    cols = key ? 4 : 6,
    rows = key ? 2 : 4
  const variation = id > 32 && id < 1501
  const shift = variation ? (Math.floor(id / 32) * 31) % 280 : 0
  const bh = key ? 126 : 102
  const style: React.CSSProperties = {
    backgroundImage: 'url(/art/' + (key ? 'key' : 'pack') + '.webp)',
    backgroundPosition: '0 0',
    backgroundSize: '100% 100%',
    width: cols * 102 + '%',
    height: rows * bh + '%',
    left: -1 - (j % cols) * 102 + '%',
    top: -(bh - 100) / 2 - Math.floor(j / cols) * bh + '%',
    filter: shift ? 'hue-rotate(' + shift + 'deg) saturate(.88)' : '',
  }
  const word = g.name.split(' ').reduce((n, w) => Math.max(n, w.length), 0)
  const size = Math.min(
    18,
    g.name.length > 44 ? 7.2 : g.name.length > 26 ? 9.3 : 18,
    (variation ? 141 : [106, 128, 112, 89, 115, 127, 94, 123][art % 8]) / Math.max(6, word),
  )
  return (
    <span
      aria-hidden="true"
      className={'cover font-' + (art % 8) + (small ? ' tiny' : '') + (variation ? ' varied' : '')}
    >
      <span className="cover-art" style={style} />
      {!small && (
        <span
          className="cover-word"
          style={
            variation || g.name.length > 12 || (art >= 8 && word >= 7)
              ? { fontSize: size + 'cqi' }
              : undefined
          }
        >
          {g.name}
        </span>
      )}
    </span>
  )
}
export function Fav({ g }: { g: Game }) {
  const { mutate, t } = useApp()
  return (
    <button
      className={'heart' + (g.fav ? ' liked' : '')}
      title={t(g.fav ? 'unfavor' : 'favor')}
      aria-label={t(g.fav ? 'unfavor' : 'favor') + ' · ' + g.name}
      aria-pressed={g.fav}
      onClick={() =>
        mutate((a) => {
          a.games.find((k) => k.id === g.id)!.fav = !g.fav
        })
      }
    >
      <Heart fill={g.fav ? 'currentColor' : 'none'} />
    </button>
  )
}
export function RangePicker({
  offset,
  total,
  step,
  end,
  go,
}: {
  offset: number
  total: number
  step: number
  end: number
  go: (index: number) => void
}) {
  const { t, num } = useApp()
  const range = (i: number, last: number) => num(i + 1) + '–' + num(Math.min(last, total))
  if (total <= step * 2)
    return <span className="mini muted">{t('shown', num(Math.min(end, total)), num(total))}</span>
  return (
    <div className="range-picker">
      <span aria-live="polite" className="mini muted">
        {t('shown', range(offset, end), num(total))}
      </span>
      <label>
        <span>{t('jump')}</span>
        <select value={offset} onChange={(e) => go(Number(e.target.value))}>
          {Array.from({ length: Math.ceil(total / step) }, (_, j) => (
            <option key={j} value={j * step}>
              {range(j * step, (j + 1) * step)}
            </option>
          ))}
        </select>
      </label>
    </div>
  )
}
export function Grid({
  games,
  step = 24,
  mode = 'normal',
  sys,
  phys = false,
  action,
}: {
  games: Game[]
  step?: number
  mode?: 'normal' | 'set' | 'select'
  sys?: System
  phys?: boolean
  action?: (g: Game) => ReactNode
}) {
  const { t, open } = useApp(),
    [n, set] = useState(step),
    [start, setStart] = useState(0)
  const ref = useRef<HTMLDivElement>(null)
  const offset = start < games.length ? start : 0
  const rows = games.slice(offset, offset + n)
  function jump(i: number) {
    setStart(i)
    set(step)
    requestAnimationFrame(() => {
      ref.current?.scrollIntoView({ block: 'start' })
      ref.current?.querySelector('button')?.focus({ preventScroll: true })
    })
  }
  return (
    <>
      <div className="shelf" ref={ref}>
        {rows.map((g) => {
          const owned = mode === 'set' && sys ? collected(g, sys, phys) : has(g, sys, phys),
            missing = mode === 'set' && !owned
          const subtitle = missing
            ? has(g, sys)
              ? t(sys && collected(g, sys) ? 'noPhysical' : 'item_subscription')
              : t('absent')
            : mode === 'set'
              ? t('owned')
              : t(g.state)
          return (
            <article key={g.id} className={'game-cell' + (missing ? ' gap-cell' : '')}>
              <button
                className="poster"
                onClick={() => open({ type: 'detail', id: g.id, sys, physical: phys })}
                title={t('view') + ' · ' + g.name}
              >
                <Cover g={g} />
                {mode === 'set' ? (
                  <span className={'tag on-poster ' + (owned ? 'positive' : 'warm')}>
                    {owned ? <Check /> : null}
                    {subtitle}
                  </span>
                ) : (
                  only(g) && (
                    <span className="tag on-poster">
                      {hardware(nativePlatform(g)!).short} · {t('exclusive')}
                    </span>
                  )
                )}
                <span className="game-name">{g.name}</span>
                <span className="game-meta">
                  {mode === 'set' || !has(g) ? (
                    t(g.genre === 'unknown' ? 'noGenre' : g.genre)
                  ) : (
                    <>
                      <i className={'state-dot ' + g.state} />
                      {subtitle}
                      <span className="paper-dot">·</span>
                      {hardware(sys || g.copies[0]?.sys || g.platforms[0]).short}
                      {!sys && g.copies.length > 1 && (
                        <span title={t('myCopies') + ' · ' + g.copies.length}>+{g.copies.length - 1}</span>
                      )}
                    </>
                  )}
                </span>
              </button>
              {mode === 'normal' && has(g) && <Fav g={g} />}
              {missing && (
                <button
                  type="button"
                  className="btn slim tint full"
                  onClick={() => open({ type: 'copy', id: g.id, sys, physical: phys })}
                >
                  + {t('add')}
                </button>
              )}
              {action?.(g)}
            </article>
          )
        })}
      </div>
      {games.length > step && (
        <div className="more">
          <RangePicker go={jump} offset={offset} total={games.length} step={step} end={offset + n} />
          {offset + n < games.length && (
            <button onClick={() => set(n + step)} className="btn">
              {t('moreGames')}
            </button>
          )}
        </div>
      )}
    </>
  )
}
export const matchGame = (g: Game, value: string, account?: Account) => {
  if (!value) return true
  const q = norm(value)
  const year = q.match(/^(.+) (19[5-9]\d|20\d\d)$/)
  const match = (title: string) => {
    const text = norm(title)
    return text.includes(q) || (!!year && String(g.year) === year[2] && text.includes(year[1]))
  }
  return (
    match(g.name + ' ' + g.studio + ' ' + (g.year || '')) ||
    !!account?.search?.[g.id]?.some(match) ||
    g.copies.some((c) =>
      norm([c.edition, c.region, c.barcode, c.store, c.boxLanguage].join(' ')).includes(q),
    )
  )
}
export function Empty({ text, action }: { text?: string; action?: ReactNode }) {
  const { t } = useApp()
  return (
    <div className="empty">
      <Search />
      <h3>{text || t('noResults')}</h3>
      {action}
    </div>
  )
}
export async function clipboard(txt: string, toast: (s: string) => void, t: T) {
  try {
    await navigator.clipboard.writeText(txt)
    toast(t('copied'))
  } catch {
    toast(t('copyFail'))
  }
}
export function Artwork({ item }: { item: { title: string; art?: number; poster?: string } }) {
  const [failed, fail] = useState('')
  const token = item.poster
  if (!token || failed === token || !/^[A-Za-z0-9_-]{43}$/.test(token))
    return <Cover g={{ name: item.title, art: item.art || 0 }} small />
  return (
    <span className="cover owned-cover tiny" aria-hidden="true">
      <img
        key={token}
        src={'/api/v1/artwork/' + token}
        alt=""
        loading="lazy"
        decoding="async"
        onError={() => fail(token)}
      />
    </span>
  )
}
export function ArtCredit() {
  const { t } = useApp()
  return (
    <small className="art-credit">
      {t('igdbArt')}{' '}
      <a href="https://www.igdb.com/" target="_blank" rel="noreferrer">
        IGDB
      </a>
    </small>
  )
}
