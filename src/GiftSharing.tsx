import { useRef, useState } from 'react'
import {
  ArrowLeft,
  ArrowRight,
  ChevronDown,
  Copy,
  ExternalLink,
  Eye,
  Gift,
  Globe,
  Link2,
  Link2Off,
  LockKeyhole,
  Pencil,
  Plus,
  QrCode,
  RefreshCw,
  Search,
  Send,
} from 'lucide-react'
import { useApp, clipboard } from './context'
import { GiftModal, GiftSnapshot } from './GiftPublic'
import { api, Fault } from './api'
import {
  type GiftData,
  type Board,
  type GiftPlan,
  type BoardView,
  type Wish,
  giftPath,
  dayText,
  include,
  giftUrl,
  forShelf,
  fullEdition,
} from './gifts'
import { hardware, systems, type System } from './library'
import { matchGame } from './context'
const linkup = 'https://link.kaicorplabs.com'
const dateInput = (time: number) => {
  const date = new Date(time * 1000)
  return [
    date.getFullYear(),
    String(date.getMonth() + 1).padStart(2, '0'),
    String(date.getDate()).padStart(2, '0'),
  ].join('-')
}
function ShareLinks({ board, data, close }: { board: Board; data: GiftData; close: () => void }) {
  const { t, toast, lang } = useApp()
  const publicPage = board.audience === 'public'
  const [item, setItem] = useState(''),
    [busy, setBusy] = useState(false),
    [error, warn] = useState(''),
    [short, setShort] = useState('')
  const key = useRef<HTMLInputElement>(null)
  const url = giftUrl(board.alias ? '@' + board.alias : board.id, item)
  const enabled = location.origin === 'https://oneleft.kaicorplabs.com'
  const apiPath = giftPath + '/' + board.id
  const qr = apiPath + '/qr' + (item ? '?item=' + item : '')
  async function shorten() {
    if (busy || !key.current || !key.current.value.trim()) return
    const token = key.current.value.trim()
    key.current.value = ''
    setBusy(true)
    warn('')
    try {
      const v = await api<{ url: string }>(apiPath + '/linkup', { item, key: token })
      setShort(v.url)
    } catch (e) {
      warn(e instanceof Fault && [400, 403].includes(e.status) ? 'gxLinkKeyFailed' : 'gxLinkFailed')
    } finally {
      setBusy(false)
    }
  }
  return (
    <GiftModal close={close} heading={t('share') + ' · ' + board.label}>
      <div className="gx-stack">
        {publicPage && !!board.items.length && (
          <label className="gx-field">
            {t('gxDestination')}
            <select
              value={item}
              disabled={busy}
              onChange={(e) => {
                setItem(e.target.value)
                setShort('')
                warn('')
                if (key.current) key.current.value = ''
              }}
            >
              <option value="">{t('gxProfileLink')}</option>
              {data.shelf.wishes
                .filter((w) => board.items.includes(w.id))
                .map((w) => (
                  <option key={w.id} value={w.id}>
                    {w.title} · {fullEdition(w, t)}
                  </option>
                ))}
            </select>
          </label>
        )}
        <input aria-label={t('copyLink')} readOnly value={url} onFocus={(e) => e.target.select()} />
        <div className="actions">
          <button className="btn primary" onClick={() => clipboard(url, toast, t)}>
            <Copy />
            {t('copyLink')}
          </button>
          <a href={url} target="_blank" rel="noreferrer" className="btn">
            <ExternalLink />
            {t('open')}
          </a>
        </div>
        {publicPage ? (
          <>
            <details className="gx-details">
              <summary>
                <QrCode /> QR <ChevronDown />
              </summary>
              <a className="gx-qr" download="OneLeft.png" href={qr}>
                <img src={qr} alt={t('gxDownloadQR')} width="176" height="176" />
                {t('gxDownloadQR')}
              </a>
            </details>
            <details className="gx-details">
              <summary>
                <Link2 /> LinkUp <ChevronDown />
              </summary>
              <div className="gx-stack">
                <p>{t('gxLinkUpTip')}</p>
                <a
                  className="btn"
                  target="_blank"
                  rel="noreferrer"
                  href={linkup + '/?compose=1'}
                  onClick={() => clipboard(url, toast, t)}
                >
                  {t('gxLinkUpOpen')}
                  <ExternalLink />
                </a>
                {enabled ? (
                  <>
                    {!short ? (
                      <>
                        <label className="gx-field">
                          {t('gxLinkKey')}
                          <input
                            type="password"
                            autoComplete="off"
                            ref={key}
                            spellCheck={false}
                            maxLength={100}
                            placeholder="lk_live_…"
                          />
                        </label>
                        <small>
                          {t('gxLinkSecret')} {t('gxLoginLink')}
                        </small>
                        <button className="btn" disabled={busy} onClick={shorten}>
                          <Link2 />
                          {t('gxShorten')}
                        </button>
                      </>
                    ) : (
                      <button className="btn" onClick={() => clipboard(short, toast, t)}>
                        <Copy />
                        {short}
                      </button>
                    )}
                  </>
                ) : (
                  <small>{t('gxLinkLocal')}</small>
                )}
                {error && (
                  <p className="gx-warning" role="alert">
                    {t(error)}
                  </p>
                )}
              </div>
            </details>
          </>
        ) : (
          <div className="gx-warning">
            <LockKeyhole /> {t('gxFamilyTip')} {t('gxUntil', dayText(board.expires, lang, true))}
          </div>
        )}
      </div>
    </GiftModal>
  )
}
type SharingProps = { data: GiftData; refresh: () => Promise<void>; initial?: string[]; done: () => void }
type Preview = { preview: BoardView; proof: string; version: number; revision: number }
function asPlan(b: Board): GiftPlan {
  const {
    id,
    label,
    audience,
    alias,
    system,
    kind,
    unlisted,
    collection,
    games,
    details,
    steam,
    codes,
    offers,
    allWishes,
    wishes,
    expires,
  } = b
  return {
    id,
    label,
    audience,
    alias,
    system,
    kind,
    unlisted,
    collection,
    games,
    details,
    steam,
    codes,
    offers,
    allWishes,
    wishes,
    expires,
  }
}
export function GiftSharing({ data, refresh, initial, done }: SharingProps) {
  const { acc, t, lang, toast, num } = useApp()
  const create = (family: boolean): GiftPlan => ({
    label: family ? t('gxOccasion') : t('gxDefaultProfile'),
    audience: family ? 'family' : 'public',
    expires: family
      ? Math.floor(new Date(dateInput(Date.now() / 1000 + 30 * 86400) + 'T23:59:59').getTime() / 1000)
      : 0,
    collection: family ? 'none' : 'pins',
    wishes: initial || [],
    allWishes: !initial,
    offers: false,
  })
  const [plan, set] = useState<GiftPlan | undefined>(() => (initial ? create(true) : undefined))
  const [base, bind] = useState<string>()
  const [preview, show] = useState<Preview>(),
    [busy, pending] = useState(false),
    [error, warn] = useState('')
  const [allowing, ask] = useState<Wish>()
  const [revoking, revoke] = useState<Board>(),
    [share, links] = useState<string>(),
    [q, query] = useState(''),
    [n, limit] = useState(60)
  const board = data.boards.find((b) => b.id === share)
  const original = data.boards.find((b) => b.id === plan?.id)
  const change = (p: Partial<GiftPlan>) => {
    set((prev) => (prev ? { ...prev, ...p } : undefined))
    warn('')
  }
  const begin = (p: GiftPlan) => {
    const owned = new Set(acc.games.filter((g) => g.copies.length).map((g) => g.id))
    const games = p.games?.filter((id) => owned.has(id))
    bind(data.boards.find((b) => b.id === p.id)?.base)
    set({ ...p, games })
    show(undefined)
    warn(games?.length !== p.games?.length ? 'gxMissingSelected' : '')
    query('')
    limit(60)
    window.scrollTo(0, 0)
  }
  const clear = () => {
    set(undefined)
    warn('')
    show(undefined)
    if (initial) done()
  }
  async function publish() {
    if (busy || !plan) return
    pending(true)
    warn('')
    try {
      if (!preview) {
        const next = await api<Preview>(giftPath, { plan, base, ...forShelf(data) })
        show({ ...next, ...forShelf(data) })
        window.scrollTo(0, 0)
      } else {
        const { version, revision, proof } = preview
        const result = await api<{ id: string }>(giftPath, { version, revision, proof, plan, base })
        await refresh()
        set(undefined)
        show(undefined)
        links(result.id)
        toast(t('gxLive'))
        if (initial) done()
      }
    } catch (e) {
      if (e instanceof Fault && e.status === 409) {
        await refresh()
        if (plan.id && base && original?.base !== base) {
          set(undefined)
          toast(t('gxStale'))
        }
        warn(plan.alias && !plan.id && !preview ? 'gxAliasConflict' : 'gxStale')
        show(undefined)
      } else
        warn(
          e instanceof Fault && e.status === 400
            ? 'gxInvalidPlan'
            : e instanceof Fault && e.status === 429
              ? 'gxLimit'
              : 'error',
        )
      window.scrollTo(0, 0)
    } finally {
      pending(false)
    }
  }
  async function drop(b: Board) {
    pending(true)
    try {
      await api(giftPath + '/' + b.id, undefined, 'DELETE')
      revoke(undefined)
      await refresh()
      toast(t('revoked'))
    } catch {
      toast(t('error'))
    } finally {
      pending(false)
    }
  }
  async function eligible(w: Wish) {
    if (!plan || busy) return
    pending(true)
    try {
      await api('/api/v1/gifts', {
        ...forShelf(data),
        action: 'wish',
        wish: { ...w, audience: plan.audience },
      })
      await refresh()
      if (!plan.allWishes) change({ wishes: [...new Set([...(plan.wishes || []), w.id])] })
      toast(t('gxEligible'))
    } catch {
      await refresh()
      toast(t('gxStale'))
    } finally {
      pending(false)
      ask(undefined)
    }
  }
  const viewError = error && (
    <p role="alert" className="gx-warning">
      {t(error)}
    </p>
  )
  const publicWishes = data.shelf.wishes.filter((w) => w.audience === 'public' && !w.complete)
  if (plan && preview)
    return (
      <section className="gx-stack">
        <div className="panel gx-confirm">
          <div>
            <span className="gx-kicker">
              <Eye />
              {t('gxPreviewSave')}
            </span>
            <p>
              {t(
                'gxReviewCounts',
                preview.preview.owned.length,
                preview.preview.wishes.length,
                preview.preview.wishes.reduce((n, w) => n + w.offers.length, 0),
              )}
            </p>
            {plan.audience === 'public' && <small>{t(plan.unlisted ? 'axUnlisted' : 'axListed')}</small>}
            {original && (
              <small>
                {t('gxPreviousCounts', original.owned, original.items.length, original.links.length)}
              </small>
            )}
          </div>
          {viewError}
          <div className="actions">
            <button className="btn" disabled={busy} onClick={() => show(undefined)}>
              <ArrowLeft />
              {t('edit')}
            </button>
            <button className="btn primary" disabled={busy} onClick={publish}>
              <Send />
              {t(plan.id ? 'gxRefresh' : plan.audience === 'public' ? 'gxPublish' : 'gxFamilyCreate')}
            </button>
          </div>
        </div>
        <GiftSnapshot data={preview.preview} />
      </section>
    )
  if (plan) {
    const family = plan.audience === 'family'
    const ids = new Set(plan.games),
      picked = new Set(plan.wishes)
    const matchesCopy = (g: (typeof acc.games)[number]) =>
      g.copies.some((c) => (!plan.system || c.sys === plan.system) && (!plan.kind || c.kind === plan.kind))
    const matches = acc.games.filter((g) => matchesCopy(g) && matchGame(g, q, acc))
    const choices = systems.filter(
      (s) => acc.games.some((g) => g.copies.some((c) => c.sys === s.id)) || s.id === plan.system,
    )
    const limitPlan = (system: GiftPlan['system'], kind: GiftPlan['kind']) =>
      change({
        system,
        kind,
        games: plan.games?.filter((id) =>
          acc.games
            .find((g) => g.id === id)
            ?.copies.some((c) => (!system || c.sys === system) && (!kind || c.kind === kind)),
        ),
      })
    const options = data.shelf.wishes.filter((w) => !w.complete)
    const allowed = (w: Wish) => !w.legacy && include(w.audience, plan.audience)
    const needs = options.filter((w) => picked.has(w.id) && !allowed(w))
    const eligibleCount = options.filter((w) => allowed(w) && (plan.allWishes || picked.has(w.id))).length
    return (
      <div className="panel gx-publisher gx-stack">
        <div className="gx-flex">
          <h2>{t(family ? 'gxFamily' : 'gxPublic')}</h2>
          <button className="quiet" onClick={clear}>
            <ArrowLeft />
            {t('back')}
          </button>
        </div>
        {viewError}
        <p className="gx-info">
          {t(family ? 'gxFamilyTip' : plan.unlisted ? 'axUnlistedHint' : 'gxDirectoryTip')}
        </p>
        <div className="gx-pair">
          <label className="gx-field">
            {t('gxLabel')}
            <input value={plan.label} maxLength={70} onChange={(e) => change({ label: e.target.value })} />
          </label>
          {family ? (
            <label className="gx-field">
              {t('gxExpiry')}
              <input
                type="date"
                min={dateInput(Date.now() / 1000)}
                max={dateInput(Date.now() / 1000 + 365 * 86400)}
                value={plan.expires ? dateInput(plan.expires) : ''}
                onChange={(e) =>
                  change({
                    expires: e.target.value
                      ? Math.floor(new Date(e.target.value + 'T23:59:59').getTime() / 1000)
                      : 0,
                  })
                }
              />
            </label>
          ) : (
            <label className="gx-field">
              {t('gxAlias')}
              <input
                autoCapitalize="none"
                autoComplete="off"
                value={plan.alias || ''}
                maxLength={30}
                placeholder="noa-games"
                onChange={(e) => change({ alias: e.target.value.toLowerCase() })}
              />
              <small>{t('gxAliasTip')}</small>
              {original?.alias && original.alias !== plan.alias && (
                <small className="notice">{t('axAliasRetire', original.alias)}</small>
              )}
            </label>
          )}
        </div>
        {!family && (
          <div className="gx-pair">
            <label className="gx-field">
              {t('axExpiryOptional')}
              <input
                type="date"
                min={dateInput(Date.now() / 1000)}
                max={dateInput(Date.now() / 1000 + 365 * 86400)}
                value={plan.expires ? dateInput(plan.expires) : ''}
                onChange={(e) =>
                  change({
                    expires: e.target.value
                      ? Math.floor(new Date(e.target.value + 'T23:59:59').getTime() / 1000)
                      : 0,
                  })
                }
              />
            </label>
            <label className="gx-check">
              <input
                type="checkbox"
                checked={!plan.unlisted}
                onChange={(e) => change({ unlisted: !e.target.checked })}
              />
              {t('axListed')}
            </label>
          </div>
        )}
        <div className="gx-pair">
          <label className="gx-field">
            {t('gxShareGames')}
            <select
              value={plan.collection}
              onChange={(e) =>
                change({
                  collection: e.target.value as GiftPlan['collection'],
                  games: [],
                  ...(e.target.value === 'none' ? { kind: '', system: '' } : {}),
                })
              }
            >
              <option value="none">{t('gxNone')}</option>
              <option value="pins">{t('gxPins', num(acc.pins.length))}</option>
              <option value="selected">{t('gxPick', num(ids.size))}</option>
              <option value="all">
                {t('gxAllOwned', num(acc.games.filter((g) => g.copies.length).length))}
              </option>
            </select>
          </label>
          <label className="gx-field">
            {t('gxWishes')}
            <select
              value={plan.allWishes ? 'all' : 'selected'}
              onChange={(e) => change({ allWishes: e.target.value === 'all', wishes: [] })}
            >
              <option value="all">{t('gxAllEligible', num(options.filter(allowed).length))}</option>
              <option value="selected">{t('gxPick', num(picked.size))}</option>
            </select>
          </label>
        </div>
        {plan.collection !== 'none' && (
          <div className="gx-pair">
            <label className="gx-field">
              {t('platform')}
              <select
                value={plan.system || ''}
                onChange={(e) => limitPlan(e.target.value as System | '', plan.kind)}
              >
                <option value="">{t('gxAnySystem')}</option>
                {choices.map((s) => (
                  <option key={s.id} value={s.id}>
                    {hardware(s.id).name}
                  </option>
                ))}
              </select>
            </label>
            <label className="gx-field">
              {t('axFormat')}
              <select
                value={plan.kind || ''}
                onChange={(e) => limitPlan(plan.system, e.target.value as GiftPlan['kind'])}
              >
                <option value="">{t('gxAnyFormat')}</option>
                <option value="physical">{t('physical')}</option>
                <option value="digital">{t('digital')}</option>
              </select>
            </label>
          </div>
        )}
        {plan.collection === 'selected' && (
          <div className="gx-stack">
            <label className="gx-search">
              <Search />
              <input
                type="search"
                placeholder={t('search')}
                aria-label={t('search')}
                value={q}
                onChange={(e) => {
                  query(e.target.value)
                  limit(60)
                }}
              />
            </label>
            <div className="gx-select-list">
              {matches.slice(0, n).map((g) => (
                <label key={g.id} className="gx-check">
                  <input
                    type="checkbox"
                    checked={ids.has(g.id)}
                    onChange={(e) => {
                      if (e.target.checked) ids.add(g.id)
                      else ids.delete(g.id)
                      change({ games: [...ids] })
                    }}
                  />
                  {g.name}
                </label>
              ))}
              {matches.length > n && (
                <button className="quiet" onClick={() => limit(n + 60)}>
                  {t('moreGames')}
                </button>
              )}
            </div>
          </div>
        )}
        {(!plan.allWishes || !eligibleCount) && (
          <div className="gx-stack">
            <strong>{t('gxChooseIdeas')}</strong>
            <div className="gx-select-list">
              {options.map((w) => (
                <div className="gx-flex" key={w.id}>
                  <label className="gx-check">
                    <input
                      type="checkbox"
                      disabled={!!plan.allWishes}
                      checked={!!plan.allWishes ? allowed(w) : picked.has(w.id)}
                      onChange={(e) => {
                        if (e.target.checked) picked.add(w.id)
                        else picked.delete(w.id)
                        change({ wishes: [...picked] })
                      }}
                    />
                    {[w.title, fullEdition(w, t)].filter(Boolean).join(' · ')}
                  </label>
                  {!allowed(w) && (
                    <button disabled={busy} className="quiet" onClick={() => ask(w)}>
                      {t(family ? 'gxToFamily' : 'gxToPublic')}
                    </button>
                  )}
                </div>
              ))}
              {!options.length && <p>{t('gxEmptyWishes')}</p>}
            </div>
            {(!!needs.length || !eligibleCount) && <small>{t('gxOnlyEligible')}</small>}
          </div>
        )}
        {allowing && (
          <GiftModal
            heading={t(family ? 'gxToFamily' : 'gxToPublic')}
            close={() => ask(undefined)}
            footer={
              <>
                <button className="btn" onClick={() => ask(undefined)} disabled={busy}>
                  {t('cancel')}
                </button>
                <button className="btn primary" onClick={() => eligible(allowing)} disabled={busy}>
                  {t(family ? 'gxToFamily' : 'gxToPublic')}
                </button>
              </>
            }
          >
            <div className="gx-stack">
              <strong>{allowing.title}</strong>
              <p>{t('gxAuthorizeTip')}</p>
              {!!allowing.legacy && (
                <p className="gx-warning">
                  {t('gxLegacyTip')}{' '}
                  {acc.links
                    .filter((b) => b.scope === 'wish')
                    .map((b) => b.label || t('gxLegacy'))
                    .join(' · ')}
                </p>
              )}
            </div>
          </GiftModal>
        )}
        <div className="gx-stack gx-options">
          {plan.collection !== 'none' && (
            <label className="gx-check">
              <input
                type="checkbox"
                checked={!!plan.details}
                onChange={(e) => change({ details: e.target.checked })}
              />
              {t('gxPublishDetails')}
            </label>
          )}
          {plan.collection !== 'none' && (
            <label className="gx-check">
              <input
                type="checkbox"
                checked={!!plan.steam}
                onChange={(e) => change({ steam: e.target.checked })}
              />
              {t('gxShowSteam')}
            </label>
          )}
          <label className="gx-check">
            <input
              type="checkbox"
              checked={!!plan.codes}
              onChange={(e) => change({ codes: e.target.checked })}
            />
            {t('gxPublishCodes')}
          </label>
          <label className="gx-check">
            <input
              type="checkbox"
              checked={!!plan.offers}
              onChange={(e) => change({ offers: e.target.checked })}
            />
            {t('gxPublishOffers')}
          </label>
        </div>
        <small>{t('gxPrivacy')}</small>
        <div className="actions">
          <button
            className="btn primary"
            disabled={
              busy ||
              !plan.label.trim() ||
              !!needs.length ||
              (!eligibleCount &&
                (plan.collection === 'none' ||
                  (plan.collection === 'pins' && !acc.pins.length) ||
                  (plan.collection === 'selected' && !ids.size)))
            }
            onClick={publish}
          >
            <Eye />
            {t('preview')}
            <ArrowRight />
          </button>
          <button className="btn" onClick={clear}>
            {t('cancel')}
          </button>
        </div>
      </div>
    )
  }
  return (
    <div className="gx-stack">
      <div className="gx-pair gx-start">
        {[false, true].map((family) => (
          <button className="panel" key={String(family)} onClick={() => begin(create(family))}>
            <span className="gx-kicker">
              {family ? <Gift /> : <Globe />}
              {t(family ? 'gxFamily' : 'gxPublic')}
            </span>
            <p>{t(family ? 'gxFamilyBrief' : 'gxPublicBrief')}</p>
            <strong>
              <Plus />
              {t(family ? 'gxCreateFamily' : 'gxCreateProfile')}
            </strong>
          </button>
        ))}
      </div>
      {!!data.boards.length && <h2>{t('shared')}</h2>}
      {data.boards.map((b) => (
        <article key={b.id} className="panel gx-board">
          <div>
            <span className="gx-kicker">
              {b.audience === 'public' ? <Globe /> : <Link2 />}
              {t(b.audience === 'public' ? 'gxPublic' : 'gxFamily')}
            </span>
            <h3>
              {b.label}
              {b.alias ? ' · @' + b.alias : ''}
            </h3>
            <p>{t('gxReviewCounts', b.owned, b.items.length, b.links.length)}</p>
            <small>
              {t('gxUpdated', dayText(b.published, lang))}
              {!!b.expires && ' · ' + t('gxUntil', dayText(b.expires, lang))}
            </small>
          </div>
          <div className="actions">
            <button className="btn slim" onClick={() => links(b.id)}>
              <Link2 />
              {t('share')}
            </button>
            {b.audience === 'public' && publicWishes.length > b.items.length && (
              <button
                className="btn slim primary gx-include-public"
                onClick={() => begin({ ...asPlan(b), allWishes: true, wishes: [] })}
              >
                {t('gxIncludePublic', num(publicWishes.length))}
              </button>
            )}
            <button className="btn slim" onClick={() => begin(asPlan(b))}>
              {b.version !== data.version || b.revision !== data.shelf.revision ? (
                <RefreshCw />
              ) : (
                <Pencil />
              )}
              {t('gxUpdate')}
            </button>
            <button
              className="iconBtn"
              aria-label={t('gxRevoke') + ' · ' + b.label}
              onClick={() => revoke(b)}
            >
              <Link2Off />
            </button>
          </div>
        </article>
      ))}
      {board && <ShareLinks board={board} data={data} close={() => links(undefined)} />}
      {revoking && (
        <GiftModal
          heading={t('gxRevoke')}
          close={() => revoke(undefined)}
          footer={
            <>
              <button className="btn" onClick={() => revoke(undefined)}>
                {t('cancel')}
              </button>
              <button className="btn danger" onClick={() => drop(revoking)} disabled={busy}>
                {t('gxRevoke')}
              </button>
            </>
          }
        >
          <p>{t('gxConfirmRevoke', revoking.label)}</p>
        </GiftModal>
      )}
    </div>
  )
}
