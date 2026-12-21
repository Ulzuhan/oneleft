import { useState, type CSSProperties } from 'react'
import { ImageIcon, Search } from 'lucide-react'
import { CoverWarnings } from './AssistReview'
import { hardware, type Game } from './library'
import { useApp } from './context'
import { api } from './api'

// A typographic jacket stays distinguishable at shelf size. Its design and
// colour come from the title, not a repeated illustration of a different game.
export function TitleCover({ g, small }: { g: Pick<Game, 'name'> & Partial<Game>; small: boolean }) {
  let seed = 2166136261
  for (const c of g.name) seed = Math.imul(seed ^ c.charCodeAt(0), 16777619) >>> 0
  const sys = g.copies?.[0]?.sys || g.platforms?.[0]
  const palettes = [
    ['#071531', '#6156dc', '#91eeff'],
    ['#280e1f', '#d44728', '#ffbd55'],
    ['#0b173c', '#214ec7', '#58d0ff'],
    ['#0d2026', '#035e60', '#a1ed97'],
    ['#1b0f38', '#a33172', '#ff9765'],
    ['#181420', '#595363', '#f4e6d0'],
    ['#251330', '#8037e0', '#f4a6ff'],
    ['#0a1831', '#0556ab', '#fee43d'],
  ][seed % 8]
  const style = {
    '--ink': palettes[0],
    '--mid': palettes[1],
    '--sky': palettes[2],
    '--angle': ((seed >>> 9) % 90) + 10 + 'deg',
    '--size': Math.max(7, Math.min(16, 110 / Math.sqrt(Math.max(1, g.name.length) * 4.5))) + 'cqi',
  } as CSSProperties
  const shape = (seed >>> 6) & 3
  return (
    <span
      className={'cover title-cover tc-' + shape + (small ? ' tiny' : '')}
      aria-hidden="true"
      style={style}
    >
      <span className="tc-print">
        {Array.from({ length: 7 }, (_, i) => (
          <i key={i} style={{ '--i': i } as CSSProperties} />
        ))}
      </span>
      {small ? (
        <b className="tc-mark">
          {g.name
            .match(/[\p{L}\p{N}]/gu)
            ?.slice(0, 2)
            .join('')}
        </b>
      ) : (
        <span className="tc-copy">
          <b>{g.name}</b>
          <span>
            {sys ? hardware(sys).short : 'OneLeft'}
            {g.year ? ' · ' + g.year : ''}
          </span>
        </span>
      )}
    </span>
  )
}

type Entry = {
  title: string
  image: string
  year: number
  systems: string[]
  flags: string[]
  regions?: string[]
}
export function CoverOptions({
  game,
  change,
  useFile,
}: {
  game: Game
  change: (g: Game) => void
  useFile: (f?: File) => Promise<void>
}) {
  const { t, session } = useApp()
  const [results, show] = useState<Entry[]>()
  const [selected, pick] = useState(game.copies[0]?.id || '')
  const [strict, exact] = useState(false)
  const [busy, setBusy] = useState(false)
  const [alias, setAlias] = useState('')
  const query = alias.trim()
  // Send only the public identifier, never pasted tracking or query parameters.
  const igdbSlug = /^https:\/\/(?:www\.)?igdb\.com\/games\/([a-z0-9][a-z0-9_-]{0,239})\/?(?:[?#].*)?$/i
    .exec(query)?.[1]
    ?.toLowerCase()
  const badLink = !igdbSlug && (query.includes('://') || /[@\\]|^www\./i.test(query))
  const invalidQuery = badLink || (!igdbSlug && Array.from(query).length > 240)
  const canSearch = !busy && !invalidQuery && !!game.name.trim()
  const copy = game.copies.find((c) => c.id === selected)
  const [error, warn] = useState(false)
  const url = (k: string) => '/api/v1/covers/igdb/' + encodeURIComponent(k)
  async function request(item?: Entry) {
    if (busy) return
    setBusy(true)
    warn(false)
    try {
      if (!item) {
        const r = await api<{ results: Entry[] }>('/api/v1/covers/search', {
          title: game.name,
          ...(igdbSlug ? { igdbSlug } : query ? { query } : {}),
          system: copy?.sys || (game.platforms.length === 1 ? game.platforms[0] : ''),
          year: game.year,
          edition: copy?.edition,
          region: copy?.region,
          strict,
        })
        show(r.results)
      } else {
        const response = await fetch(url(item.image), { signal: AbortSignal.timeout(15000) })
        if (!response.ok) throw Error()
        await useFile(new File([await response.blob()], 'cover.jpg', { type: 'image/jpeg' }))
      }
    } catch {
      warn(true)
    } finally {
      setBusy(false)
    }
  }
  const photos = game.copies.filter((c) => c.photo)
  return (
    <>
      <button
        className="quiet"
        type="button"
        onClick={() => change({ ...game, artChosen: false, cover: undefined })}
      >
        <ImageIcon />
        {t('usePoster')}
      </button>
      {!!photos.length && (
        <div className="photo-picker">
          <small>{t('useCopyPhoto')}</small>
          {photos.map((c) => (
            <button type="button" key={c.id} onClick={() => change({ ...game, cover: c.photo })}>
              <img alt={t('photo')} src={c.photo} />
              <span>
                {hardware(c.sys).name} · {c.edition || t('standard')}
              </span>
            </button>
          ))}
        </div>
      )}
      {session.coverSearch && (
        <div className="photo-picker">
          <p className="mini">
            {t('igdbNotice')}{' '}
            <a href="https://www.igdb.com/" target="_blank" rel="noreferrer">
              IGDB ↗
            </a>
          </p>
          <label className="gx-field">
            {t('axCoverQuery')}
            <input
              type="search"
              placeholder={game.name}
              value={alias}
              disabled={busy}
              autoComplete="off"
              maxLength={500}
              aria-invalid={invalidQuery}
              onChange={(e) => {
                setAlias(e.target.value)
                show(undefined)
                warn(false)
              }}
              onKeyDown={(e) => {
                if (e.key === 'Enter' && !e.nativeEvent.isComposing) {
                  e.preventDefault()
                  if (canSearch) void request()
                }
              }}
            />
            {invalidQuery && <small role="alert">{t('axCoverBadLink')}</small>}
          </label>
          {game.copies.length > 0 && (
            <label className="gx-field">
              {t('axCompareCopy')}
              <select
                disabled={busy}
                value={selected}
                onChange={(e) => {
                  pick(e.target.value)
                  show(undefined)
                }}
              >
                <option value="">{t('gxAnyEdition')}</option>
                {game.copies.map((c) => (
                  <option key={c.id} value={c.id}>
                    {[hardware(c.sys).short, c.edition, c.region, t(c.kind)].filter(Boolean).join(' · ')}
                  </option>
                ))}
              </select>
            </label>
          )}
          <label className="gx-check">
            <input
              type="checkbox"
              checked={strict}
              disabled={busy}
              onChange={(e) => {
                exact(e.target.checked)
                show(undefined)
              }}
            />
            {t('axExact')}
          </label>
          <button type="button" disabled={!canSearch} className="btn slim" onClick={() => request()}>
            <Search />
            {t('coverLookup')}
          </button>
          {error && <p role="alert">{t('connectionIssue')}</p>}
          {results?.length === 0 && (
            <p role="status">
              {t('noResults')} {strict && t('axCoverLoose')}
            </p>
          )}
          {results?.map((item) => (
            <button key={item.image} type="button" disabled={busy} onClick={() => request(item)}>
              <img loading="lazy" src={url(item.image)} alt="" />
              <span>
                {item.title} · {item.year || ''}
                <small>{item.systems.join(' · ')}</small>
                {item.regions?.length ? (
                  <small>
                    {t('gxRegion')} · {item.regions.join(', ')}
                  </small>
                ) : null}
                <CoverWarnings flags={item.flags || []} />
              </span>
            </button>
          ))}
        </div>
      )}
    </>
  )
}
