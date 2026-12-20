import { useEffect, useMemo, useRef, useState } from 'react'
import { ArrowRight, Files, PencilLine, ImagePlus, GitMerge, Download, ArrowDownToLine } from 'lucide-react'
import { api, Fault } from './api'
import { type Copy, type Game, type System, hardware, owned, norm, copyMatch } from './library'
import { Modal, Choice, SearchInput, useApp, matchGame, money } from './context'
import { PlatformPicker } from './PlatformPicker'
import { MiniGame } from './Game'
import { privateImage } from './images'
import { ArchiveDialog } from './ArchiveDialog'
import { HistoryPanel } from './History'

export function InventoryTools() {
  const { open, t, acc } = useApp()
  const prior = acc.games.some((g) => g.copies.some((c) => !c.added && c.kind === 'physical'))
  return (
    <>
      <div className="inventory-tools">
        <button className="quiet" onClick={() => open({ type: 'bulk' })}>
          <PencilLine />
          {t('bulkEdit')}
        </button>
        {prior && (
          <button className="quiet" onClick={() => open({ type: 'bulk', tab: 'past' })}>
            {t('reviewPast')}
          </button>
        )}
        <button className="quiet" onClick={() => open({ type: 'merge' })}>
          <GitMerge />
          {t('combineGames')}
        </button>
        <HistoryPanel />
      </div>
    </>
  )
}
export function InventoryDialogs() {
  const { overlay, t, open } = useApp()
  if (overlay?.type === 'archive') return <ArchiveDialog />
  if (overlay?.type === 'bulk') return <Bulk />
  if (overlay?.type === 'merge') return <Combine />
  if (overlay?.type === 'covers') return <Folder />
  if (overlay?.type === 'files')
    return (
      <Modal heading={t('fileMenu')}>
        <div className="file-list">
          <button className="btn" disabled={!overlay.csv} onClick={overlay.csv}>
            <Download />
            {t('export')}
          </button>
          <button className="btn" onClick={() => open({ type: 'steam' })}>
            <ArrowDownToLine />
            {t('steam')}
          </button>
          <button className="btn" onClick={() => open({ type: 'covers' })}>
            <ImagePlus />
            {t('coverFolder')}
          </button>
          <button className="btn" onClick={() => open({ type: 'archive' })}>
            <Files />
            {t('archiveTitle')}
          </button>
        </div>
      </Modal>
    )
  return null
}
type Slot = { g: Game; c: Copy; key: string }
function Bulk() {
  const { acc, toast, t, lang, reload, close, overlay } = useApp()
  const [q, search] = useState('')
  const [scope, setScope] = useState(overlay?.tab || 'all')
  const [sys, choose] = useState<System | 'all'>('all')
  const [amount, show] = useState(40)
  const [picked, pick] = useState(new Set<string>())
  const [patch, setPatch] = useState<Partial<Copy>>({})
  const [mode, setMode] = useState('select')
  const [busy, block] = useState(false)
  const [error, warn] = useState('')
  const [version] = useState(acc.version)
  const items = useMemo(
    () => acc.games.flatMap((g) => g.copies.map((c) => ({ key: g.id + '/' + c.id, g, c }))),
    [acc],
  )
  const rows = items.filter(
    ({ g, c }) =>
      (sys === 'all' || sys === c.sys) &&
      matchGame(g, q, acc) &&
      (scope === 'all' ||
        (scope === 'past' && !c.added && c.kind === 'physical') ||
        (scope === 'incomplete' && (!c.date || (c.kind === 'physical' && !c.condition)))),
  )
  const selected = items.filter((row) => picked.has(row.key))
  const physical = selected.every(({ c }) => c.kind === 'physical')
  const steam = selected.some(({ c, g }) => c.id === g.steam?.copyId)
  const attrs = Object.keys(patch) as (keyof Copy)[]
  const changes = selected.filter(({ c }) => attrs.some((k) => (c[k] ?? '') !== (patch[k] ?? '')))
  const labels = {
    date: 'date',
    price: 'priceEUR',
    condition: 'condition',
    sys: 'platform',
    region: 'itemRegion',
    store: 'shop',
    edition: 'edition',
    boxLanguage: 'itemLanguage',
    medium: 'itemMedium',
  } as const
  function describe(k: keyof Copy, c: Partial<Copy>) {
    const v = c[k]
    if (v === '' || v === undefined) return t('unspecified')
    if (k === 'condition') return t(String(v))
    if (k === 'sys') return hardware(v as System).name
    if (k === 'medium') return t('item_' + v)
    return k === 'price' ? money(v, lang) : String(v)
  }
  function edit(k: keyof Copy, v: string) {
    setPatch({ ...patch, [k]: v })
  }
  function field(k: keyof typeof labels) {
    const id = labels[k]
    const enabled = k in patch
    return (
      <div key={k} className="bulk-field">
        <label>
          <input
            type="checkbox"
            checked={enabled}
            onChange={() => {
              const next = { ...patch }
              if (enabled) delete next[k]
              else if (k === 'sys') next.sys = selected[0].c.sys
              else next[k] = ''
              setPatch(next)
            }}
          />
          {t(id)}
        </label>
        {enabled &&
          (k === 'sys' ? (
            <PlatformPicker value={patch.sys} onPick={(id) => edit(k, id)} />
          ) : k === 'condition' || k === 'medium' ? (
            <select aria-label={t(id)} value={patch[k]} onChange={(e) => edit(k, e.target.value)}>
              <option value="">{t('unspecified')}</option>
              {(k === 'condition'
                ? ['new', 'mint', 'good', 'wear']
                : ['disc', 'cartridge', 'keyCard', 'code', 'other']
              ).map((v) => (
                <option value={v} key={v}>
                  {t(k === 'medium' ? 'item_' + v : v)}
                </option>
              ))}
            </select>
          ) : (
            <input
              aria-label={t(id)}
              placeholder={t('clearValue')}
              value={patch[k] || ''}
              maxLength={k === 'region' ? 40 : k === 'boxLanguage' ? 60 : k === 'store' ? 80 : 100}
              type={k === 'date' ? 'date' : k === 'price' ? 'number' : 'text'}
              min={k === 'date' ? '1950-01-01' : 0}
              max={k === 'date' ? '2099-12-31' : 999999}
              step={k === 'price' ? '0.01' : undefined}
              onChange={(e) => edit(k, e.target.value)}
            />
          ))}
      </div>
    )
  }
  const modified = new Map<number, Game>()
  for (const { g, c } of changes) {
    const g2 = modified.get(g.id) || structuredClone(g)
    Object.assign(
      g2.copies.find((copy) => copy.id === c.id)!,
      patch,
    )
    modified.set(g.id, g2)
  }
  function risk(row: Slot) {
    const { c, g } = row
    if (!(patch.sys || 'store' in patch || 'edition' in patch)) return false
    if (patch.sys && !g.platforms.includes(patch.sys) && (g.verified || g.wikidata)) return true
    if (
      c.sys === (patch.sys || c.sys) &&
      c.store === (patch.store ?? c.store) &&
      c.edition === (patch.edition ?? c.edition)
    )
      return false
    return ['possibleCopy', 'identicalCopy'].includes(copyMatch(modified.get(g.id)!, { ...c, ...patch }))
  }
  const blocked = changes.some(risk)
  async function submit() {
    if (!changes.length || busy || blocked || version !== acc.version) return
    block(true)
    warn('')
    try {
      await api('/api/v1/changes', { version, remember: true, games: [...modified.values()] })
      await reload(true)
      close()
      toast(t('saved'))
    } catch (e) {
      warn(t(e instanceof Fault && e.status === 409 ? 'conflict' : 'checkMatch'))
      await reload().catch(() => {})
    } finally {
      block(false)
    }
  }
  return (
    <Modal
      heading={t(mode === 'preview' ? 'preview' : 'bulkEdit')}
      sub={t('bulkSelected', picked.size)}
      footer={
        <>
          {mode !== 'select' && (
            <button
              className="btn"
              disabled={busy}
              onClick={() => {
                warn('')
                if (mode === 'fields') setPatch({})
                setMode(mode === 'fields' ? 'select' : 'fields')
              }}
            >
              {t('back')}
            </button>
          )}
          {mode === 'select' ? (
            <button className="btn primary" disabled={!picked.size} onClick={() => setMode('fields')}>
              {t('next')} <ArrowRight />
            </button>
          ) : mode === 'fields' ? (
            <button className="btn primary" type="submit" form="bulkFields" disabled={!changes.length}>
              {t('preview')} · {changes.length}
            </button>
          ) : (
            <button
              className="btn primary"
              disabled={!changes.length || busy || blocked || version !== acc.version}
              onClick={submit}
            >
              {t('apply')} · {changes.length}
            </button>
          )}
        </>
      }
    >
      {version !== acc.version && (
        <p role="alert" className="notice">
          {t('conflict')}
        </p>
      )}
      {error && <p role="alert">{error}</p>}
      {mode === 'select' ? (
        <div className="form">
          <Choice
            label={t('filters')}
            options={[
              ['all', t('all')],
              ['past', t('reviewPast')],
              ['incomplete', t('missingData')],
            ]}
            value={scope}
            onChange={setScope}
          />
          {scope === 'past' && <p className="notice">{t('reviewPastHint')}</p>}
          <SearchInput v={q} change={search} />
          <PlatformPicker value={sys} onClear={() => choose('all')} onPick={choose} />
          <div className="between">
            <button
              type="button"
              className="quiet"
              onClick={() => pick(new Set(rows.slice(0, 100).map((r) => r.key)))}
            >
              {t('chooseFirst', Math.min(100, rows.length))}
            </button>
            <button type="button" className="quiet" onClick={() => pick(new Set())}>
              {t('clearSelection')}
            </button>
          </div>
          <div className="bulk-list">
            {rows.slice(0, amount).map(({ g, c, key }) => (
              <label key={key}>
                <input
                  type="checkbox"
                  disabled={!picked.has(key) && picked.size >= 100}
                  checked={picked.has(key)}
                  onChange={() => {
                    const next = new Set(picked)
                    if (!next.delete(key)) next.add(key)
                    pick(next)
                  }}
                />
                <MiniGame
                  g={g}
                  sub={[
                    hardware(c.sys).short,
                    c.edition || t(c.kind),
                    c.date || '—',
                    c.condition && c.kind === 'physical' ? t(c.condition) : '—',
                  ].join(' · ')}
                />
              </label>
            ))}
            {amount < rows.length && (
              <button className="btn" onClick={() => show(amount + 60)}>
                {t('moreCopies')}
              </button>
            )}
            {!rows.length && t('noResults')}
          </div>
        </div>
      ) : mode === 'fields' ? (
        <form
          id="bulkFields"
          className="form"
          onSubmit={(e) => {
            e.preventDefault()
            setMode('preview')
          }}
        >
          <p className="notice">{t('bulkNote')}</p>
          {field('date')}
          {physical && field('condition')}
          {field('price')}
          {field('region')}
          {field('edition')}
          {!steam && field('store')}
          {physical && field('boxLanguage')}
          {physical && field('medium')}
          {!steam && field('sys')}
        </form>
      ) : (
        <div className="change-list">
          {blocked && (
            <p role="alert" className="notice">
              {t('bulkBlocked')}
            </p>
          )}
          {changes.map((row) => (
            <div key={row.key}>
              <strong>
                {row.g.name} · {hardware(row.c.sys).short}
              </strong>
              {risk(row) && <p>{t('needsReview')}</p>}
              {attrs
                .filter((k) => describe(k, row.c) !== describe(k, patch))
                .map((k) => (
                  <p key={k}>
                    {t(labels[k as keyof typeof labels])} · {describe(k, row.c)} → {describe(k, patch)}
                  </p>
                ))}
            </div>
          ))}
        </div>
      )}
    </Modal>
  )
}

type MergeInfo = { game: Game; progress: boolean; duplicate: boolean }
function Combine() {
  const { t, acc, close, reload, toast } = useApp()
  const [q, search] = useState('')
  const [from, source] = useState<Game>()
  const [to, target] = useState<Game>()
  const [preview, show] = useState<MergeInfo>()
  const [progress, choose] = useState<number>()
  const [same, retain] = useState(false)
  const [message, warn] = useState('')
  const [busy, block] = useState(false)
  const [version] = useState(acc.version)
  const list = owned(acc)
    .filter((g) => (from || !g.verified) && g.id !== from?.id && matchGame(g, q, acc))
    .slice(0, 40)
  async function combine(g: Game, commit = false) {
    if (!from || busy || version !== acc.version) return
    block(true)
    warn('')
    try {
      const info = await api<MergeInfo>('/api/v1/games/merge', {
        version,
        from: from.id,
        to: g.id,
        progress,
        confirmSame: same,
        preview: !commit,
      })
      if (commit) {
        await reload()
        close()
        toast(t('saved'))
      } else {
        show(info)
        target(g)
      }
    } catch {
      warn(t('mergeConflict'))
    } finally {
      block(false)
    }
  }
  return (
    <Modal
      heading={t('combineGames')}
      sub={t('combineIntro')}
      footer={
        <>
          {from && (
            <button
              className="btn"
              onClick={() => {
                if (preview) {
                  show(undefined)
                  target(undefined)
                } else source(undefined)
                choose(undefined)
                retain(false)
                warn('')
                search('')
              }}
            >
              {t('back')}
            </button>
          )}
          {preview && to && (
            <button
              className="btn primary"
              disabled={
                busy ||
                (preview.progress && !progress) ||
                (preview.duplicate && !same) ||
                version !== acc.version
              }
              onClick={() => combine(to, true)}
            >
              {t('combineGames')}
            </button>
          )}
        </>
      }
    >
      <div className="form">
        {message && (
          <p role="alert" className="notice">
            {message}
          </p>
        )}
        {version !== acc.version && <p role="alert">{t('conflict')}</p>}
        {from && <MiniGame g={from} sub={t('mergeFrom')} />}
        {preview && from && to ? (
          <>
            <MiniGame g={to} sub={t('mergeTo')} />
            <div className="change-list">
              {preview.game.copies.map((c) => (
                <div key={c.id}>
                  {hardware(c.sys).name} · {t(c.kind)} · {c.edition || t('standard')}
                </div>
              ))}
            </div>
            <p>{t('combineSummary')}</p>
            {preview.progress && (
              <fieldset className="merge-choice">
                <legend>{t('pickProgress')}</legend>
                {[from, to].map((g) => (
                  <label key={g.id}>
                    <input
                      type="radio"
                      name="progress"
                      checked={progress === g.id}
                      onChange={() => choose(g.id)}
                    />
                    {g.name} · {t(g.state)} · {g.hrs} h · {g.rating}/10
                  </label>
                ))}
              </fieldset>
            )}
            {preview.duplicate && (
              <label className="notice">
                <input type="checkbox" checked={same} onChange={() => retain(!same)} /> {t('confirmSame')}
              </label>
            )}
          </>
        ) : (
          <>
            <b>{t(from ? 'mergeTo' : 'mergeFrom')}</b>
            <SearchInput v={q} change={search} />
            <div className="pick-list">
              {list.map((g) => (
                <button
                  key={g.id}
                  disabled={busy}
                  onClick={() => {
                    if (!from) {
                      source(g)
                      search('')
                    } else void combine(g)
                  }}
                >
                  <MiniGame g={g} sub={g.copies.map((c) => hardware(c.sys).short).join(' · ')} />
                  <ArrowRight />
                </button>
              ))}
              {!list.length && <p>{t('noResults')}</p>}
            </div>
          </>
        )}
      </div>
    </Modal>
  )
}

type Match = { file: File; g: Game; url: string }
function Folder() {
  const { t, acc, reload, close, toast, lang } = useApp()
  const [rows, set] = useState<Match[]>([])
  const [picked, pick] = useState(new Set<number>())
  const [busy, block] = useState(false)
  const [done, progress] = useState(0)
  const [misses, missing] = useState(0)
  const [err, fail] = useState('')
  const urls = useRef<string[]>([])
  useEffect(
    () => () => {
      for (const url of urls.current) URL.revokeObjectURL(url)
    },
    [],
  )
  function match(files: File[]) {
    const games = owned(acc)
    const candidates = new Map<string, Game[]>()
    for (const g of games) {
      if (g.cover) continue
      for (const key of new Set([
        norm(g.name),
        ...g.copies.map((c) =>
          norm(g.name + ' ' + hardware(c.sys).name + ' ' + c.edition + ' ' + (c.region || '')),
        ),
        ...(g.steam ? ['steam:' + g.steam.appid] : []),
      ])) {
        if (!key) continue
        candidates.set(key, [...(candidates.get(key) || []), g])
      }
    }
    const chosen = new Map<number, Match>()
    const ambiguous = new Set<number>()
    for (const u of urls.current) URL.revokeObjectURL(u)
    urls.current = []
    for (const file of files.slice(0, 2048)) {
      if (!['image/jpeg', 'image/png', 'image/webp'].includes(file.type) || file.size > 15000000) continue
      const name = file.name.replace(/\.[^.]+$/, '')
      const steam = name.match(/^(\d+)(?:_library_600x900(?:_2x)?|p)?$/i)?.[1]
      const result =
        steam && candidates.has('steam:' + steam)
          ? candidates.get('steam:' + steam)
          : candidates.get(norm(name))
      if (result?.length !== 1) continue
      const g = result[0]
      if (chosen.has(g.id)) {
        ambiguous.add(g.id)
        continue
      }
      const url = URL.createObjectURL(file)
      urls.current.push(url)
      chosen.set(g.id, { g, file, url })
    }
    for (const id of ambiguous) chosen.delete(id)
    set([...chosen.values()].sort((a, b) => a.g.name.localeCompare(b.g.name, lang)))
    pick(new Set(chosen.keys()))
    missing(files.length - chosen.size)
    progress(0)
    fail('')
  }
  async function submit() {
    if (!picked.size || busy) return
    block(true)
    fail('')
    const chosen = rows.filter((r) => picked.has(r.g.id))
    let version = acc.version
    let n = 0
    try {
      for (let i = 0; i < chosen.length; i += 3) {
        const games = []
        for (const match of chosen.slice(i, i + 3))
          games.push({ ...match.g, cover: await privateImage(match.file, true) })
        const out = await api<{ version: number }>('/api/v1/changes', { version, games })
        version = out.version
        n += games.length
        progress(n)
      }
      await reload()
      close()
      toast(t('saved'))
    } catch (e) {
      fail(t(e instanceof Fault && e.status === 507 ? 'storageLimit' : 'coverRetry', n))
      set([])
      pick(new Set())
      await reload().catch(() => {})
    } finally {
      block(false)
    }
  }
  return (
    <Modal
      heading={t('coverFolder')}
      sub={t('coverPrivate')}
      back
      footer={
        <button className="btn primary" disabled={busy || picked.size === 0} onClick={submit}>
          {busy ? done + ' / ' + picked.size : t('apply') + ' · ' + picked.size}
        </button>
      }
    >
      <div className="form">
        <p>{t('coverMatch')}</p>
        <label className="upload">
          <ImagePlus />
          {t('chooseFiles')}
          <input
            type="file"
            multiple
            accept="image/jpeg,image/png,image/webp"
            disabled={busy}
            onChange={(e) => {
              match(Array.from(e.currentTarget.files || []))
              e.target.value = ''
            }}
          />
        </label>
        {misses > 0 && <p className="notice">{t('coverMiss', misses)}</p>}
        {err && <p role="alert">{err}</p>}
        <div className="bulk-list">
          {rows.map(({ g, file, url }) => (
            <label key={g.id}>
              <input
                type="checkbox"
                disabled={busy}
                checked={picked.has(g.id)}
                onChange={() => {
                  const next = new Set(picked)
                  if (!next.delete(g.id)) next.add(g.id)
                  pick(next)
                }}
              />
              <img loading="lazy" src={url} alt="" />
              <span>
                <strong>{g.name}</strong>
                <small>
                  {file.name} ·{' '}
                  {g.copies
                    .map((c) => [hardware(c.sys).short, c.edition, c.region].filter(Boolean).join(' · '))
                    .join(', ')}
                </small>
              </span>
            </label>
          ))}
        </div>
      </div>
    </Modal>
  )
}
