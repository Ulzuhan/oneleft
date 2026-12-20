import { Fragment, useEffect, useState } from 'react'
import { Database, ExternalLink, Plus } from 'lucide-react'
import { api } from './api'
import { Cover, useApp } from './context'
import { type Game, type System, emptyGame, hardware, has, nextID, norm } from './library'

type Entry = Pick<Game, 'name' | 'year' | 'genre' | 'studio' | 'platforms' | 'art'> & {
  wikidata: string
  match: string
  possibleIds?: number[]
  gameId?: number
}
type Results = { entries: Entry[]; size: number; total: number; offset: number }

export function Source({ game }: { game: Game }) {
  const { t } = useApp()
  if (!game.wikidata) return null
  return (
    <a
      href={'https://www.wikidata.org/wiki/' + game.wikidata}
      target="_blank"
      rel="noreferrer"
      className="quiet small data-source"
    >
      <ExternalLink /> Wikidata · {game.wikidata}
      <span className="sr-only">{t('sourceRecord')}</span>
    </a>
  )
}

export function Lookup({
  query,
  system,
  current,
  localMatches = false,
  onPick,
}: {
  query: string
  system?: System
  current?: Game
  localMatches?: boolean
  onPick: (record: Game, existing: boolean) => void
}) {
  const { acc, t, num } = useApp()
  const [result, set] = useState<Results>()
  const [failed, fail] = useState(false)
  const [page, jump] = useState(0)
  const q = query.trim().slice(0, 120)
  const valid = norm(q).length >= 2
  useEffect(() => {
    jump(0)
  }, [q, system])
  useEffect(() => {
    let live = true
    fail(false)
    set(undefined)
    if (!valid) return
    const timer = window.setTimeout(async () => {
      try {
        const data = await api<Results>('/api/v1/catalogue', {
          query: q,
          system,
          offset: page * 8,
          limit: 8,
        })
        if (live) set(data)
      } catch {
        if (live) fail(true)
      }
    }, 220)
    return () => {
      live = false
      clearTimeout(timer)
    }
  }, [q, system, page, valid])
  if (!valid) return null
  if (failed)
    return (
      <p role="alert" className="mini muted">
        {t('catalogError')}
      </p>
    )
  if (!result)
    return (
      <span role="status" className="mini muted">
        {t('looking')}
      </span>
    )
  const known = new Map(acc.games.filter((g) => g.wikidata).map((g) => [g.wikidata, g]))
  const candidates = result.entries.filter((row) => {
    const k = known.get(row.wikidata)
    if (k && current && k.id !== current.id) return false
    return !(k && !current && norm(k.name + ' ' + k.studio).includes(norm(q)))
  })
  const hasMore = (page + 1) * 8 < Math.min(result.total, 2000)
  if (!candidates.length && !hasMore && !page)
    return localMatches ? null : (
      <p role="status" className="mini muted">
        {t('catalogMissing')}
      </p>
    )
  return (
    <section className="lookup">
      <div className="lookup-title">
        <Database />
        <span>{t('localResults')}</span>
        <small>{num(result.size)} · Wikidata</small>
      </div>
      <div className="pick-list">
        {candidates.map((row) => {
          const { match, possibleIds, gameId, ...facts } = row
          const existing = known.get(row.wikidata)
          const entry =
            existing && !current
              ? existing
              : { ...emptyGame(nextID(acc), facts.name, row.platforms[0]), ...facts }
          const caption = [
            row.match,
            entry.year,
            entry.studio,
            system
              ? hardware(system).name
              : entry.platforms
                  .slice(0, 5)
                  .map((p) => hardware(p).short)
                  .join(' / ') + (entry.platforms.length > 5 ? ' +' + (entry.platforms.length - 5) : ''),
            has(entry) ? t('owned') : '',
          ]
            .filter(Boolean)
            .join(' · ')
          return (
            <Fragment key={row.wikidata}>
              {!current && possibleIds?.length ? (
                <div className="copy-warning">
                  <p>{t('reviewTitle')}</p>
                  {acc.games
                    .filter((g) => possibleIds.includes(g.id))
                    .map((g) => (
                      <button type="button" className="quiet" key={g.id} onClick={() => onPick(g, true)}>
                        {g.name} · {t('addCopy')}
                      </button>
                    ))}
                </div>
              ) : null}
              <button type="button" onClick={() => onPick(entry, !!existing && !current)}>
                <span className="entry">
                  <Cover small g={entry} />
                  <span>
                    <strong>{entry.name}</strong>
                    <small>{caption}</small>
                  </span>
                </span>
                <Plus />
              </button>
            </Fragment>
          )
        })}
      </div>
      {(hasMore || page > 0) && (
        <div className="actions apart">
          <button type="button" disabled={page === 0} className="quiet" onClick={() => jump(page - 1)}>
            {t('back')}
          </button>
          <span className="muted mini">
            {num(page * 8 + 1)}–{num(page * 8 + result.entries.length)} / {num(result.total)}
          </span>
          <button type="button" disabled={!hasMore} className="quiet" onClick={() => jump(page + 1)}>
            {t('next')}
          </button>
        </div>
      )}
    </section>
  )
}
