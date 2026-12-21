import { useEffect, useState } from 'react'
import { ArrowDown, ArrowUpRight, ChevronDown, Files, Search } from 'lucide-react'
import { type System } from './library'
import { api } from './api'
import { useApp, locale } from './context'

type Candidate = {
  wikidata: string
  name: string
  source: string
  year: number
  studio: string
  collected?: boolean
  possibleCopy?: boolean
}
type Report = {
  date: string
  reference?: string
  compared: boolean
  singleIndex: number
  singleIGDB: number
  overlap: number
  reviewed: number
  pending: number
  total: number
  entries: Candidate[]
}
export function CatalogReview({ sys }: { sys: System }) {
  const { t, lang, num, acc } = useApp()
  const [expanded, expand] = useState(false)
  const [input, search] = useState('')
  const [query, setQuery] = useState('')
  const [offset, more] = useState(0)
  const [report, show] = useState<Report>()
  const [error, warn] = useState(false)
  const [busy, wait] = useState(false)
  const [attempt, retry] = useState(0)
  useEffect(() => {
    const timer = setTimeout(() => {
      setQuery(input.trim())
      more(0)
    }, 240)
    return () => clearTimeout(timer)
  }, [input])
  useEffect(() => {
    if (!expanded) return
    let active = true
    wait(true)
    warn(false)
    api<Report>('/api/v1/catalogue/review', { system: sys, query, limit: 12, offset })
      .then((result) => {
        if (active)
          show((previous) =>
            offset && previous
              ? { ...result, entries: [...previous.entries.slice(0, offset), ...result.entries] }
              : result,
          )
      })
      .catch(() => {
        if (active) warn(true)
      })
      .finally(() => {
        if (active) wait(false)
      })
    return () => {
      active = false
    }
  }, [sys, expanded, query, offset, attempt, acc.version])
  return (
    <details className="ax-catalog" onToggle={(e) => expand(e.currentTarget.open)}>
      <summary>
        <Files />
        {t('axCandidates')}
        <ChevronDown />
      </summary>
      <div className="ax-catalog-body">
        {report && (
          <>
            <div className="ax-identity">
              <strong>{t('axCrosscheck')}</strong>
              <time dateTime={report.date}>
                {new Date(report.date + 'T12:00Z').toLocaleDateString(locale(lang), {
                  timeZone: 'UTC',
                  dateStyle: 'long',
                })}
              </time>
            </div>
            <div className="ax-counts">
              <span>
                <small>{t('reviewedSet')}</small>
                <b>{num(report.reviewed)}</b>
              </span>
              <span>
                <small>Wikidata</small>
                <b>{num(report.singleIndex)}</b>
              </span>
              <span>
                <small>IGDB</small>
                <b>{report.compared ? num(report.singleIGDB) : '—'}</b>
              </span>
              <span>
                <small>{t('axToReview')}</small>
                <b>{report.compared ? num(report.pending) : '—'}</b>
              </span>
            </div>
            <p>
              {report.compared && report.overlap > 0 && report.pending === 0
                ? t('axAllCompared', num(report.overlap))
                : t(report.compared ? 'axCatalogNote' : 'axNoMapping')}
            </p>
            <div className="actions">
              <a
                className="quiet"
                href="https://www.wikidata.org/wiki/Property:P400"
                target="_blank"
                rel="noreferrer"
              >
                Wikidata <ArrowUpRight />
              </a>
              <a className="quiet" href="https://www.igdb.com/" target="_blank" rel="noreferrer">
                IGDB <ArrowUpRight />
              </a>
              {report.reference && (
                <a className="quiet" href={report.reference} target="_blank" rel="noreferrer">
                  NSwitchEx · {t('axPalSpain')} <ArrowUpRight />
                </a>
              )}
              <a
                className="quiet"
                href="https://github.com/Ulzuhan/oneleft/blob/main/docs/EXCLUSIVOS.md"
                target="_blank"
                rel="noreferrer"
              >
                {t('axMethod')}
                <ArrowUpRight />
              </a>
            </div>
            {!!report.pending && (
              <>
                <label className="gx-search">
                  <Search />
                  <input
                    type="search"
                    maxLength={120}
                    value={input}
                    placeholder={t('axSearch')}
                    aria-label={t('axSearch')}
                    onChange={(e) => search(e.target.value)}
                  />
                </label>
                <div className="ax-candidate-list" aria-busy={busy}>
                  {report.entries.map((row) => (
                    <a key={row.wikidata} target="_blank" rel="noreferrer" href={row.source}>
                      <span>
                        <strong>{row.name}</strong>
                        <small>{[row.year, row.studio].filter(Boolean).join(' · ')}</small>
                      </span>
                      {row.collected ? (
                        <b>{t('gxOwnedVersions')}</b>
                      ) : row.possibleCopy ? (
                        <b>{t('reviewCopy')}</b>
                      ) : null}
                      <ArrowUpRight />
                    </a>
                  ))}
                </div>
                {!busy && !report.entries.length && <p role="status">{t('noResults')}</p>}
                {report.total > report.entries.length && (
                  <button className="quiet" disabled={busy} onClick={() => more(report.entries.length)}>
                    <ArrowDown />
                    {t('axMore')} · {num(report.entries.length)} / {num(report.total)}
                  </button>
                )}
              </>
            )}
          </>
        )}
        {error && (
          <p role="alert">
            {t('connectionIssue')}{' '}
            <button className="quiet" onClick={() => retry((n) => n + 1)}>
              {t('retry')}
            </button>
          </p>
        )}
        {busy && <p role="status">{t('loading')}</p>}
      </div>
    </details>
  )
}
