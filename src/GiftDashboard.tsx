import { useEffect, useMemo, useRef, useState } from 'react'
import {
  ArrowRight,
  BookmarkCheck,
  Check,
  ChevronRight,
  Clipboard,
  ExternalLink,
  Gift,
  Heart,
  Link2,
  LockKeyhole,
  Pencil,
  Plus,
  Search,
  Sparkles,
  Star,
  Trash2,
} from 'lucide-react'
import { api, Fault } from './api'
import { Cover, useApp, clipboard } from './context'
import { norm } from './library'
import {
  type GiftData,
  type Offer,
  type Wish,
  type Update,
  comparePrice,
  dayText,
  cost,
  fullEdition,
  indexOwned,
  forSearch,
  matchesWish,
  sameTitle,
  forShelf,
  wishFromGame,
} from './gifts'
import { WishEditor, OfferEditor, AudienceChoice } from './GiftEditors'
import { Poster, QuoteText, PriceDetails, GiftModal } from './GiftPublic'
import { GiftSharing } from './GiftSharing'

type Editor =
  | { wish: Wish }
  | { shop: Wish }
  | { offer?: Offer; target?: Wish }
  | { manage: Offer; draft: boolean }
  | { prompt: string }
function OfferPanel({
  f,
  data,
  update,
  close,
  edit,
  draft,
  busy,
}: {
  f: Offer
  draft: boolean
  data: GiftData
  update: Update
  close: () => void
  edit: () => void
  busy: boolean
}) {
  const { t, lang, acc } = useApp()
  const linked = acc.games.find((g) => g.id === data.gameIds?.[f.id])
  const wishes = data.shelf.wishes.filter((w) => !w.complete && !w.legacy && sameTitle(w, f))
  const [id, pick] = useState(f.wish || (wishes.length === 1 ? wishes[0].id : ''))
  const [audience, select] = useState(f.audience)
  const [removing, ask] = useState(false)
  const wish = wishes.find((w) => w.id === id)
  const canShare = wish && matchesWish(wish, f) && f.state === 'seen'
  const listed = data.boards.filter((b) => b.links.includes(f.id)).map((b) => b.label)
  const action = async (op: string, details = {}) => {
    if (await update({ action: op, id: f.id, ...details })) close()
  }
  const visible = canShare ? audience : 'private'
  return (
    <GiftModal
      close={close}
      heading={f.title}
      footer={
        <>
          <button
            className="iconBtn gx-trash"
            disabled={busy}
            aria-label={t('gxDiscard')}
            onClick={() => ask(!removing)}
          >
            <Trash2 />
          </button>
          {!draft && (
            <button className="btn" onClick={edit} disabled={busy}>
              <Pencil />
              {t('edit')}
            </button>
          )}
          {!removing && (
            <button
              className="btn primary"
              disabled={busy}
              onClick={() =>
                draft ? action('accept') : action('connect', { target: id, audience: visible })
              }
            >
              {t(draft ? 'gxAccept' : 'save')}
            </button>
          )}
        </>
      }
    >
      <div className="gx-stack">
        <div className="gx-detail-head">
          {linked ? <Cover g={linked} small /> : <Poster e={f} />}
          <div>
            <strong>{fullEdition(f, t) || t('gxAnyEdition')}</strong>
            <p>
              {t('gxState' + f.state)} · {dayText(f.stamp, lang, true)}
            </p>
            <QuoteText v={f} />
            <div>
              <PriceDetails v={f} />
            </div>
          </div>
        </div>
        {!!listed.length && <p className="gx-warning">{t('gxAffected', listed.join(' · '))}</p>}
        {removing ? (
          <section className="gx-stack">
            <strong>{t('gxConfirmDiscard')}</strong>
            <div className="actions">
              <button className="btn" onClick={() => ask(false)}>
                {t('cancel')}
              </button>
              <button className="btn gx-trash" disabled={busy} onClick={() => action('discard')}>
                {t('gxDiscard')}
              </button>
            </div>
          </section>
        ) : (
          <>
            <a href={f.url} rel="noopener noreferrer nofollow ugc" target="_blank" className="btn gx-url">
              <ExternalLink />
              {t('gxOpen')} · {new URL(f.url).hostname}
            </a>
            {!!data.reports[f.id] && <p className="gx-warning">{t('gxReportedOwner')}</p>}
            {draft ? (
              <p>{t('gxReviewTip')}</p>
            ) : (
              <>
                {wishes.length > 0 ? (
                  <label className="gx-field">
                    {t('gxAssign')}
                    <select
                      value={id}
                      onChange={(e) => {
                        pick(e.target.value)
                        select('private')
                      }}
                    >
                      <option value="">{t('gxNoWish')}</option>
                      {wishes.map((w) => (
                        <option key={w.id} value={w.id}>
                          {forSearch(w, t)}
                        </option>
                      ))}
                    </select>
                  </label>
                ) : (
                  <button className="btn" disabled={busy} onClick={() => action('toWish')}>
                    <Gift />
                    {t('gxAddWish')}
                  </button>
                )}
                {wish && (
                  <div className="gx-stack">
                    <b>{t(comparePrice(f, wish))}</b>
                    {canShare && wish.audience !== 'private' ? (
                      <>
                        <AudienceChoice limit={wish.audience} value={visible} set={select} />
                        <small>{t('gxScopeHelp')}</small>
                      </>
                    ) : (
                      <small>{t(wish.audience === 'private' ? 'gxPrivateWish' : 'gxFixFirst')}</small>
                    )}
                  </div>
                )}
                <details className="gx-details">
                  <summary>{t('gxReviewAvailability')}</summary>
                  <p>{t('gxReviewAdvice')}</p>
                  <div className="actions">
                    {['seen', 'unknown', 'sold', 'removed'].map((state) => (
                      <button
                        className="btn slim"
                        key={state}
                        onClick={() => action('review', { state })}
                        disabled={busy}
                      >
                        {t('gxState' + state)}
                      </button>
                    ))}
                  </div>
                </details>
              </>
            )}
            {!!f.history?.length && (
              <details className="gx-details">
                <summary>
                  {t('gxPriceHistory')} · {f.history.length}
                </summary>
                {[...f.history].reverse().map((v, i) => (
                  <div className="gx-history" key={i}>
                    <span>
                      {dayText(v.stamp, lang, true)} · {t('gxState' + v.state)}
                    </span>
                    <QuoteText v={v} />
                    <PriceDetails v={v} />
                  </div>
                ))}
              </details>
            )}
          </>
        )}
      </div>
    </GiftModal>
  )
}
export function Gifts() {
  const { t, toast, lang, route, navigate, num, reload, acc, open } = useApp()
  const tab = route.list === 'offers' ? 'offers' : route.list === 'share' ? 'share' : 'wishes'
  const [data, setData] = useState<GiftData>(),
    [error, warn] = useState(''),
    [busy, setBusy] = useState(false)
  const [editor, edit] = useState<Editor | undefined>(() => {
    const game =
      route.list?.startsWith('new-') && acc.games.find((g) => g.id === Number(route.list?.slice(4)))
    return game ? { wish: wishFromGame(game, route.system, route.phys) } : undefined
  })
  const [q, search] = useState(''),
    [filter, show] = useState('active'),
    [n, limit] = useState(24)
  const [shareIDs, choose] = useState<string[]>()
  const sequence = useRef(0),
    writing = useRef(false)
  const matches = useMemo(() => indexOwned(acc), [acc])
  const games = useMemo(() => new Map(acc.games.map((g) => [g.id, g])), [acc.games])
  const refresh = async () => {
    const seq = ++sequence.current
    try {
      const next = await api<GiftData>('/api/v1/gifts')
      if (seq !== sequence.current) return
      setData(next)
      warn('')
      if (next.version !== acc.version) await reload()
    } catch {
      if (seq === sequence.current) warn('error')
    }
  }
  useEffect(() => {
    refresh()
    return () => {
      sequence.current++
    }
  }, [acc.version])
  useEffect(() => {
    const sync = () => {
      if (!document.hidden && !writing.current && !editor && !shareIDs) refresh()
    }
    window.addEventListener('focus', sync)
    const id = tab === 'offers' ? setInterval(sync, 20000) : undefined
    return () => {
      clearInterval(id)
      window.removeEventListener('focus', sync)
    }
  }, [tab, editor, acc.version, shareIDs])
  const update: Update = async (params, note) => {
    if (!data || writing.current) return
    writing.current = true
    setBusy(true)
    try {
      const done = await api<{ withdrawn: number; id: string }>('/api/v1/gifts', {
        ...forShelf(data),
        ...params,
      })
      await refresh()
      toast(done.withdrawn ? t('gxWithdrawnCount', done.withdrawn) : note || t('saved'))
      return done.id || 'ok'
    } catch (e) {
      if (e instanceof Fault && e.status === 409) await refresh()
      toast(
        t(
          e instanceof Fault && e.status === 409
            ? 'gxStale'
            : e instanceof Fault && e.status === 429
              ? 'gxLimit'
              : e instanceof Fault && e.status === 400
                ? 'gxCheckFields'
                : 'error',
        ),
      )
    } finally {
      writing.current = false
      setBusy(false)
    }
  }
  const close = () => {
    edit(undefined)
    if (route.list?.startsWith('new-')) navigate({ page: 'gifts' }, true)
  }
  const section = (next: string) => navigate({ page: 'gifts', list: next === 'wishes' ? undefined : next })
  const launch = () =>
    tab === 'offers'
      ? edit({})
      : edit({ wish: { id: '', title: '', audience: 'private', allowUsed: true } })
  if (!data)
    return (
      <div role="status">
        {t(error || 'loading')}
        {error && (
          <button className="btn" onClick={refresh}>
            {t('retry')}
          </button>
        )}
      </div>
    )
  const { wishes, offers, drafts, lists } = data.shelf
  const legacyLinks = acc.links.some((b) => b.scope === 'wish')
  const wishInitial = (wish: Wish) =>
    !wish.id && route.list?.startsWith('new-')
      ? wishes.find((w) => w.legacy === Number(route.list?.slice(4))) || wish
      : wish
  const gameFor = (id: string) => (data.gameIds?.[id] ? games.get(data.gameIds[id]) : undefined)
  const visible = new Set(data.boards.filter((b) => b.audience === 'public').flatMap((b) => b.items))
  const unpublished = wishes.filter(
    (w) => !w.complete && w.audience === 'public' && !visible.has(w.id),
  ).length
  const wishIndex = new Map(wishes.map((w) => [w.id, w]))
  const published = new Map<string, number>()
  for (const b of data.boards)
    for (const id of [...b.items, ...b.links]) published.set(id, (published.get(id) || 0) + 1)
  const ownerLabel = (v: Wish | Offer) =>
    published.has(v.id)
      ? t('gxPublished', published.get(v.id)!)
      : t(
          v.audience === 'public'
            ? 'gxPublicReady'
            : v.audience === 'family'
              ? 'gxFamilyReady'
              : 'gxPrivate',
        )
  const byWish = new Map<string, Offer[]>()
  for (const f of offers)
    if (f.wish) {
      const a = byWish.get(f.wish) || []
      a.push(f)
      byWish.set(f.wish, a)
    }
  const active = wishes.filter((w) => !w.complete),
    term = norm(q)
  const filtered = wishes
    .filter(
      (w) =>
        (filter === 'complete'
          ? w.complete
          : !w.complete &&
            (filter === 'active' || w.audience === filter || (filter === 'top' && w.priority))) &&
        norm(forSearch(w, t) + ' ' + (w.barcode || '')).includes(term),
    )
    .sort((a, b) => Number(!!b.priority) - Number(!!a.priority) || a.title.localeCompare(b.title, lang))
  const all = [...drafts, ...offers].sort((a, b) => b.stamp - a.stamp)
  const groups = new Map<string, Offer[]>()
  if (tab === 'offers')
    for (const f of all) {
      if (!norm(forSearch(f, t) + ' ' + new URL(f.url).hostname).includes(term)) continue
      const archive = ['sold', 'removed'].includes(f.state) && f.saved
      const check = !f.saved || f.uncertain || !!data.reports[f.id] || f.state === 'unknown'
      if (
        !(filter === 'complete'
          ? archive
          : filter === 'review'
            ? check
            : filter === 'saved'
              ? f.saved
              : filter === 'active'
                ? !archive
                : true)
      )
        continue
      const key = norm(f.title) + '|' + fullEdition(f, t)
      const a = groups.get(key) || []
      a.push(f)
      groups.set(key, a)
    }
  const sub = tab === 'wishes' ? 'gxWishesTip' : tab === 'share' ? 'gxShareTip' : 'gxFindingsTip'
  const tabs = [
    ['wishes', 'gxWishes', active.length],
    ['offers', 'gxFindings', all.length],
    ['share', 'share', data.boards.length],
  ] as const
  // Never submit a stale form against a newer shelf revision after a
  // conflict. Unrelated changes (e.g. another finding) keep the form intact.
  const original =
    editor &&
    ('wish' in editor
      ? editor.wish
      : 'shop' in editor
        ? editor.shop
        : 'manage' in editor
          ? editor.manage
          : 'prompt' in editor
            ? undefined
            : editor.offer || editor.target)
  const current = original?.id
    ? (wishIndex.get(original.id) ?? all.find((f) => f.id === original.id))
    : undefined
  const stale = original?.id && JSON.stringify(original) !== JSON.stringify(current)
  const common = { data, busy, update, close }
  return (
    <div className="gx-dashboard">
      <div className="gx-flex gx-dashboard-title">
        <div>
          <span className="gx-kicker">
            <Gift />
            {t('gifts')}
          </span>
          <h1>{t(tab === 'wishes' ? 'gxWishes' : tab === 'offers' ? 'gxFindings' : 'gxShareProfile')}</h1>
          <p>{t(sub)}</p>
        </div>
        {tab !== 'share' && (
          <button className="btn primary" onClick={launch}>
            <Plus />
            {t(tab === 'wishes' ? 'gxAddWish' : 'gxAddOffer')}
          </button>
        )}
      </div>
      <div className="gx-flex">
        <div className="gx-tabs">
          {tabs.map(([key, label, count]) => (
            <button
              aria-pressed={tab === key && !shareIDs}
              key={key}
              onClick={() => {
                choose(undefined)
                section(key)
              }}
            >
              {t(label)}
              <span>{num(count)}</span>
            </button>
          ))}
        </div>
        {tab !== 'share' && !shareIDs && (
          <button
            className="quiet"
            onClick={() => edit({ prompt: t(tab === 'offers' ? 'gxPrompt' : 'gxPromptIdeas') })}
          >
            <Sparkles />
            {t('gxAsk')}
          </button>
        )}
      </div>
      {error && (
        <div className="gx-alert" role="alert">
          {t(error)}
          <button className="btn" onClick={refresh}>
            {t('retry')}
          </button>
        </div>
      )}
      {tab === 'share' || shareIDs ? (
        <GiftSharing
          data={data}
          refresh={refresh}
          initial={shareIDs}
          done={() => {
            choose(undefined)
            section('share')
          }}
        />
      ) : (
        <>
          {tab === 'wishes' && unpublished > 0 && (
            <div className="panel gx-suggestion gx-not-published">
              <div>
                <strong>{t('gxUnpublished', num(unpublished))}</strong>
                <p>{t('gxUpdateHelp')}</p>
              </div>
              <button className="btn slim" onClick={() => section('share')}>
                {t('gxReviewProfiles')} <ArrowRight />
              </button>
            </div>
          )}
          {tab === 'wishes' &&
            lists.map((l) => {
              const list = l.wishes.map((id) => wishIndex.get(id)).filter((w) => w && !w.complete) as Wish[]
              return (
                <div key={l.id} className="panel gx-suggestion">
                  <div>
                    <span className="gx-kicker">
                      <LockKeyhole /> {t('gxShortlist')} · {dayText(l.stamp, lang)}
                    </span>
                    <p>{list.map((w) => w.title).join(' · ') || t('gxWithdrawn')}</p>
                  </div>
                  <div className="actions">
                    {!!list.length && (
                      <button className="btn" onClick={() => choose(list.map((w) => w.id))}>
                        {t('gxPrepare')}
                        <ArrowRight />
                      </button>
                    )}
                    <button
                      className="iconBtn"
                      aria-label={t('gxDiscard')}
                      disabled={busy}
                      onClick={() => update({ action: 'removeList', id: l.id })}
                    >
                      <Trash2 />
                    </button>
                  </div>
                </div>
              )
            })}
          <div className="gx-dash-filters">
            <label className="gx-search">
              <Search />
              <input
                type="search"
                value={q}
                aria-label={t('search')}
                placeholder={t('search')}
                onChange={(e) => {
                  search(e.target.value)
                  limit(24)
                }}
              />
            </label>
            <select
              aria-label={t('filters')}
              value={filter}
              onChange={(e) => {
                show(e.target.value)
                limit(24)
              }}
            >
              {(tab === 'wishes'
                ? [
                    ['active', 'gxActive'],
                    ['top', 'gxMySpecial'],
                    ['private', 'gxPrivate'],
                    ['family', 'gxFamily'],
                    ['public', 'gxPublic'],
                    ['complete', 'gxCompleted'],
                  ]
                : [
                    ['active', 'gxActiveOffers'],
                    ['review', 'gxUnsure'],
                    ['saved', 'gxSavedOffers'],
                    ['complete', 'gxUnavailable'],
                    ['all', 'gxAll'],
                  ]
              ).map(([key, label]) => (
                <option value={key} key={key}>
                  {t(label)}
                </option>
              ))}
            </select>
          </div>
          {tab === 'wishes' ? (
            <div className="gx-rows">
              {filtered.slice(0, n).map((w) => {
                const game = gameFor(w.id),
                  check = !w.complete && matches(w),
                  attached = byWish.get(w.id) || []

                return (
                  <article className="panel gx-row gx-owner" key={w.id}>
                    {game ? (
                      <button
                        type="button"
                        className="gx-cover-link"
                        aria-label={t('details') + ' · ' + w.title}
                        onClick={() => open({ type: 'detail', id: game.id })}
                      >
                        <Cover small g={game} />
                      </button>
                    ) : (
                      <Poster e={w} />
                    )}
                    <div className="gx-row-info">
                      <h2>
                        {w.title}
                        {w.priority && <Star fill="currentColor" aria-label={t('gxMySpecial')} />}
                      </h2>
                      <p>{fullEdition(w, t) || t('gxAnyEdition')}</p>
                      <div className="gx-tags">
                        {!w.legacy && <span>{ownerLabel(w)}</span>}
                        {!!w.budget && (
                          <span>
                            <LockKeyhole />
                            {cost(w.budget, w.currency!, lang)}
                          </span>
                        )}
                        {w.legacy && (
                          <>
                            <span>{t('gxLegacy')}</span>
                            {legacyLinks && (
                              <button onClick={() => open({ type: 'links' })}>
                                {t('gxOldLinks')}
                                <ChevronRight />
                              </button>
                            )}
                          </>
                        )}
                      </div>
                      {check && (
                        <button className="gx-match" onClick={() => edit({ wish: w })}>
                          <BookmarkCheck />
                          {t(check === 'match' ? 'gxAlreadyOwned' : 'gxCompare')}
                          <ChevronRight />
                        </button>
                      )}
                    </div>
                    <div className="gx-actions">
                      {!w.complete && !w.legacy && (
                        <button className="btn slim" onClick={() => edit({ shop: w })}>
                          <Link2 />
                          {attached.length ? t('gxOffers', attached.length) : t('gxShopPrivate')}
                          <ChevronRight />
                        </button>
                      )}
                      <button
                        className="iconBtn"
                        aria-label={t('edit') + ' · ' + w.title}
                        onClick={() => edit({ wish: w })}
                      >
                        <Pencil />
                      </button>
                    </div>
                  </article>
                )
              })}
            </div>
          ) : (
            <div className="gx-rows">
              {[...groups.values()].slice(0, n).map((list) => {
                const f = list[0],
                  game = gameFor(f.id),
                  check = matches(f)
                return (
                  <article className="panel gx-group" key={f.id}>
                    <div className="gx-detail-head">
                      {game ? <Cover g={game} small /> : <Poster e={f} />}
                      <div>
                        <h2>{f.title}</h2>
                        <p>{fullEdition(f, t) || t('gxAnyEdition')}</p>
                        {check && (
                          <small className="gx-match">
                            <BookmarkCheck />
                            {t(check === 'match' ? 'gxHaveEdition' : 'gxCheckEdition')}
                          </small>
                        )}
                      </div>
                    </div>
                    {list.map((a) => {
                      const w =
                        (a.wish ? wishIndex.get(a.wish) : undefined) ||
                        active.find((w) => sameTitle(w, a) && w.sys === a.sys)
                      const draft = drafts.includes(a)
                      const status = comparePrice(a, w)
                      return (
                        <div className="gx-offer-row" key={a.id}>
                          <div className="gx-offer-info">
                            <a target="_blank" rel="noopener noreferrer nofollow ugc" href={a.url}>
                              {new URL(a.url).hostname.replace(/^www\./, '')}
                              <ExternalLink />
                            </a>
                            <small>
                              {dayText(a.stamp, lang, true)} ·{' '}
                              {draft ? t('gxPending') : a.saved ? ownerLabel(a) : t('gxUnsorted')}
                            </small>
                          </div>
                          <div className="gx-offer-info">
                            <QuoteText v={a} />
                            <small className={status === 'gxWithin' ? 'gx-ok' : ''}>
                              {t(data.reports[a.id] ? 'gxReportedOwner' : status)}
                            </small>
                          </div>
                          <div className="gx-actions">
                            {!a.saved && (
                              <button
                                className="btn slim"
                                disabled={busy}
                                onClick={() => update({ action: draft ? 'accept' : 'save', id: a.id })}
                              >
                                <Check />
                                {t('save')}
                              </button>
                            )}
                            <button className="btn slim" onClick={() => edit({ manage: a, draft })}>
                              {t('gxReview')}
                              <ChevronRight />
                            </button>
                          </div>
                        </div>
                      )
                    })}
                  </article>
                )
              })}
            </div>
          )}
          {!(tab === 'wishes' ? filtered.length : groups.size) && (
            <div className="panel gx-empty">
              {tab === 'wishes' ? <Heart /> : <Link2 />}
              <h2>
                {t(
                  q || filter !== 'active'
                    ? 'noResults'
                    : tab === 'wishes'
                      ? 'gxEmptyWishes'
                      : 'gxEmptyOffers',
                )}
              </h2>
              <button className="btn" onClick={launch}>
                <Plus />
                {t(tab === 'wishes' ? 'gxAddWish' : 'gxAddOffer')}
              </button>
            </div>
          )}
          {(tab === 'wishes' ? filtered.length : groups.size) > n && (
            <button className="btn gx-more" onClick={() => limit(n + 36)}>
              {t('more')}
            </button>
          )}
        </>
      )}
      {stale ? (
        <GiftModal
          heading={t('gxChangedTitle')}
          close={close}
          footer={
            <button type="button" onClick={close} className="btn primary">
              {t('close')}
            </button>
          }
        >
          <p role="alert">{t('gxChangedEntry', original!.title)}</p>
        </GiftModal>
      ) : (
        editor &&
        ('wish' in editor ? (
          <WishEditor
            key={wishInitial(editor.wish).id || 'new'}
            {...common}
            initial={wishInitial(editor.wish)}
          />
        ) : 'shop' in editor ? (
          <GiftModal
            heading={editor.shop.title}
            close={close}
            footer={
              <button className="btn primary" onClick={() => edit({ target: editor.shop })}>
                <Plus />
                {t('gxOffer')}
              </button>
            }
          >
            <div className="gx-stack">
              <strong>{fullEdition(editor.shop, t) || t('gxAnyEdition')}</strong>
              {(byWish.get(editor.shop.id) || [])
                .slice()
                .sort(
                  (a, b) =>
                    Number(b.state === 'seen') - Number(a.state === 'seen') ||
                    Number(matchesWish(editor.shop, b)) - Number(matchesWish(editor.shop, a)) ||
                    b.stamp - a.stamp,
                )
                .map((f) => (
                  <button
                    type="button"
                    key={f.id}
                    className="gx-offer-row gx-shop-item"
                    onClick={() => edit({ manage: f, draft: false })}
                  >
                    <span className="gx-offer-info">
                      {new URL(f.url).hostname.replace(/^www\./, '')}
                      <small>
                        {dayText(f.stamp, lang)} · {t(comparePrice(f, editor.shop))}
                      </small>
                      <small>
                        {fullEdition(f, t)} · {ownerLabel(f)}
                      </small>
                    </span>
                    <QuoteText v={f} />
                    <ChevronRight />
                  </button>
                ))}
              <div className="actions">
                <button className="btn" onClick={() => clipboard(forSearch(editor.shop, t), toast, t)}>
                  <Clipboard />
                  {t('gxCopySearch')}
                </button>
                <button
                  className="btn"
                  onClick={() => edit({ prompt: t('gxSearchFor', forSearch(editor.shop, t)) })}
                >
                  <Sparkles />
                  {t('gxAsk')}
                </button>
              </div>
            </div>
          </GiftModal>
        ) : 'manage' in editor ? (
          <OfferPanel
            {...common}
            f={editor.manage}
            draft={editor.draft}
            edit={() => edit({ offer: editor.manage })}
          />
        ) : 'prompt' in editor ? (
          <GiftModal heading={t('gxAsk')} close={close}>
            <div className="gx-stack">
              <p>{t('gxAssistantTip')}</p>
              <textarea
                value={editor.prompt}
                aria-label={t('gxAsk')}
                rows={7}
                onChange={(e) => edit({ prompt: e.target.value })}
              />
              <button className="btn primary" onClick={() => clipboard(editor.prompt, toast, t)}>
                <Clipboard />
                {t('gxCopyPrompt')}
              </button>
              <button className="quiet" onClick={() => navigate({ page: 'dots' })}>
                {t('gxManageMCP')}
                <ArrowRight />
              </button>
            </div>
          </GiftModal>
        ) : (
          <OfferEditor {...common} initial={editor.offer} wish={editor.target} />
        ))
      )}
    </div>
  )
}
