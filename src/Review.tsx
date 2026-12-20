import { useState, useRef, type ReactNode } from 'react'
import {
  Check,
  CheckCircle2,
  ChevronDown,
  Clock3,
  ImageIcon,
  ListChecks,
  Pencil,
  RotateCcw,
  X,
} from 'lucide-react'
import { api, Fault } from './api'
import { type Action, type Proposal } from './mcp'
import { type T, Field, locale, useApp, matchGame } from './context'
import { cardById, hardware, isSystem, type System } from './library'
import { PlatformPicker } from './PlatformPicker'
import { translations } from './words'

export function attributes(a: Action, t: T) {
  const label = (key: string, value?: string) =>
    value === undefined ? '' : t(key) + ' · ' + (value || t('unspecified'))
  const tag = (v: string) => (Object.hasOwn(translations, 'item_' + v) ? t('item_' + v) : v)
  return [
    a.position,
    a.condition === undefined
      ? ''
      : a.condition === 'unknown'
        ? t('unspecified')
        : Object.hasOwn(translations, a.condition)
          ? t(a.condition)
          : a.condition,
    label('date', a.purchaseDate),
    label('priceEUR', a.priceEUR),
    a.region,
    a.boxLanguage,
    a.barcode,
    ...(
      [
        ['itemMedium', a.medium],
        ['itemAccess', a.access],
        ['itemSeal', a.seal],
        ['itemBox', a.box],
        ['itemManual', a.manual],
      ] as const
    ).map(([k, v]) => (v ? label(k, tag(v)) : '')),
  ].filter(Boolean)
}
type ReviseProps = { item: Proposal; refresh: () => void }
export function Revise({ item, refresh }: ReviseProps) {
  const a = item.action
  const { t, acc, toast } = useApp()
  const [open, edit] = useState(false)
  const [system, choose] = useState<System | undefined>(a.system)
  const [kind, format] = useState(a.kind)
  const [edition, set] = useState(a.edition || '')
  const [issue, warn] = useState(false)
  const [query, search] = useState('')
  const [gameId, setGame] = useState<number>()
  const [busy, block] = useState(false)
  const list = query.trim() ? acc.games.filter((g) => matchGame(g, query, acc)).slice(0, 8) : []
  async function update() {
    if (busy || !system) return
    block(true)
    warn(false)
    try {
      await api('/api/v1/proposals/' + encodeURIComponent(item.id) + '/revise', {
        system,
        kind,
        edition,
        gameId,
        proof: item.proof,
      })
      toast(t('reviewUpdated'))
      edit(false)
      refresh()
    } catch {
      warn(true)
      refresh()
    } finally {
      block(false)
    }
  }
  if (!open)
    return (
      <button className="quiet revise-row" type="button" onClick={() => edit(true)}>
        <Pencil />
        {t('correctProposal')}
      </button>
    )
  return (
    <div className="proposal-edit">
      <PlatformPicker value={system} onPick={choose} label />
      <Field label={t('format')}>
        <select value={kind} onChange={(e) => format(e.target.value as Action['kind'])}>
          <option value="physical">{t('physical')}</option>
          <option value="digital">{t('digital')}</option>
        </select>
      </Field>
      <Field label={t('edition')}>
        <input value={edition} maxLength={100} onChange={(e) => set(e.target.value)} />
      </Field>
      <Field label={t('matchExisting')}>
        <input
          type="search"
          placeholder={t('search')}
          value={query}
          onChange={(e) => {
            search(e.target.value)
            setGame(undefined)
          }}
        />
      </Field>
      {list.length > 0 && (
        <div className="proposal-matches">
          {list.map((g) => (
            <button
              className="btn slim"
              key={g.id}
              aria-pressed={gameId === g.id}
              onClick={() => setGame(gameId === g.id ? undefined : g.id)}
            >
              {g.name} {g.year || ''}
              {gameId === g.id && <Check />}
            </button>
          ))}
        </div>
      )}
      {issue && <p role="alert">{t('checkMatch')}</p>}
      <div className="actions">
        <button type="button" className="btn slim" disabled={busy} onClick={() => edit(false)}>
          {t('cancel')}
        </button>
        <button type="button" className="btn slim" disabled={busy || (!!query && !gameId)} onClick={update}>
          {t('reviewAgain')}
        </button>
      </div>
    </div>
  )
}
export function Drafts({ rows, refresh }: { rows: Proposal[]; refresh: () => void }) {
  const { acc, t, toast } = useApp()
  const [busy, set] = useState(false)
  async function recover(item: Proposal, discard: boolean) {
    if (busy) return
    set(true)
    try {
      await api('/api/v1/proposals/' + encodeURIComponent(item.id) + '/revise', {
        proof: item.proof,
        discard,
      })
      toast(t(discard ? 'cancelled' : 'reviewUpdated'))
      refresh()
    } catch (e) {
      toast(t(e instanceof Fault && e.status === 429 ? 'queueFull' : 'checkMatch'))
    } finally {
      set(false)
    }
  }
  if (!rows.length) return null
  return (
    <details className="shelf-details">
      <summary>
        <Clock3 />
        {t('photoDrafts')} · {rows.length}
        <ChevronDown />
      </summary>
      <p className="muted">{t('draftPolicy')}</p>
      {rows.map((item) => (
        <div className="draft-row" key={item.id}>
          <span>
            {item.action.batch} · {item.action.position} ·{' '}
            {item.action.title ||
              cardById(acc, item.action.gameId || -1)?.name ||
              item.source?.name ||
              item.action.wikidata}
          </span>
          <div className="actions">
            <button disabled={busy} className="btn slim" onClick={() => recover(item, false)}>
              <RotateCcw />
              {t('resumePhoto')}
            </button>
            <button disabled={busy} className="quiet" onClick={() => recover(item, true)}>
              {t('reject')}
            </button>
          </div>
          <Revise key={item.proof} item={item} refresh={refresh} />
        </div>
      ))}
    </details>
  )
}
type GroupProps = {
  rows: Proposal[]
  render: (p: Proposal) => ReactNode
  decided: (ids: string[]) => void
  refresh: () => void
}
export function ReviewBatches({
  rows,
  render,
  decided,
  refresh,
  readable,
}: GroupProps & { readable: (a: Action) => boolean }) {
  const { acc, t } = useApp()
  const groups = new Map<string, Proposal[]>()
  const rest: Proposal[] = []
  for (const p of rows) {
    if (
      !p.proof ||
      !readable(p.action) ||
      p.action.op !== 'add_copy' ||
      !isSystem(p.action.system || '') ||
      p.stale ||
      p.action.unsure ||
      p.action.allowDuplicate ||
      !(p.action.title || p.source?.name || cardById(acc, p.action.gameId || -1)?.name)
    ) {
      rest.push(p)
      continue
    }
    const key = JSON.stringify([p.connection, p.action.batch || ''])
    const list = groups.get(key) || []
    list.push(p)
    groups.set(key, list)
  }
  const compact = [...groups].filter(([, v]) => v.length > 1 || !!v[0].action.batch)
  for (const v of groups.values()) if (v.length === 1 && !v[0].action.batch) rest.push(v[0])
  const duplicates = rest.filter((p) => p.action?.allowDuplicate).length
  return (
    <>
      {compact.length > 0 && (
        <div className="batch-overview" aria-live="polite">
          <span>
            <CheckCircle2 />
            {t('batchReady', rows.length - rest.length)}
          </span>
          {rest.length - duplicates > 0 && <span>{t('batchReview', rest.length - duplicates)}</span>}
          {!!duplicates && <span>{t('batchDupes', duplicates)}</span>}
        </div>
      )}
      {compact.map(([key, group]) => (
        <Group key={key} rows={group} render={render} decided={decided} refresh={refresh} />
      ))}
      {rest.length > 0 && compact.length > 0 && <h3 className="batch-other">{t('separateReview')}</h3>}
      <div className="review-items">{rest.map(render)}</div>
    </>
  )
}
function Group({ rows, render, decided, refresh }: GroupProps) {
  const { t, acc, lang, toast } = useApp()
  const [skip, omit] = useState<Set<string>>(() => new Set())
  const [editing, edit] = useState<string>()
  const [review, preview] = useState<Proposal[]>()
  const [busy, block] = useState(false)
  const anchor = useRef<HTMLDivElement>(null)
  const working = useRef(false)
  const selected = rows.filter((p) => !skip.has(p.id))
  const stale = review?.some((p) => !rows.some((row) => row.id === p.id && row.proof === p.proof))
  const group = rows[0]
  const sorted = [...(review || rows)].sort((a, b) =>
    (a.action.position || '').localeCompare(b.action.position || '', lang, { numeric: true }),
  )
  function jump() {
    requestAnimationFrame(() => {
      anchor.current?.focus({ preventScroll: true })
      anchor.current?.scrollIntoView({ block: 'start' })
    })
  }
  async function approve() {
    if (working.current || !review?.length || stale) return
    working.current = true
    block(true)
    try {
      const result = await api<{ rows: { id: string; status: string }[]; added: number }>(
        '/api/v1/review/batch',
        { rows: review.map(({ id, proof }) => ({ id, proof })) },
      )
      const done = result.rows.filter((r) => r.status === 'approved').map((r) => r.id)
      decided(done)
      toast(t('batchResult', result.added, review.length - done.length))
    } catch {
      const states = await Promise.allSettled(
        review.map((p) => api<{ status: string }>('/api/v1/proposals/' + encodeURIComponent(p.id))),
      )
      const approved = review.filter((_, i) => {
        const s = states[i]
        return s.status === 'fulfilled' && s.value.status === 'approved'
      })
      decided(approved.map((p) => p.id))
      toast(t(approved.length === review.length ? 'approved' : 'checkDecision'))
      refresh()
    } finally {
      working.current = false
      block(false)
      preview(undefined)
      jump()
    }
  }
  return (
    <div className="photo-batch" tabIndex={-1} ref={anchor} aria-busy={busy}>
      <div className="batch-top">
        <span>
          <ImageIcon />
          <strong>{group.action.batch || t('photoGroup')}</strong>
        </span>
        <small>
          {group.name} ·{' '}
          {t(
            'expiresAt',
            new Date(Math.min(...rows.map((p) => p.expires)) * 1000).toLocaleTimeString(locale(lang), {
              timeStyle: 'short',
            }),
          )}
        </small>
      </div>
      {review && (
        <p className="batch-notice" role="status">
          {t(stale ? 'oldProposal' : 'batchConfirm', review.length)}
        </p>
      )}
      <div className="photo-list">
        {sorted.map((p, i) => {
          const a = p.action
          const title = a.title || p.source?.name || cardById(acc, a.gameId || -1)?.name || ''
          return (
            <div key={p.id} className="photo-row">
              <div className="photo-line">
                <label>
                  {review ? (
                    <Check />
                  ) : (
                    <input
                      type="checkbox"
                      checked={!skip.has(p.id)}
                      onChange={() => {
                        const next = new Set(skip)
                        if (!next.delete(p.id)) next.add(p.id)
                        omit(next)
                      }}
                    />
                  )}
                  <span>
                    <strong translate="no">{title}</strong>
                    <small>
                      {[
                        hardware(a.system!).short,
                        t(a.kind!),
                        p.source?.year || cardById(acc, a.gameId || -1)?.year || '',
                        a.edition,
                        a.store,
                        ...attributes(a, t),
                      ]
                        .filter(Boolean)
                        .join(' · ')}
                    </small>
                  </span>
                </label>
                {!review && (
                  <button
                    aria-label={t('reviewItem', title)}
                    className="iconBtn"
                    aria-expanded={editing === p.id}
                    onClick={() => edit(editing === p.id ? undefined : p.id)}
                  >
                    {editing === p.id ? <X /> : <Pencil />}
                  </button>
                )}
              </div>
              {editing === p.id && !review && <div className="review-items">{render(p)}</div>}
            </div>
          )
        })}
      </div>
      <div className="batch-tools">
        {review ? (
          <>
            <button
              className="btn"
              disabled={busy}
              onClick={() => {
                preview(undefined)
                jump()
              }}
            >
              {t('back')}
            </button>
            <button className="btn primary" disabled={busy || stale} onClick={approve}>
              <Check />
              {t('batchAdd', review.length)}
            </button>
          </>
        ) : (
          <>
            <button
              className="quiet"
              onClick={() =>
                omit(selected.length === rows.length ? new Set(rows.map((p) => p.id)) : new Set())
              }
            >
              {t(selected.length === rows.length ? 'clearSelection' : 'allRows')}
            </button>
            <button
              className="btn primary"
              disabled={!selected.length}
              onClick={() => {
                edit(undefined)
                preview(selected)
                jump()
              }}
            >
              <ListChecks />
              {t('reviewSelected', selected.length)}
            </button>
          </>
        )}
      </div>
    </div>
  )
}
