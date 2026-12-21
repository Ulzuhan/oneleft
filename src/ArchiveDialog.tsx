import { useEffect, useRef, useState } from 'react'
import { Download, FileUp, FolderLock } from 'lucide-react'
import { Modal, useApp } from './context'
import { api, Fault } from './api'
import { FileDelegate } from './AssistAccess'
import { parseArchive } from './archive'

import { hardware, type System } from './library'

type Candidate = {
  key: string
  title: string
  system: System
  kind: 'physical' | 'digital'
  edition: string
  region: string
  store: string
}
type Preview = {
  id: string
  files: string[]
  result: {
    fresh: boolean
    editions: number
    offers: number
    giftLists: number
    wishes: number
    candidates?: Candidate[]
    copies: number
    titles: number
    lists: number
    skipped: number
    examples: string[]
  }
}
const base = '/api/v1/archive/'
export function ArchiveDialog() {
  const { t, acc, toast, reload, close } = useApp()
  const [busy, set] = useState(false)
  const [error, warn] = useState('')
  const [plan, preview] = useState<Preview>()
  const [done, progress] = useState(0)
  const [version] = useState(acc.version)
  const blobs = useRef<Map<string, Blob>>(new Map())
  const live = useRef(true)
  const data = useRef<unknown>(null)
  const [choices, pick] = useState(new Set<string>())
  const [confirmed, confirm] = useState(new Set<string>())
  const [limit, show] = useState(40)
  const changed = choices.size !== confirmed.size || Array.from(choices).some((k) => !confirmed.has(k))
  const staged = useRef('')
  function discard() {
    const id = staged.current
    staged.current = ''
    blobs.current.clear()
    data.current = null
    if (id) void api(base + id, undefined, 'DELETE').catch(() => {})
  }
  useEffect(() => {
    live.current = true
    return () => {
      live.current = false
      discard()
    }
  }, [])
  async function load(file?: File) {
    if (!file || busy) return
    set(true)
    warn('')
    discard()
    progress(0)
    pick(new Set())
    confirm(new Set())
    show(40)
    try {
      const { entries, archive } = await parseArchive(file)
      if (!live.current) return
      const p = await api<Preview>(base + 'preview', { version, archive })
      staged.current = p.id
      if (!live.current) {
        discard()
        return
      }
      data.current = archive
      blobs.current = entries
      preview(p)
    } catch (e) {
      warn(
        t(
          e instanceof Fault && e.status === 409
            ? 'conflict'
            : e instanceof Fault && e.status === 507
              ? 'storageLimit'
              : e instanceof Fault && e.status === 429
                ? 'largeArchive'
                : 'archiveBad',
        ),
      )
    } finally {
      set(false)
    }
  }
  async function recalculate() {
    if (!plan || !data.current || !changed || version !== acc.version || busy || done > 0) return
    set(true)
    warn('')
    try {
      const next = await api<Preview>(base + 'preview', {
        version,
        archive: data.current,
        includeCopies: Array.from(choices),
      })
      staged.current = next.id
      if (!live.current) {
        discard()
        return
      }
      preview(next)
      confirm(choices)
    } catch (e) {
      warn(
        t(
          e instanceof Fault && e.status === 409
            ? 'conflict'
            : e instanceof Fault && e.status === 429
              ? 'archiveThrottle'
              : 'archiveCheck',
        ),
      )
    } finally {
      set(false)
    }
  }
  async function stageImages() {
    if (!plan || changed || version !== acc.version) throw new Fault(409)
    for (let i = done; i < plan.files.length; i++) {
      if (!live.current) return
      const id = plan.files[i]
      const image = blobs.current.get('photos/' + id + '.jpg')
      if (!image) throw Error()
      await api(base + plan.id + '/photo/' + id, image)
      progress(i + 1)
    }
    if (!live.current) return
  }
  async function restore() {
    if (!plan || changed || version !== acc.version || busy) return
    set(true)
    warn('')
    let applying = false
    try {
      await stageImages()
      if (!live.current) return
      applying = true
      await api(base + plan.id + '/apply', { version })
      staged.current = ''
      await reload()
      close()
      toast(t('restoreDone'))
    } catch (e) {
      if (e instanceof Fault && e.status === 507) {
        discard()
        preview(undefined)
        warn(t('storageLimit'))
      } else if (applying || (e instanceof Fault && [404, 409].includes(e.status))) {
        discard()
        preview(undefined)
        await reload().catch(() => {})
        warn(t('archiveCheck'))
      } else warn(t(e instanceof Fault && e.status === 429 ? 'archiveThrottle' : 'archiveInterrupted'))
    } finally {
      set(false)
    }
  }
  const summary = plan?.result
  return (
    <Modal
      heading={t('archiveTitle')}
      back={!plan}
      footer={
        plan && (
          <>
            <button
              disabled={busy}
              className="btn"
              onClick={() => {
                discard()
                preview(undefined)
                warn('')
              }}
            >
              {t('cancel')}
            </button>
            <button
              className="btn primary"
              disabled={
                busy ||
                version !== acc.version ||
                (!changed &&
                  !summary?.fresh &&
                  !summary?.copies &&
                  !summary?.wishes &&
                  !summary?.lists &&
                  !summary?.editions &&
                  !summary?.offers &&
                  !summary?.giftLists)
              }
              onClick={changed ? recalculate : restore}
            >
              {t(
                busy
                  ? 'loading'
                  : changed
                    ? 'reviewExtras'
                    : summary?.fresh
                      ? 'restoreAccount'
                      : 'addMissing',
              )}
            </button>
          </>
        )
      }
    >
      <div className="form">
        {error && (
          <p role="alert" className="notice">
            {error}
          </p>
        )}
        {version !== acc.version && <p role="alert">{t('conflict')}</p>}
        {!plan ? (
          <>
            <div className="notice">
              <FolderLock /> {t('privateArchive')}
            </div>
            <a href="/api/v1/archive" download className="btn primary">
              <Download />
              {t('exportAll')}
            </a>
            <p className="muted">{t('archiveHint')}</p>
            <label className="upload">
              <FileUp />
              {t(busy ? 'loading' : 'restorePreview')}
              <input
                type="file"
                disabled={busy}
                accept=".tar,application/x-tar"
                onChange={(e) => {
                  void load(e.target.files?.[0])
                  e.target.value = ''
                }}
              />
            </label>
          </>
        ) : (
          summary && (
            <>
              {!changed && (
                <FileDelegate
                  kind="restore"
                  key={plan.id}
                  id={plan.id}
                  disabled={busy}
                  prepare={async () => {
                    set(true)
                    try {
                      await stageImages()
                    } finally {
                      set(false)
                    }
                  }}
                  assigned={() => {
                    staged.current = ''
                    close()
                  }}
                />
              )}
              <h3>{t(summary.fresh ? 'preview' : 'archiveAdditions')}</h3>
              <p>{t(summary.fresh ? 'restoreNew' : 'restoreExisting')}</p>
              <div className="restore-data" aria-live="polite">
                {changed ? (
                  <p>{t('restoreChanged')}</p>
                ) : (
                  <>
                    <b>{t('inventorySub', summary.titles, summary.copies)}</b>
                    <span>{t('restoreAssets', plan.files.length, summary.lists)}</span>
                    {summary.editions + summary.offers + summary.giftLists > 0 && (
                      <span>{t('giftRestore', summary.editions, summary.offers, summary.giftLists)}</span>
                    )}
                    {summary.wishes > 0 && <span>{t('restoreWishes', summary.wishes)}</span>}
                    {confirmed.size > 0 && <span>{t('additionalPicked', confirmed.size)}</span>}
                    {summary.skipped > 0 && (
                      <details className="archive-options">
                        <summary>{t('archiveSkipped', summary.skipped)}</summary>
                        <p>{t('archiveMatches')}</p>
                        <span>
                          {summary.examples.join(', ')}
                          {summary.skipped > summary.examples.length ? '…' : ''}
                        </span>
                      </details>
                    )}
                  </>
                )}
              </div>
              {!!summary.candidates?.length && (
                <details className="archive-options">
                  <summary>
                    {t('archiveExtra')} · {choices.size}/{summary.candidates.length}
                  </summary>
                  <p>{t('archiveExtraHint')}</p>
                  <div className="bulk-list">
                    {summary.candidates.slice(0, limit).map((c) => (
                      <label key={c.key}>
                        <input
                          type="checkbox"
                          disabled={busy || done > 0}
                          checked={choices.has(c.key)}
                          onChange={() => {
                            const next = new Set(choices)
                            if (!next.delete(c.key)) next.add(c.key)
                            pick(next)
                          }}
                        />
                        <span>
                          {c.title}
                          <small>
                            {[hardware(c.system).name, t(c.kind), c.edition, c.region, c.store]
                              .filter(Boolean)
                              .join(' · ')}
                          </small>
                        </span>
                      </label>
                    ))}
                    {summary.candidates.length > limit && (
                      <button className="quiet" onClick={() => show(limit + 40)}>
                        {t('more')}
                      </button>
                    )}
                  </div>
                </details>
              )}
              {busy && !changed && <p role="status">{t('restoreProgress', done, plan.files.length)}</p>}
            </>
          )
        )}
      </div>
    </Modal>
  )
}
