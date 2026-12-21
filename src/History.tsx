import { useEffect, useState } from 'react'
import { ChevronDown, History, Undo2 } from 'lucide-react'
import { useApp, locale } from './context'
import { api } from './api'
import type { HistoryItem } from './mcp'
type UndoPreview = { affected: string[]; skipped: string[]; id: string; version: number }
export function HistoryPanel({
  rows,
  refresh,
  dots = false,
}: {
  rows?: HistoryItem[]
  refresh?: () => void
  dots?: boolean
}) {
  const { acc, t, lang, toast, reload } = useApp()
  const [info, setInfo] = useState<HistoryItem[]>([])
  const [preview, show] = useState<UndoPreview>()
  const [busy, setBusy] = useState(false)
  const [expanded, expand] = useState(false)
  const [error, fail] = useState(false)
  useEffect(() => {
    if (dots) return
    let live = true
    api<{ history: HistoryItem[] }>('/api/v1/history?review=4')
      .then((res) => {
        if (live) setInfo(res.history)
      })
      .catch(() => {
        if (live) fail(true)
      })
    return () => {
      live = false
    }
  }, [acc.version, dots])
  const list = (rows || info).filter(
    (row) =>
      !dots ||
      row.kind === 'batch' ||
      row.kind === 'revision' ||
      row.kind === 'covers' ||
      row.kind === 'metadata',
  )
  if (!list.length) return error ? <p className="notice">{t('connectionIssue')}</p> : null
  async function review(id: string, confirm = false) {
    if (busy || (confirm && (!preview || preview.id !== id))) return
    setBusy(true)
    fail(false)
    try {
      const version = confirm ? preview!.version : acc.version
      const body = await api<UndoPreview>('/api/v1/history/' + encodeURIComponent(id) + '/undo', {
        version,
        preview: !confirm,
      })
      if (confirm) {
        show(undefined)
        await reload()
        refresh?.()
        toast(t('undoDone', body.affected.length))
      } else show({ ...body, id, version })
    } catch {
      fail(true)
      show(undefined)
      refresh?.()
      await reload().catch(() => {})
    } finally {
      setBusy(false)
    }
  }
  return (
    <section className="history-panel">
      <button className="quiet" aria-expanded={expanded} onClick={() => expand(!expanded)}>
        <History />
        {t('undoLog')} · {list.length} <ChevronDown />
      </button>
      {expanded && (
        <div>
          <p className="mini muted">{t('undoLimit')}</p>
          {error && <p role="alert">{t('undoConflict')}</p>}
          {list.map((row) => (
            <div key={row.id} className="history-row">
              <div className="between">
                <span>
                  <b>
                    {t('history_' + row.kind)} · {row.count}
                  </b>
                  <small>
                    {new Date(row.at * 1000).toLocaleString(locale(lang), {
                      dateStyle: 'medium',
                      timeStyle: 'short',
                    })}
                  </small>
                </span>
                <button className="btn slim" disabled={busy} onClick={() => review(row.id)}>
                  <Undo2 />
                  {t('reviewUndo')}
                </button>
              </div>
              {preview?.id === row.id && (
                <div className="undo-preview" aria-live="polite">
                  {preview.skipped.length > 0 && (
                    <p>
                      {t('undoSkipped', preview.skipped.length)} · {preview.skipped.join(', ')}
                    </p>
                  )}
                  {preview.affected.length > 0 && (
                    <p>
                      {t('undoList', preview.affected.length)} · {preview.affected.join(', ')}
                    </p>
                  )}
                  <div className="actions">
                    <button className="btn" disabled={busy} onClick={() => show(undefined)}>
                      {t('cancel')}
                    </button>
                    {!!preview.affected.length && (
                      <button
                        className="btn danger"
                        disabled={busy || preview.version !== acc.version}
                        onClick={() => review(row.id, true)}
                      >
                        {t('undoSelected')}
                      </button>
                    )}
                  </div>
                </div>
              )}
            </div>
          ))}
        </div>
      )}
    </section>
  )
}
