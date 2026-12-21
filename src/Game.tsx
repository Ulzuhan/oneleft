import { CoverOptions } from './Posters'
import { CollectorFields } from './Collector'
import { PlatformPicker } from './PlatformPicker'
import { useState, type FormEvent } from 'react'
import {
  Plus,
  ArrowRight,
  ChevronRight,
  Clock3,
  Info,
  LockKeyhole,
  ListPlus,
  Check,
  Star,
  PenLine,
  Trash2,
  ArrowDownToLine,
  SquarePen,
  Bookmark,
  Eye,
  ImagePlus,
} from 'lucide-react'
import {
  Choice,
  Cover,
  Empty,
  Field,
  Modal,
  SearchInput,
  matchGame,
  money,
  dateFmt,
  type T,
  useApp,
} from './context'
import {
  type Game,
  type Copy,
  type Status,
  type Genre,
  type System,
  attach,
  blankCopy,
  cardById,
  detach,
  flip,
  hardware,
  has,
  only,
  norm,
  states,
  genres,
  splitTitle,
  editionKey,
  releaseFor,
  packageMedium,
  nativePlatform,
  copyMatch,
  nextID,
  emptyGame,
} from './library'
import { api, Fault } from './api'
import { privateImage } from './images'
import { Lookup, Source } from './Lookup'
import { translations } from './words'
export const story = (g: Game, t: T) =>
  g.description ??
  ((g.verified || releaseFor(g)?.id) && translations['edition' + (releaseFor(g)?.id || g.id)]
    ? t('edition' + (releaseFor(g)?.id || g.id))
    : translations['story' + g.art] && g.id <= 1536
      ? t('story' + g.art)
      : '')
export const reviewFor = (g: Game, t: T) =>
  g.review === '@review' && [1, 2, 3, 6, 7, 8].includes(g.id) ? t('review' + (g.id - 1)) : g.review
export const notesFor = (g: Game, t: T) => (g.note === '@note' ? t('note0') : g.note)
export function MiniGame({ g, sub, tail }: { g: Game; sub?: React.ReactNode; tail?: React.ReactNode }) {
  return (
    <span className="entry">
      <Cover g={g} small />
      <span>
        <strong>{g.name}</strong>
        {sub && <small>{sub}</small>}
      </span>
      {tail && <span className="last">{tail}</span>}
    </span>
  )
}
export function Picker({
  items,
  selected,
  toggle,
  sys,
}: {
  items: Game[]
  selected: number[]
  sys?: System
  toggle: (k: number) => void
}) {
  const { t, num } = useApp(),
    [q, change] = useState(''),
    [n, set] = useState(14)
  const rows = items
    .filter((g) => matchGame(g, q))
    .sort((a, b) => Number(selected.includes(b.id)) - Number(selected.includes(a.id)))
  return (
    <>
      <SearchInput
        v={q}
        change={(v) => {
          change(v)
          set(14)
        }}
      />
      <div className="muted mini">{t('shown', num(selected.length), num(items.length))}</div>
      <div className="pick-list">
        {rows.slice(0, n).map((g) => (
          <button key={g.id} aria-pressed={selected.includes(g.id)} onClick={() => toggle(g.id)}>
            <MiniGame g={g} sub={hardware(sys || g.copies[0]?.sys || g.platforms[0]).name} />
            {selected.includes(g.id) ? <Check /> : <Plus />}
          </button>
        ))}
        {!rows.length && <Empty />}
        {rows.length > n && (
          <button className="quiet" onClick={() => set(n + 20)}>
            {t('moreGames')}
          </button>
        )}
      </div>
    </>
  )
}
const exclusion: Record<string, [string, string]> = {
  multi: ['multi', 'multiGame'],
  related: ['axRelated', 'axRelatedHelp'],
  edition: ['edition', 'specialEdition'],
  subscription: ['item_subscription', 'axSubscriptionHelp'],
  retired: ['axRetired', 'axRetiredHelp'],
}
function Detail({ g }: { g: Game }) {
  const { open, overlay, t, acc, mutate, lang, navigate } = useApp()
  const [tab, set] = useState(overlay?.tab || 'overview')
  const ok = has(g),
    pinned = acc.pins.includes(g.id)
  const ref = releaseFor(g)
  const [label, why] = exclusion[ref?.format || ''] || ['unknown', 'multiGame']
  const sub =
    g.verified || ref?.id
      ? only(g)
        ? t('exclusive') + ' · ' + hardware(nativePlatform(g)!).name
        : t('multi')
      : t(label)
  return (
    <Modal heading={g.name} wide sub={sub}>
      <div className="game-info">
        <div className="side-poster">
          <Cover g={g} />
        </div>
        <div className="game-info-data">
          <div className="muted">
            {[g.studio, g.genre === 'unknown' ? '' : t(g.genre), g.year].filter(Boolean).join(' · ')}
          </div>
          {story(g, t) && <p>{story(g, t)}</p>}
          <Source game={g} />
          {ref && (
            <details className="explain release-ref">
              <summary>{t(only(g) ? 'whyExclusive' : 'whyExcluded')}</summary>
              <p>{only(g) ? t('nativeGame', hardware(nativePlatform(g)!).name) : t(why)}</p>
              <p>
                {only(g) && <>{t(ref.format === 'download' ? 'digital' : 'item_' + ref.format)} · </>}
                {ref.region && <>{ref.region} · </>}
                <a href={ref.source} target="_blank" rel="noreferrer">
                  {t('checkedOn', ref.reviewed)} ↗
                </a>
                {ref.secondary && (
                  <>
                    {' '}
                    ·{' '}
                    <a href={ref.secondary} target="_blank" rel="noreferrer">
                      {t('axSecondSource')} ↗
                    </a>
                  </>
                )}
                {ref.update && (
                  <>
                    {' '}
                    ·{' '}
                    <a href={ref.update} target="_blank" rel="noreferrer">
                      {t('axFreeUpdate')} ↗
                    </a>
                  </>
                )}
              </p>
              {ref.sharedCard && <p>{t('axSharedCard', ref.sharedCard)}</p>}
              {ref.boxedCode && <p>{t('axBoxCodeHelp')}</p>}
              {ref.accessory && <p>{t('axHardwareHelp')}</p>}
              {only(g) && <p>{t('setsOwnership')}</p>}
            </details>
          )}
          <div className="row-stats">
            {g.steam && (
              <span>
                Steam · {(g.steam.minutes / 60).toLocaleString(lang, { maximumFractionDigits: 1 })}{' '}
                {t('hoursShort')} · AppID {g.steam.appid}
              </span>
            )}
            {g.duration > 0 && (
              <span title={t('duration')}>
                <Clock3 />
                {t('duration')} · {g.duration} {t('hoursShort')}
              </span>
            )}
            {!!g.rating && (
              <span>
                <Star />
                {g.rating}/10
              </span>
            )}
          </div>
          <div>
            <span className="muted mini">
              {t(g.verified ? 'released' : g.wikidata ? 'indexedPlatforms' : 'platform')}
              {g.verified && !g.physical ? ' · ' + t('digital') : ''}
            </span>
            <div className="tags miniTags">
              {g.platforms.map((p) => (
                <span className="tag" key={p}>
                  {has(g, p) && <Check />}
                  {hardware(p).name}
                </span>
              ))}
            </div>
          </div>
          <div className="actions">
            {ok && (
              <>
                <button className="btn slim" onClick={() => open({ type: 'organize', id: g.id })}>
                  <ListPlus />
                  {t('lists')}
                </button>
                <button
                  className="btn slim"
                  aria-pressed={pinned}
                  onClick={() =>
                    mutate((a) => {
                      a.pins = flip(a.pins, g.id)
                    })
                  }
                >
                  <Eye />
                  {t(pinned ? 'pinned' : 'pin')}
                </button>
              </>
            )}
            <button
              className="btn slim"
              onClick={() =>
                navigate({
                  page: 'gifts',
                  list: 'new-' + g.id,
                  system: overlay?.sys,
                  phys: overlay?.physical,
                })
              }
            >
              <Bookmark />
              {t(ok ? 'gxEditionWish' : acc.wish.includes(g.id) ? 'gxEditWish' : 'gxQuickAdd')}
            </button>
            <button
              className="iconBtn"
              title={t('editMeta')}
              aria-label={t('editMeta')}
              onClick={() => open({ type: 'add', id: g.id, tab: 'meta' })}
            >
              <SquarePen />
            </button>
          </div>
        </div>
      </div>
      {ok && (
        <Choice
          label={t('details')}
          value={tab}
          onChange={set}
          options={[
            ['overview', t('myCopies') + ' · ' + g.copies.length],
            ['progress', t('progress')],
          ]}
        />
      )}
      {tab === 'progress' && ok ? (
        <EditProgress g={g} />
      ) : (
        <>
          {!ok ? (
            <div className="notice">
              <Info />
              {t('noCopies')}
            </div>
          ) : (
            <div className="pick-list">
              {g.copies.map((c) => (
                <button key={c.id} onClick={() => open({ type: 'copy', id: g.id, copy: c.id })}>
                  <span>
                    <strong>
                      {hardware(c.sys).name} · {t(c.kind)}
                    </strong>
                    <small>
                      {[c.store, c.edition || t('standard'), dateFmt(c.date, lang)]
                        .filter(Boolean)
                        .join(' · ')}
                    </small>
                  </span>
                  <span className="copy-price">
                    {money(c.price, lang)}
                    <ChevronRight />
                  </span>
                </button>
              ))}
            </div>
          )}
          <button
            className="btn primary full"
            onClick={() => open({ type: 'copy', id: g.id, sys: overlay?.sys, physical: overlay?.physical })}
          >
            <Plus />
            {t(ok ? 'addCopy' : 'addTo')}
          </button>
          {ok && (
            <button className="track-row" onClick={() => set('progress')}>
              <span>
                <i className={'state-dot ' + g.state} />
                {t(g.state)} · {g.hrs} {t('hoursShort')}
              </span>
              <PenLine />
              {t('progress')}
            </button>
          )}
          {notesFor(g, t) && (
            <div className="private-note">
              <b>
                <LockKeyhole />
                {t('notes')}
              </b>
              <p>{notesFor(g, t)}</p>
            </div>
          )}
          {pinned && reviewFor(g, t) && (
            <div className="private-note">
              <b>
                <Eye />
                {t('publicReview')}
              </b>
              <p>{reviewFor(g, t)}</p>
            </div>
          )}
        </>
      )}
    </Modal>
  )
}
function EditProgress({ g }: { g: Game }) {
  const { mutate, t, close } = useApp()
  const [state, setState] = useState(g.state),
    [hours, setH] = useState(String(g.hrs)),
    [rate, setRate] = useState(g.rating),
    [note, setNote] = useState(notesFor(g, t)),
    [review, setReview] = useState(reviewFor(g, t))
  async function save(e: FormEvent) {
    e.preventDefault()
    const fields = { state, hrs: Number(hours), rating: rate, note, review }
    if (
      await mutate(
        (a) =>
          Object.assign(cardById(a, g.id)!, {
            ...fields,
            review: review === reviewFor(g, t) ? g.review : review,
            note: note === notesFor(g, t) ? g.note : note,
          }),
        t('saved'),
      )
    )
      close()
  }
  return (
    <form className="form" onSubmit={save}>
      <div className="fields3">
        <Field label={t('status')}>
          <select value={state} onChange={(e) => setState(e.target.value as Status)}>
            {states.map((k) => (
              <option key={k} value={k}>
                {t(k)}
              </option>
            ))}
          </select>
        </Field>
        <Field label={t('hours')}>
          <input
            type="number"
            min="0"
            max="1000000"
            step=".1"
            value={hours}
            onChange={(e) => setH(e.target.value)}
          />
        </Field>
        <Field label={t('rating')}>
          <select value={rate} onChange={(e) => setRate(Number(e.target.value))}>
            <option value={0}>{t('unrated')}</option>
            {Array.from({ length: 10 }, (_, i) => (
              <option key={i} value={i + 1}>
                {i + 1}/10
              </option>
            ))}
          </select>
        </Field>
      </div>
      <Field label={t('notes')}>
        <textarea
          rows={3}
          maxLength={1000}
          value={note}
          onChange={(e) => setNote(e.target.value)}
          placeholder={t('notesPlaceholder')}
        />
      </Field>
      <Field label={t('publicReview')}>
        <textarea rows={2} maxLength={210} value={review} onChange={(e) => setReview(e.target.value)} />
      </Field>
      <p className="muted mini">{t('pinHelp')}</p>
      <button className="btn primary">{t('keepUpdating')}</button>
    </form>
  )
}
function Add() {
  const { acc, t, open, overlay, route } = useApp()
  const [q, change] = useState(overlay?.scope || '')
  const [sys, choose] = useState<System | undefined>(
    overlay?.sys || (route.page === 'console' ? route.system : undefined),
  )
  const [n, set] = useState(9)
  const { title, edition } = splitTitle(q)
  const preferred = edition ? 'sw2' : sys
  const rows = acc.games
    .filter((g) => (!preferred || g.platforms.includes(preferred)) && matchGame(g, title, acc))
    .sort(
      (a, b) =>
        Number(norm(b.name) === norm(title)) - Number(norm(a.name) === norm(title)) ||
        Number(has(b, preferred)) - Number(has(a, preferred)),
    )
  function select(game: Game, existing: boolean) {
    const target = preferred || game.platforms[0]
    open({
      type: 'copy',
      id: game.id,
      sys: target,
      tab: 'new',
      physical: overlay?.physical,
      edition: target === 'sw2' ? edition : '',
      draft: existing ? undefined : game,
    })
  }
  return (
    <Modal heading={t('addGame')}>
      <div className="add-search">
        <SearchInput
          v={q}
          change={(v) => {
            change(v)
            set(9)
          }}
          auto
        />
        <PlatformPicker
          value={preferred}
          onPick={(v) => {
            if (edition && v !== 'sw2') change(title)
            choose(v)
            set(9)
          }}
          onClear={() => {
            choose(undefined)
            set(9)
            if (edition) change(title)
          }}
        />
      </div>
      <div className="actions equal">
        <button className="btn" onClick={() => open({ type: 'steam' })}>
          <ArrowDownToLine />
          {t('steam')}
        </button>
        <button
          className="btn"
          onClick={() => open({ type: 'add', tab: 'manual', scope: title, sys: preferred, edition })}
        >
          <Plus />
          {t('manual')}
        </button>
      </div>
      <span className="muted mini">{t('metadata')}</span>
      <div className="pick-list pick-existing">
        {rows.slice(0, n).map((g) => (
          <button key={g.id} onClick={() => select(g, true)}>
            <MiniGame
              g={g}
              sub={[
                preferred
                  ? hardware(preferred).name
                  : g.platforms
                      .slice(0, 4)
                      .map((k) => hardware(k).short)
                      .join(' · ') + (g.platforms.length > 4 ? ' +' + (g.platforms.length - 4) : ''),
                has(g, preferred) ? t('owned') : has(g) ? t('knownVersion') : '',
              ]
                .filter(Boolean)
                .join(' • ')}
            />
            <Plus />
          </button>
        ))}
        {!rows.length && norm(title).length < 2 && <Empty />}
        {n < rows.length && <button onClick={() => set(n + 15)}>{t('moreGames')}</button>}
      </div>
      <Lookup query={title} system={preferred} localMatches={!!rows.length} onPick={select} />
    </Modal>
  )
}
function Metadata({ g }: { g?: Game }) {
  const { acc, mutate, open, t, overlay, back } = useApp()
  const [m, set] = useState<Game>(
    g
      ? { ...g, description: story(g, t) }
      : emptyGame(nextID(acc), overlay?.scope || '', overlay?.sys || 'sw'),
  )
  const [choose, show] = useState(false)
  const [waiting, wait] = useState(false)
  const [badCover, flag] = useState(false)
  async function cover(f?: File) {
    if (!f) return
    flag(false)
    wait(true)
    try {
      const url = await privateImage(f, true)
      set((m) => ({ ...m, cover: url }))
      show(false)
    } catch {
      flag(true)
    } finally {
      wait(false)
    }
  }
  const [lookup, look] = useState(false)
  const [query, search] = useState(g?.name || '')
  const exists =
    (!g || norm(g.name) !== norm(m.name)) &&
    acc.games.find((k) => norm(k.name) === norm(m.name) && k.id !== m.id)
  async function submit(e: FormEvent) {
    e.preventDefault()
    if (waiting || exists || !m.name.trim()) return
    const record = { ...m, name: m.name.trim() }
    if (g && m.description === story(g, t)) record.description = g.description
    if (g) {
      if (
        await mutate((a) => {
          const r = cardById(a, g.id)!
          Object.assign(r, record, { copies: r.copies })
        }, t('saved'))
      )
        back()
    } else
      open({
        type: 'copy',
        draft: record,
        id: m.id,
        sys: m.platforms[0],
        tab: 'new',
        edition: m.platforms[0] === 'sw2' ? overlay?.edition : '',
      })
  }
  return (
    <Modal heading={t(g ? 'editMeta' : 'manual')} back>
      <form className="form" onSubmit={submit}>
        <div className="entry">
          <Cover g={m} />
          <div className="grow">
            <Field label={t('title')}>
              <input
                required
                placeholder={t('title')}
                readOnly={g?.verified}
                value={m.name}
                maxLength={240}
                onChange={(e) => set({ ...m, name: e.target.value })}
              />
            </Field>
            <button type="button" className="quiet" onClick={() => show(!choose)}>
              {t('selectCover')}
            </button>
          </div>
        </div>
        {g?.verified && <p className="notice">{t('verifiedLock')}</p>}
        {g && !g.verified && (
          <>
            <div className="actions">
              <button className="quiet lookup-action" type="button" onClick={() => look(!lookup)}>
                {t(lookup ? 'cancel' : 'findMetadata')}
              </button>
              {m.wikidata && (
                <button className="quiet" type="button" onClick={() => set({ ...m, wikidata: undefined })}>
                  {t('unlinkMetadata')}
                </button>
              )}
            </div>
            {lookup && (
              <>
                <SearchInput v={query} change={search} hint={t('findCorrect')} />
                <p className="mini muted">{t('prefillNote')}</p>
                <Lookup
                  query={query}
                  current={g}
                  onPick={(row) => {
                    set({
                      ...m,
                      name: row.name,
                      year: row.year,
                      genre: row.genre,
                      studio: row.studio,
                      wikidata: row.wikidata,
                      platforms: [...new Set([...row.platforms, ...m.copies.map((c) => c.sys)])],
                    })
                    look(false)
                  }}
                />
              </>
            )}
            <Source game={m} />
          </>
        )}
        {badCover && <span role="alert">{t('badPhoto')}</span>}
        {choose && (
          <>
            <div className="actions">
              <label className="upload">
                <ImagePlus />
                {t('ownCover')}
                <input
                  type="file"
                  disabled={waiting}
                  accept="image/jpeg,image/webp,image/png"
                  onChange={(e) => cover(e.target.files?.[0])}
                />
              </label>
              {m.cover && (
                <button type="button" className="quiet" onClick={() => set({ ...m, cover: undefined })}>
                  {t('removePhoto')}
                </button>
              )}
            </div>
            <small>{t('coverPrivate')}</small>
            <CoverOptions
              key={m.name}
              game={m}
              useFile={cover}
              change={(next) => {
                set(next)
                show(false)
              }}
            />
          </>
        )}
        {m.cover && !choose && <small>{t('coverPrivate')}</small>}
        {choose && (
          <div className="cover-picker">
            {Array.from({ length: 32 }, (_, art) => (
              <button
                type="button"
                aria-label={t('photoTitle') + ' ' + (art + 1)}
                key={art}
                onClick={() => {
                  set({ ...m, art, artChosen: true, cover: undefined })
                  flag(false)
                  show(false)
                }}
              >
                <Cover small g={{ name: '', art }} />
              </button>
            ))}
          </div>
        )}
        {exists && (
          <div className="notice">
            <p>{t('dup')}</p>
            <button type="button" className="quiet" onClick={() => open({ type: 'copy', id: exists.id })}>
              {exists.name}
              <ArrowRight />
            </button>
          </div>
        )}
        {!g && (
          <>
            <PlatformPicker label value={m.platforms[0]} onPick={(id) => set({ ...m, platforms: [id] })} />
            <p className="mini muted">{t('customHint')}</p>
          </>
        )}
        <div className="fields">
          <Field label={t('studio')}>
            <input
              maxLength={110}
              readOnly={g?.verified}
              value={m.studio}
              onChange={(e) => set({ ...m, studio: e.target.value })}
            />
          </Field>
          <Field label={t('genre')}>
            <select value={m.genre} onChange={(e) => set({ ...m, genre: e.target.value as Genre })}>
              {genres.map((k) => (
                <option value={k} key={k}>
                  {t(k === 'unknown' ? 'noGenre' : k)}
                </option>
              ))}
            </select>
          </Field>
          <Field label={t('year')}>
            <input
              type="number"
              readOnly={g?.verified}
              min="1950"
              max="2099"
              value={m.year || ''}
              onChange={(e) => set({ ...m, year: Number(e.target.value) })}
            />
          </Field>
          <Field label={t('duration') + ' (' + t('hoursShort') + ')'}>
            <input
              type="number"
              min="0"
              max="9999"
              value={m.duration || ''}
              onChange={(e) => set({ ...m, duration: Number(e.target.value) })}
            />
          </Field>
        </div>
        <Field label={t('description')}>
          <textarea
            maxLength={500}
            value={m.description || ''}
            onChange={(e) => set({ ...m, description: e.target.value })}
          />
        </Field>
        <button className="btn primary" disabled={waiting || !m.name.trim() || !!exists}>
          {t(g ? 'save' : 'next')}
        </button>
      </form>
    </Modal>
  )
}
function EditCopy({ g }: { g: Game }) {
  const { overlay, t, mutate, close, back, lang } = useApp()
  const existing = g.copies.find((c) => c.id === overlay?.copy)
  const boxed = packageMedium(g)
  const first = overlay?.sys || g.platforms[0]
  const [copy, change] = useState<Copy>(
    () =>
      existing || {
        ...blankCopy(
          first,
          g.verified && !g.physical ? 'digital' : overlay?.physical ? 'physical' : undefined,
        ),
        edition: overlay?.edition || '',
      },
  )
  const fromSteam = !!existing && g.steam?.copyId === existing.id
  const [moving, move] = useState(false)
  const [del, setDel] = useState(false),
    [error, setError] = useState(''),
    [loading, setLoad] = useState(false)
  const [eraseOK, erase] = useState(false)
  const clearing =
    copy.kind === 'digital'
      ? !!(
          copy.photo ||
          copy.box ||
          copy.medium ||
          copy.manual ||
          copy.seal ||
          copy.boxLanguage ||
          copy.barcode ||
          (existing?.kind === 'physical' && copy.condition)
        )
      : !!copy.access
  const [acknowledged, confirm] = useState(false)
  const patch = (p: Partial<Copy>) => {
    if ('kind' in p) erase(false)
    if (p.kind === 'physical' && boxed) p.medium = boxed
    if (['sys', 'kind', 'edition', 'store'].some((k) => k in p)) confirm(false)
    change((v) => ({ ...v, ...p }))
  }
  const match = copyMatch(g, copy)
  const duplicate =
    (!existing ||
      existing.sys !== copy.sys ||
      existing.kind !== copy.kind ||
      editionKey(existing.edition) !== editionKey(copy.edition) ||
      (existing.kind === 'digital' && norm(existing.store) !== norm(copy.store))) &&
    (match === 'identicalCopy' || match === 'possibleCopy')
  const wrongEdition = copy.sys !== 'sw2' && editionKey(copy.edition) === 'nintendo switch 2 edition'
  async function photo(f?: File) {
    if (!f) return
    setError('')
    setLoad(true)
    try {
      patch({ photo: await privateImage(f) })
    } catch {
      setError(t('badPhoto'))
    } finally {
      setLoad(false)
    }
  }
  async function submit(e: FormEvent) {
    e.preventDefault()
    if (loading || wrongEdition || (duplicate && !acknowledged) || (clearing && !eraseOK)) return
    const clean = {
      ...copy,
      photo: copy.kind === 'physical' ? copy.photo : undefined,
      ...(copy.kind === 'physical'
        ? { access: undefined }
        : {
            box: undefined,
            seal: undefined,
            manual: undefined,
            barcode: undefined,
            boxLanguage: undefined,
            medium: undefined,
            condition: existing?.kind === 'digital' ? existing.condition : ('' as const),
          }),
      price: copy.price !== '' ? Number(copy.price).toFixed(2) : '',
    }
    if (
      await mutate(
        (a) => {
          if (overlay?.draft) {
            const next = { ...overlay.draft, id: nextID(a) }
            a.games.push(next)
            attach(a, next.id, clean)
          } else if (existing) {
            const target = cardById(a, g.id)!
            if (!target.platforms.includes(clean.sys) && !target.verified) target.platforms.push(clean.sys)
            Object.assign(
              target.copies.find((c) => c.id === existing.id)!,
              clean,
            )
          } else attach(a, g.id, clean)
        },
        existing ? t('saved') : t('added', g.name),
      )
    )
      close()
    else setError(t('unsaved'))
  }
  if (moving && existing) return <MoveCopy g={g} copy={existing} cancel={() => move(false)} />
  if (del)
    return (
      <Modal heading={t('removeCopy')}>
        <MiniGame g={g} sub={hardware(copy.sys).name + ' · ' + t(copy.kind)} />
        <p>{t('removeSure')}</p>
        <div className="actions end">
          <button className="btn" onClick={() => setDel(false)}>
            {t('cancel')}
          </button>
          <button
            className="btn danger"
            onClick={async () => {
              if (await mutate((a) => detach(a, g.id, copy.id), t('saved'))) close()
            }}
          >
            {t('removeCopy')}
          </button>
        </div>
      </Modal>
    )
  return (
    <Modal heading={t(existing ? 'editCopy' : 'addCopy')} back={!!overlay?.tab || !!overlay?.scope}>
      <form className="form" onSubmit={submit}>
        <div className="copy-source">
          <MiniGame
            g={g}
            sub={[g.year, g.genre === 'unknown' ? '' : t(g.genre), g.studio].filter(Boolean).join(' · ')}
          />
          {overlay?.draft?.wikidata && <Source game={g} />}
          {existing && (
            <button
              type="button"
              className="quiet move-copy"
              disabled={loading || copy !== existing}
              onClick={() => move(true)}
            >
              {t('moveCopy')}
              <ChevronRight />
            </button>
          )}
        </div>
        <div className="fields">
          <PlatformPicker
            label
            disabled={fromSteam}
            value={copy.sys}
            preferred={g.platforms}
            allowed={g.verified ? g.platforms : undefined}
            onPick={(id) => patch({ sys: id, kind: id === 'pc' ? 'digital' : copy.kind })}
          />
          <Field label={t('format')}>
            <select
              disabled={fromSteam || (g.verified && !g.physical && !boxed)}
              value={copy.kind}
              onChange={(e) => patch({ kind: e.target.value as Copy['kind'] })}
            >
              <option value="physical">
                {boxed ? t(boxed === 'code' ? 'axBoxCode' : 'axAccessory') : t('physical')}
              </option>
              <option value="digital">{t('digital')}</option>
            </select>
          </Field>
          <Field label={t('edition')}>
            <input
              maxLength={100}
              placeholder={t('standard')}
              value={copy.edition}
              onChange={(e) => patch({ edition: e.target.value })}
            />
          </Field>
          <Field label={t('shop')}>
            <input
              maxLength={80}
              placeholder={t('optional')}
              readOnly={fromSteam}
              value={copy.store}
              onChange={(e) => patch({ store: e.target.value })}
            />
          </Field>
          <Field label={t('date')}>
            <input
              type="date"
              value={copy.date}
              min="1950-01-01"
              max="2099-12-31"
              onChange={(e) => patch({ date: e.target.value })}
            />
          </Field>
          <Field label={t('priceEUR')}>
            <input
              type="number"
              min="0"
              max="999999"
              step=".01"
              placeholder={t('unspecified')}
              value={copy.price}
              onChange={(e) => patch({ price: e.target.value })}
            />
          </Field>
        </div>
        {copy.kind === 'physical' && (
          <>
            <Field label={t('condition')}>
              <select
                value={copy.condition}
                onChange={(e) => patch({ condition: e.target.value as Copy['condition'] })}
              >
                <option value="">{t('unspecified')}</option>
                {['new', 'mint', 'good', 'wear'].map((s) => (
                  <option key={s} value={s}>
                    {t(s)}
                  </option>
                ))}
              </select>
            </Field>
            {copy.photo ? (
              <div className="actions">
                <img className="copy-photo" alt={t('photo')} src={copy.photo} />
                <button type="button" className="btn" onClick={() => patch({ photo: undefined })}>
                  {t('removePhoto')}
                </button>
              </div>
            ) : (
              <div>
                <label className="upload">
                  <ImagePlus />
                  {t('photo')}
                  <input
                    type="file"
                    accept="image/jpeg,image/webp,image/png"
                    onChange={(e) => photo(e.target.files?.[0])}
                  />
                </label>
                <p className="mini muted">{t('photoHint')}</p>
              </div>
            )}
          </>
        )}
        {boxed && copy.kind === 'physical' && (
          <p className="mini">{t(boxed === 'code' ? 'axBoxCodeHelp' : 'axHardwareHelp')}</p>
        )}
        <CollectorFields copy={copy} patch={patch} fixedMedium={!!boxed} />
        {clearing && (
          <label className="notice tick">
            <input type="checkbox" checked={eraseOK} onChange={(e) => erase(e.target.checked)} />
            {t(copy.kind === 'digital' ? 'erasePhysical' : 'eraseDigital')}
          </label>
        )}
        {existing?.added && (
          <p className="mini muted">
            {t('addedOn')} · {new Date(existing.added * 1000).toLocaleDateString(lang)}
          </p>
        )}
        {wrongEdition && (
          <p role="alert" className="notice">
            {t('needSwitch2')}
          </p>
        )}
        {match === 'diffEdition' && !existing && <p className="notice">{t(match)}</p>}
        {duplicate && (
          <div className="copy-warning">
            <b>{t('reviewCopy')}</b>
            <p>{t(match)}</p>
            <label>
              <input type="checkbox" checked={acknowledged} onChange={(e) => confirm(e.target.checked)} />
              {t('intentionalCopy')}
            </label>
          </div>
        )}
        {error && <span role="alert">{error}</span>}
        <div className="actions end">
          {existing && (
            <button
              type="button"
              className="iconBtn red push"
              title={t('removeCopy')}
              aria-label={t('removeCopy')}
              onClick={() => setDel(true)}
            >
              <Trash2 />
            </button>
          )}
          <button type="button" className="btn" onClick={back}>
            {t('cancel')}
          </button>
          <button
            type="submit"
            disabled={loading || wrongEdition || (duplicate && !acknowledged) || (clearing && !eraseOK)}
            className="btn primary"
          >
            {t(existing ? 'save' : duplicate ? 'another' : 'addCopy')}
          </button>
        </div>
      </form>
    </Modal>
  )
}
export function GameDialogs() {
  const { acc, overlay: o } = useApp()
  if (!o) return null
  const g = o.draft || cardById(acc, o.id ?? -1)
  if (o.type === 'add') return o.tab ? <Metadata g={g} /> : <Add />
  if (g && o.type === 'copy') return <EditCopy g={g} />
  if (g && o.type === 'detail') return <Detail g={g} />
  return null
}
function MoveCopy({ g, copy, cancel }: { g: Game; copy: Copy; cancel: () => void }) {
  const { acc, t, reload, close, toast } = useApp()
  const [query, search] = useState('')
  const [limit, more] = useState(7)
  const [to, select] = useState<number | null>(null)
  const [saving, block] = useState(false)
  const [error, warn] = useState('')
  const isSteam = g.steam?.copyId === copy.id
  const label = query.trim()
  const matches = acc.games
    .filter(
      (row) =>
        row.id !== g.id &&
        (!row.verified ||
          (row.platforms.includes(copy.sys) && (row.physical || copy.kind === 'digital'))) &&
        !(isSteam && row.steam) &&
        matchGame(row, label, acc),
    )
    .sort((a, b) => Number(b.verified) - Number(a.verified))
  const fresh =
    label.length > 0 &&
    label.length <= 240 &&
    !!norm(label) &&
    !acc.games.some((x) => norm(x.name) === norm(label))
  const target = to ? cardById(acc, to) : undefined
  const choose = (id: number | null) => {
    warn('')
    select(id)
  }
  async function save() {
    if (to === null || saving) return
    block(true)
    try {
      await api('/api/v1/copies/move', {
        version: acc.version,
        from: g.id,
        copyId: copy.id,
        to,
        title: to ? '' : label,
      })
      await reload(true)
      close()
      toast(t('movedTo', target?.name || label))
    } catch (e) {
      if (e instanceof Fault && e.status === 409) {
        close()
        await reload().catch(() => {})
        toast(t('conflict'))
      } else warn(t('unsaved'))
    } finally {
      block(false)
    }
  }
  return (
    <Modal heading={t('moveCopy')}>
      <MiniGame
        g={g}
        sub={[hardware(copy.sys).name, t(copy.kind), copy.edition].filter(Boolean).join(' · ')}
      />
      {to === null ? (
        <>
          <SearchInput
            auto
            hint={t('findCorrect')}
            v={query}
            change={(v) => {
              search(v)
              more(7)
            }}
          />
          <div className="pick-list match-list">
            {fresh && (
              <button type="button" className="new-match" onClick={() => choose(0)}>
                <Plus />
                {t('newGame')} · {label}
              </button>
            )}
            {matches.slice(0, limit).map((k) => (
              <button key={k.id} onClick={() => choose(k.id)}>
                <MiniGame
                  g={k}
                  sub={[k.year, k.studio, k.platforms.map((p) => hardware(p).short).join(' / ')]
                    .filter(Boolean)
                    .join(' · ')}
                />
                <ChevronRight />
              </button>
            ))}
            {!fresh && !matches.length && <Empty />}
            {limit < matches.length && (
              <button className="quiet" onClick={() => more(limit + 10)}>
                {t('moreGames')}
              </button>
            )}
          </div>
          <button type="button" className="btn" onClick={cancel}>
            {t('cancel')}
          </button>
        </>
      ) : (
        <>
          <span className="eyebrow">{t('moveTo')}</span>
          {target ? (
            <MiniGame g={target} sub={[target.year, target.studio].filter(Boolean).join(' · ')} />
          ) : (
            <strong>
              {label} · {t('newGame')}
            </strong>
          )}
          <p className="muted">{t('moveDetails')}</p>
          {g.copies.length === 1 && <p className="notice">{t('lastCopyMove')}</p>}
          {error && <p role="alert">{error}</p>}
          <div className="actions end">
            <button className="btn" disabled={saving} onClick={() => choose(null)}>
              {t('back')}
            </button>
            <button className="btn primary confirm-move" disabled={saving} onClick={save}>
              {t('confirmMove')}
            </button>
          </div>
        </>
      )}
    </Modal>
  )
}
