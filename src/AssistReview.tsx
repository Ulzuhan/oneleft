import { useEffect, useRef, useState, type ReactNode } from 'react'
import {
  ArrowRight,
  ArrowUpRight,
  Check,
  CircleAlert,
  FileInput,
  Gift,
  Globe2,
  ImagePlus,
  LockKeyhole,
  RefreshCw,
  Rows3,
  ShieldCheck,
  X,
} from 'lucide-react'
import { api, Fault } from './api'
import { useApp, locale, type T } from './context'
import { GiftModal, GiftSnapshot } from './GiftPublic'
import { translations } from './words'
import type { AssistTask } from './mcp'
import type { BoardView, GiftPlan } from './gifts'
import { cardById, hardware, isSystem, type Game, type System } from './library'
import { privateImage } from './images'

type Changes = Record<string, { added: number; removed: number; updated: number }>
type Data = Record<string, unknown>
type Pick = {
  game: number
  title: string
  source: 'upload' | 'igdb' | 'remove' | 'copy'
  before: string
  after?: string
  chosen: boolean
  systems: System[]
  system?: System
  edition?: string
  same?: boolean
  candidate?: { title: string; source: string; systems: string[]; year: number; flags: string[] }
}
type Preview = {
  operation?: string
  newLinks?: string[]
  previous?: GiftPlan
  plan?: GiftPlan
  view?: BoardView
  url?: string
  linkUp?: string
  items?: Pick[]
  target?: { title: string }
  before?: Data
  after?: Data
  beforeGames?: Game[]
  afterGames?: Game[]
  affected?: string[]
  skipped?: string[]
  duplicate?: boolean
  progress?: boolean
  withdraws?: { label: string; audience: string }[]
  reported?: number
  classic?: {
    cards: { title: string; review?: string }[]
    name: string
    audience: string
    bio?: string
    label?: string
    badges?: string[]
  }
  oldClassic?: { cards: { title: string }[] }
  scope?: { before: Data; after: Data; files: number }
  rows?: { title: string; appid: number; target: number; targetTitle?: string; minutes?: number }[]
}
type Review = {
  id: string
  name: string
  kind: string
  expires: number
  proof: string
  blocked: boolean
  preview: Preview
  summary: {
    changes?: Changes
    stable?: boolean
    withdrawn?: number
    steam?: { added: number; matched: number; updated: number }
    remaining?: number
  }
}
type Result = {
  status: string
  summary?: { url?: string; public?: { url: string }; updated?: number; kept?: number }
}
type Toggle = {
  item: Pick
  put: (game: number, file?: File) => Promise<void>
  busy: boolean
  skip: boolean
  toggle: () => void
}
const endpoint = (id: string) => '/api/v1/tasks/' + encodeURIComponent(id)
const icons = { gift: Gift, profile: Globe2, covers: ImagePlus, library: Rows3, import: FileInput }
function label(t: T, op: string) {
  return Object.hasOwn(translations, 'axOp_' + op) ? t('axOp_' + op) : t('gxReview')
}
function reviewDate(n: number, lang: Parameters<typeof locale>[0]) {
  return new Date(n * 1000).toLocaleString(locale(lang), { dateStyle: 'medium', timeStyle: 'short' })
}
function TaskIcon({ kind }: { kind: string }) {
  const Icon = Object.hasOwn(icons, kind) ? icons[kind as keyof typeof icons] : ShieldCheck
  return (
    <span className="ax-icon">
      <Icon aria-hidden="true" />
    </span>
  )
}
function removeQuery() {
  const u = new URL(location.href)
  u.searchParams.delete('task')
  history.replaceState(history.state, '', u)
}
type Props = { tasks: AssistTask[]; onDone: (id: string, changed: boolean) => void }
export function TaskInbox({ tasks, onDone }: Props) {
  const { t, lang } = useApp()
  const [selection, select] = useState<AssistTask | undefined>(() =>
    tasks.find((x) => x.id === new URL(location.href).searchParams.get('task')),
  )
  const [missing, mark] = useState(() => new URL(location.href).searchParams.has('task') && !selection)
  function pick(item?: AssistTask) {
    mark(false)
    if (!item) removeQuery()
    else {
      const u = new URL(location.href)
      u.searchParams.set('task', item.id)
      history.replaceState(history.state, '', u)
    }
    select(item)
  }
  if (!tasks.length && !selection && !missing) return null
  return (
    <>
      {missing && (
        <p role="status" className="notice">
          {t('axExpired')}{' '}
          <button className="quiet" onClick={() => pick()}>
            {t('close')}
          </button>
        </p>
      )}
      {!!tasks.length && (
        <section className="ax-inbox panel" aria-labelledby="ax-pending">
          <div className="between">
            <h2 id="ax-pending">
              {t('pendingApproval')} <span className="tag">{tasks.length}</span>
            </h2>
            <ShieldCheck aria-hidden="true" />
          </div>
          {tasks.map((item) => (
            <button type="button" key={item.id} className="ax-request" onClick={() => pick(item)}>
              <TaskIcon kind={item.kind} />
              <span>
                <strong>{label(t, item.operation)}</strong>
                <small>
                  <bdi>{item.name}</bdi> · {t('expiresAt', reviewDate(item.expires, lang))}
                </small>
              </span>
              <span className="ax-line-action">
                {t('gxReview')} <ArrowRight />
              </span>
            </button>
          ))}
        </section>
      )}
      {selection && <ReviewTask key={selection.id} item={selection} close={() => pick()} onDone={onDone} />}
    </>
  )
}

function ReviewTask({
  item,
  close,
  onDone,
}: {
  item: AssistTask
  close: () => void
  onDone: Props['onDone']
}) {
  const { t, lang, toast } = useApp()
  const [data, show] = useState<Review>()
  const [reply, finish] = useState<Result>()
  const [busy, wait] = useState(true)
  const [skipped, skip] = useState<number[]>([])
  const [error, warn] = useState('')
  const [stale, changed] = useState(false)
  const [agreed, agree] = useState(false)
  const [keyOK, markKey] = useState(false)
  const key = useRef<HTMLInputElement>(null)
  const deciding = useRef(false)
  const live = useRef(true)
  const path = endpoint(item.id)
  const p = data?.preview
  const picks = p?.items?.filter((v) => !skipped.includes(v.game))
  const blocked =
    !!picks && (!picks.some((v) => !v.same) || picks.some((v) => v.source !== 'remove' && !v.after))
  const sensitive =
    !!p?.view ||
    !!p?.classic ||
    !!p?.scope ||
    ['withdraw', 'deleteList', 'removeWish', 'discard', 'merge', 'undo'].includes(item.operation) ||
    !!p?.duplicate ||
    !!data?.summary.withdrawn
  const disabled = busy || !data || stale || blocked || (sensitive && !agreed) || (!!p?.linkUp && !keyOK)
  const [loadID, reload] = useState(0)
  useEffect(() => {
    live.current = true
    let active = true
    wait(true)
    warn('')
    changed(false)
    agree(false)
    show(undefined)
    markKey(false)
    api<Review>(path)
      .then((v) => {
        if (active) show(v)
      })
      .catch((e) => {
        if (active)
          warn(
            e instanceof Fault && [400, 403, 404, 409].includes(e.status) ? 'axExpired' : 'connectionIssue',
          )
      })
      .finally(() => {
        if (active) wait(false)
      })
    return () => {
      live.current = false
      active = false
    }
  }, [path, loadID])
  async function put(game: number, file?: File) {
    if (busy) return
    wait(true)
    warn('')
    try {
      const image = file ? await privateImage(file, true) : undefined
      if (!live.current) return
      await api(path + '/upload', { gameId: game, image })
      const next = await api<Review>(path)
      if (live.current) {
        show(next)
        agree(false)
      }
    } catch (e) {
      if (e instanceof Fault && [404, 409].includes(e.status)) changed(true)
      warn(file ? 'badPhoto' : 'axProviderFailed')
    } finally {
      wait(false)
    }
  }
  async function decide(approve: boolean) {
    if (deciding.current || busy || (approve && disabled)) return
    deciding.current = true
    wait(true)
    warn('')
    try {
      const result = await api<Result>(path, {
        approve,
        proof: data?.proof,
        key: approve ? key.current?.value : undefined,
        skip: approve ? skipped : undefined,
      }).catch(async (error: unknown) => {
        // A response may be lost after the owner’s decision was saved.
        if (!live.current || (error instanceof Fault && error.status < 500 && error.status !== 409))
          throw error
        const status = await api<Result>(path + '/status').catch(() => undefined)
        if (
          status &&
          (approve ? ['approved', 'sending', 'uncertain'] : ['rejected']).includes(status.status)
        )
          return status
        throw error
      })
      if (!live.current) return
      onDone(item.id, approve && result.status === 'approved')
      if (
        approve &&
        (result.status !== 'approved' ||
          result.summary?.url ||
          result.summary?.public?.url ||
          item.kind === 'covers')
      )
        finish(result)
      else {
        close()
        toast(t(approve ? 'saved' : 'cancelled'))
      }
    } catch (e) {
      if (e instanceof Fault && [400, 403, 404, 409].includes(e.status)) {
        changed(true)
        agree(false)
        warn('axChanged')
      } else warn(e instanceof Fault && e.status === 507 ? 'storageLimit' : 'connectionIssue')
    } finally {
      deciding.current = false
      if (key.current) key.current.value = ''
      markKey(false)
      wait(false)
    }
  }
  const link = reply?.summary?.url || reply?.summary?.public?.url
  return (
    <GiftModal
      heading={label(t, item.operation)}
      wide={!!p && !reply}
      close={busy && data ? () => {} : close}
      footer={
        reply ? (
          <button className="btn primary" onClick={close}>
            {t('close')}
          </button>
        ) : (
          <div className="ax-review-foot">
            {sensitive && !stale && (
              <label className="gx-check">
                <input
                  type="checkbox"
                  checked={agreed}
                  disabled={busy}
                  onChange={(e) => agree(e.target.checked)}
                />
                {t(p?.view || p?.classic ? 'axAudienceOK' : 'axChecked')}
              </label>
            )}
            {error && (
              <div className="ax-warning" role="alert">
                <span>{t(error)}</span>
                <button className="quiet" disabled={busy} onClick={() => reload((n) => n + 1)}>
                  <RefreshCw />
                  {t('reviewExtras')}
                </button>
              </div>
            )}
            <div className="actions">
              <button className="quiet red" disabled={busy} onClick={() => decide(false)}>
                <X />
                {t('reject')}
              </button>
              <button
                className={
                  'btn ' +
                  (item.operation === 'withdraw' || item.operation === 'deleteList' ? 'danger' : 'primary')
                }
                disabled={disabled}
                onClick={() => decide(true)}
              >
                <Check />
                {t(
                  p?.linkUp
                    ? 'gxShorten'
                    : p?.view
                      ? 'gxPublish'
                      : item.operation === 'withdraw'
                        ? 'gxRevoke'
                        : 'confirm',
                )}
              </button>
            </div>
          </div>
        )
      }
    >
      {reply ? (
        <div className="ax-result" role="status">
          {reply.status === 'approved' ? (
            <>
              <Check />
              <h3>{t('saved')}</h3>
              {link && (
                <a className="btn slim" href={link} target="_blank" rel="noreferrer">
                  {t('axVisit')}
                  <ArrowUpRight />
                </a>
              )}
              {item.kind === 'covers' && (
                <p>{t('axCoverSaved', reply.summary?.updated ?? 0, reply.summary?.kept ?? 0)}</p>
              )}
            </>
          ) : (
            <>
              <CircleAlert />
              <p>{t('axLinkUncertain')}</p>
            </>
          )}
        </div>
      ) : (
        <>
          <div className="ax-context">
            <TaskIcon kind={item.kind} />
            <div>
              <bdi>{item.name}</bdi>
              <small>{t('expiresAt', reviewDate(item.expires, lang))}</small>
            </div>
          </div>
          {busy && (
            <div role="status" className="ax-working">
              {t('loading')}
            </div>
          )}
          {data && p && (
            <div className="ax-content">
              {p.linkUp ? (
                <div className="ax-linkup">
                  <b>{t('gxDestination')}</b>
                  <p dir="ltr">{p.linkUp}</p>
                  <label className="gx-field">
                    {t('gxLinkKey')}
                    <input
                      ref={key}
                      type="password"
                      autoComplete="off"
                      spellCheck={false}
                      disabled={busy}
                      onInput={(e) => markKey(/^lk_live_[a-f0-9]{48}$/.test(e.currentTarget.value))}
                    />
                  </label>
                  <p>{t('axOnlyLink')}</p>
                </div>
              ) : item.kind === 'profile' ? (
                <ProfileReview data={data} />
              ) : item.kind === 'covers' ? (
                <>
                  <p className="ax-privacy">
                    <LockKeyhole />
                    {t('axPrivateArt')}
                  </p>
                  {p.items?.map((v) => (
                    <CoverChoice
                      key={v.game}
                      item={v}
                      busy={busy}
                      skip={skipped.includes(v.game)}
                      put={put}
                      toggle={() =>
                        skip((a) => (a.includes(v.game) ? a.filter((id) => id !== v.game) : [...a, v.game]))
                      }
                    />
                  ))}
                </>
              ) : (
                <ChangeReview data={data} />
              )}
            </div>
          )}
        </>
      )}
    </GiftModal>
  )
}

function profileData(p?: GiftPlan) {
  if (!p) return
  return {
    ...p,
    ...(p.collection === 'none'
      ? {}
      : { system: p.system || '', kind: p.kind || '', details: !!p.details, steam: !!p.steam }),
    ...(p.audience === 'public' ? { unlisted: !!p.unlisted } : {}),
    codes: !!p.codes,
    offers: !!p.offers,
    allWishes: !!p.allWishes,
  }
}

function ProfileReview({ data }: { data: Review }) {
  const { t, num } = useApp()
  const { preview: p, summary: s } = data
  const links = new Set(p.newLinks)
  const plan = p.plan || p.previous
  if (!plan) return null
  return (
    <>
      <div className="ax-identity">
        <div>
          <span className="eyebrow">{t(plan.audience === 'public' ? 'gxPublic' : 'gxFamily')}</span>
          <h3>{plan.label}</h3>
        </div>
        {p.view && (
          <span className="tag">
            {t(plan.audience === 'family' ? 'gxFamily' : plan.unlisted ? 'axUnlisted' : 'axListed')}
          </span>
        )}
      </div>
      {s.stable && (
        <p className="ax-success">
          <Check />
          {t('axStable')}
        </p>
      )}
      {!p.view && <p className="notice">{t('axWithdraw')}</p>}
      {p.previous?.alias && p.plan && p.previous.alias !== p.plan.alias && (
        <p className="notice">{t('axAliasRetire', p.previous.alias)}</p>
      )}
      <div className="ax-counts">
        {['title', 'copy', 'wish', 'offer'].map((k) => {
          const n = s.changes?.[k]
          return (
            n && (
              <span key={k}>
                <small>{t('axDelta_' + k)}</small>
                <span className="ax-diff">
                  {!!n.added && <b aria-label={t('axPlus', num(n.added))}>+{num(n.added)}</b>}
                  {!!n.removed && (
                    <strong aria-label={t('axMinus', num(n.removed))}>−{num(n.removed)}</strong>
                  )}
                  {!!n.updated && <em>{t('axChanges', num(n.updated))}</em>}
                  {!n.added && !n.removed && !n.updated && <em>{t('axUnchanged')}</em>}
                </span>
              </span>
            )
          )
        })}
      </div>
      <Fields before={profileData(p.previous)} after={profileData(p.plan)} />
      {p.view && links.size > 0 && (
        <div className="ax-links">
          <strong>
            {t('axNowVisible')} · {num(links.size)}
          </strong>
          {p.view.wishes.flatMap((w) =>
            w.offers
              .filter((f) => links.has(f.id))
              .map((f) => (
                <div key={f.id}>
                  <bdi>{w.title}</bdi>
                  <div dir="ltr">{f.url}</div>
                </div>
              )),
          )}
        </div>
      )}
      {p.view && (
        <details className="ax-snapshot" open>
          <summary>{t('gxPreviewSave')}</summary>
          <GiftSnapshot data={p.view} />
        </details>
      )}
    </>
  )
}

export function CoverWarnings({ flags }: { flags: string[] }) {
  const { t } = useApp()
  return flags.length ? (
    <span className="ax-flags">
      {flags.map((f) => (
        <span key={f}>{t('axFlag_' + f)}</span>
      ))}
    </span>
  ) : null
}
function CoverChoice({ item: v, busy, skip, toggle, put }: Toggle) {
  const { t } = useApp()
  const alt = v.candidate
  return (
    <section className={'ax-choice' + (skip ? ' ax-skip' : '')}>
      <div className="ax-cover-pair">
        {v.before ? (
          <img src={v.before} alt={t('axBefore')} />
        ) : (
          <span>{t(v.chosen ? 'axArt' : 'axDefault')}</span>
        )}
        <ArrowRight />
        {v.after ? (
          <img src={v.after} alt={t('axAfter')} />
        ) : (
          <span>{v.source === 'remove' ? t('axDefault') : <ImagePlus />}</span>
        )}
      </div>
      <div className="ax-cover-meta">
        <strong>{v.title}</strong>
        <small>
          {v.system
            ? [hardware(v.system).name, v.edition].filter(Boolean).join(' · ')
            : v.systems.map((id) => hardware(id).short).join(' · ')}
        </small>
        {alt && (
          <>
            <p>
              {/^https:\/\/www\.igdb\.com\/games\/[a-z0-9_-]+$/.test(alt.source) ? (
                <a href={alt.source} target="_blank" rel="noreferrer">
                  IGDB ↗
                </a>
              ) : (
                'IGDB'
              )}{' '}
              · {alt.title} {alt.year || ''}
              <br />
              {alt.systems.join(' · ')}
            </p>
            <CoverWarnings flags={alt.flags} />
            {(alt.flags.includes('title') || alt.flags.includes('reused')) && (
              <small>{t('axCoverOnly')}</small>
            )}
            <small>{t('axCheckDates')}</small>
            {!v.after && !skip && (
              <button className="btn slim" disabled={busy} onClick={() => put(v.game)}>
                {t('axPreviewImage')}
              </button>
            )}
          </>
        )}
        {v.source === 'upload' && !skip && (
          <label className="btn slim ax-upload">
            <ImagePlus />
            {t('axUpload')}
            <input
              type="file"
              disabled={busy}
              accept="image/jpeg,image/png,image/webp"
              onChange={(e) => {
                const f = e.target.files?.[0]
                if (f) void put(v.game, f)
                e.target.value = ''
              }}
            />
          </label>
        )}
        {v.same && <p>{t('axSame')}</p>}
        <label className="gx-check">
          <input type="checkbox" checked={!skip && !v.same} disabled={busy || v.same} onChange={toggle} />
          {t(v.source === 'remove' ? 'axRemoveArt' : 'axUseArt')}
        </label>
      </div>
    </section>
  )
}
const labels: Record<string, string> = {
  title: 'title',
  name: 'title',
  alias: 'gxAlias',
  label: 'axLabel',
  audience: 'gxVisibility',
  unlisted: 'axUnlisted',
  expires: 'gxExpiry',
  collection: 'collection',
  system: 'platform',
  sys: 'platform',
  kind: 'axFormat',
  details: 'gxEditionPreferences',
  steam: 'axSteam',
  codes: 'gxBarcode',
  allWishes: 'axAllWishes',
  offers: 'axDelta_offer',
  games: 'games',
  wishes: 'gxWishes',
  priority: 'gxMySpecial',
  highlight: 'gxPublicStar',
  allowUsed: 'gxAcceptUsed',
  budget: 'gxLimitPrice',
  band: 'gxBand',
  currency: 'gxCurrency',
  complete: 'gxCompleted',
  price: 'price',
  shipping: 'gxShipping',
  fees: 'gxFees',
  url: 'gxURL',
  listing: 'gxListingID',
  state: 'status',
  uncertain: 'gxUnsure',
  saved: 'savedGames',
  edition: 'edition',
  region: 'gxRegion',
  boxLanguage: 'gxLanguage',
  box: 'gxBox',
  condition: 'condition',
  medium: 'gxMedium',
  barcode: 'gxBarcode',
  position: 'axPosition',
  pins: 'axPins',
  focus: 'axFocus',
  visibleBadges: 'axVisible',
  bio: 'bio',
  hours: 'hours',
  hrs: 'hours',
  rating: 'rating',
  studio: 'studio',
  genre: 'genre',
  year: 'year',
  wikidata: 'Wikidata',
  duration: 'duration',
  description: 'description',
  note: 'notes',
  review: 'axReview',
  fav: 'action_favorite',
  platforms: 'platforms',
  store: 'shop',
  date: 'date',
  manual: 'itemManual',
  seal: 'axSeal',
  access: 'itemAccess',
  titles: 'axDelta_title',
  copies: 'axDelta_copy',
  lists: 'lists',
  images: 'axKind_covers',
  giftWishes: 'gxWishEdition',
  shortlists: 'axShortlists',
  artChosen: 'axArt',
  accessType: 'itemAccess',
  art: 'axArt',
  cover: 'photoTitle',
}
function Fields({
  before,
  after,
  copy = false,
  counts = false,
}: {
  before?: Data
  after?: Data
  copy?: boolean
  counts?: boolean
}) {
  const { t, acc, lang } = useApp()
  const keys = Array.from(new Set([...Object.keys(before || {}), ...Object.keys(after || {})])).filter(
    (k) => Object.hasOwn(labels, k) && JSON.stringify(before?.[k]) !== JSON.stringify(after?.[k]),
  )
  function value(k: string, v: unknown, o?: Data): ReactNode {
    if (k === 'system' && v === '') return t('axAllSystems')
    if (k === 'kind' && v === '' && o?.collection) return t('axAllFormats')
    if (v === undefined || v === null || v === '') return '—'
    if (typeof v === 'boolean') return t(v ? 'axYes' : 'axNo')
    if (Array.isArray(v)) {
      if (!v.length) return '—'
      if (k === 'wishes') return v.length
      return v
        .map((x) =>
          typeof x === 'number'
            ? cardById(acc, x)?.name || '#' + x
            : isSystem(x)
              ? hardware(x).short
              : String(x),
        )
        .join(' · ')
    }
    if (typeof v === 'number' && k === 'expires') return v ? reviewDate(v, lang) : t('axUnlimited')
    if (typeof v === 'number' && ['price', 'fees', 'shipping', 'budget'].includes(k))
      return (
        (v / 100).toLocaleString(locale(lang), { minimumFractionDigits: 2 }) + ' ' + (o?.currency || '')
      )
    if (k === 'price' && copy)
      return Number(v).toLocaleString(locale(lang), { style: 'currency', currency: 'EUR' })
    if (typeof v === 'number' && ['hrs', 'hours', 'rating'].includes(k))
      return v.toLocaleString(locale(lang))
    if (typeof v === 'object') return 'Steam'
    const s = String(v)
    if (['sys', 'system', 'focus'].includes(k) && isSystem(s)) return hardware(s).name
    if (k === 'audience')
      return t(
        s === 'public'
          ? 'gxPublic'
          : s === 'family'
            ? 'gxFamily'
            : s === 'link'
              ? 'axLink'
              : s === 'invite'
                ? 'axInvite'
                : 'gxPrivate',
      )
    if (k === 'collection' && ['none', 'all', 'selected', 'pins'].includes(s)) return t('axSet_' + s)
    if (k === 'cover' && s.startsWith('/api/v1/photos/')) return t('axPrivate')
    if (
      ['medium', 'box', 'manual', 'seal', 'access'].includes(k) &&
      Object.hasOwn(translations, 'item_' + s)
    )
      return t('item_' + s)
    if (k === 'state' && Object.hasOwn(translations, 'gxState' + s)) return t('gxState' + s)
    if (['state', 'kind', 'condition', 'genre'].includes(k) && Object.hasOwn(translations, s)) return t(s)
    return s
  }
  if (!keys.length) return null
  return (
    <dl className="ax-fields">
      {keys.map((k) => (
        <div key={k}>
          <dt>{k === 'wikidata' ? labels[k] : t(counts && k === 'wishes' ? 'wish' : labels[k])}</dt>
          <dd>
            {before && <del>{value(k, before[k], before)}</del>}
            {before && after && <ArrowRight aria-hidden="true" />}
            {after && <strong>{value(k, after[k], after)}</strong>}
          </dd>
        </div>
      ))}
    </dl>
  )
}

function GameChanges({ before, after }: { before: Game[]; after: Game[] }) {
  const { t } = useApp()
  const ids = Array.from(new Set([...before, ...after].map((g) => g.id)))
  return (
    <>
      {ids.map((id) => {
        const x = before.find((g) => g.id === id),
          y = after.find((g) => g.id === id)
        const copies = Array.from(new Set([...(x?.copies || []), ...(y?.copies || [])].map((c) => c.id)))
        const basic = (g?: Game) => (g ? { ...g, copies: g.copies.length } : undefined)
        return (
          <details key={id} className="ax-game" open={ids.length <= 3}>
            <summary>
              {y?.name || x?.name} · #{id}
            </summary>
            <Fields before={basic(x)} after={basic(y)} />
            {copies.map((c) => {
              const old = x?.copies.find((cp) => cp.id === c),
                next = y?.copies.find((cp) => cp.id === c)
              if (JSON.stringify(old) === JSON.stringify(next)) return null
              return (
                <div className="ax-copy" key={c}>
                  <b>
                    {t('axCopy')} · {c}
                  </b>
                  <Fields before={old} after={next} copy />
                </div>
              )
            })}
          </details>
        )
      })}
    </>
  )
}
function ChangeReview({ data }: { data: Review }) {
  const { t } = useApp()
  const [count, more] = useState(40)
  const { preview: p, summary: s } = data
  const v = p.classic
  return (
    <>
      {p.duplicate && (
        <div className="notice">
          <CircleAlert />
          {t('reviewCopy')}
        </div>
      )}
      {p.progress && <div className="notice">{t('axProgress')}</div>}
      {p.beforeGames && p.afterGames && <GameChanges before={p.beforeGames} after={p.afterGames} />}
      {data.kind === 'gift' && (
        <>
          <p className="ax-privacy">
            <LockKeyhole />
            {t('axGiftRule')}
          </p>
          {!!p.reported && <p className="notice">{t('gxReported')}</p>}
          <h3>{String(p.after?.title ?? p.before?.title ?? '')}</h3>
          {p.target && (
            <p>
              {t('gxAssign')} · {p.target.title}
            </p>
          )}
          {!!s.withdrawn && <p className="notice">{t('axShrink', s.withdrawn)}</p>}
        </>
      )}
      <Fields before={p.before} after={p.after} />
      {!!p.withdraws?.length && <p className="notice">{t('axAlsoWithdraw', p.withdraws.length)}</p>}
      {p.affected && (
        <>
          <h3>{t('undoSelected')}</h3>
          <p>{p.affected.join(' · ')}</p>
        </>
      )}
      {!!p.skipped?.length && (
        <p>
          {t('undoSkipped', p.skipped.length)} {p.skipped.join(' · ')}
        </p>
      )}
      {p.scope && (
        <>
          <p className="notice">
            <FileInput />
            {t('axRestoreHint')}
          </p>
          <Fields before={p.scope.before} after={p.scope.after} counts />
        </>
      )}
      {s.steam && (
        <p>{t('axSteamResult', s.steam.added, s.steam.matched, s.steam.updated, s.remaining ?? 0)}</p>
      )}
      {p.rows && (
        <>
          <div className="ax-import">
            {p.rows.slice(0, count).map((row) => (
              <div key={row.appid}>
                <span>
                  <strong>{row.title}</strong>
                  <small>
                    Steam · {row.appid}
                    {row.minutes != null ? ' · ' + row.minutes + ' min' : ''}
                  </small>
                </span>
                <ArrowRight />
                <span>{row.targetTitle ? row.targetTitle + ' · #' + row.target : t('newGame')}</span>
              </div>
            ))}
          </div>
          {p.rows.length > count && (
            <button className="quiet" onClick={() => more((n) => n + 100)}>
              {t('axMore')}
            </button>
          )}
        </>
      )}
      {v && (
        <>
          <Fields
            after={{ label: v.label || v.name, audience: v.audience, bio: v.bio, visibleBadges: v.badges }}
          />
          <h3>
            {t('gxPreviewSave')} · {v.cards.length}
          </h3>
          {v.cards.slice(0, count).map((c, i) => (
            <p key={i}>
              {c.title}
              {c.review && ' · ' + c.review}
            </p>
          ))}
          {v.cards.length > count && (
            <button className="quiet" onClick={() => more((n) => n + 100)}>
              {t('axMore')}
            </button>
          )}
        </>
      )}
    </>
  )
}
