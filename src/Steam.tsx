import { useEffect, useRef, useState } from 'react'
import { FileUp, Gamepad2, LockKeyhole, Search } from 'lucide-react'
import { Modal, useApp } from './context'
import { api, Fault } from './api'
import { FileDelegate } from './AssistAccess'
import { norm } from './library'
import { type Item, parseFile } from './steamFiles'
type Row = Item & {
  wikidata?: string
  target: number
  match: 'new' | 'same' | 'choose' | 'link' | 'minutes'
  choices?: { id: number; name: string }[]
}
type Plan = { id: string; preview: { rows: Row[]; repeated: number } }
type Selection = Map<number, number>
const defaults = (rows: Row[]) =>
  new Map(rows.filter((r) => r.match !== 'same' && r.match !== 'choose').map((r) => [r.appid, r.target]))
export function Steam() {
  const { t, reload, acc, close, toast, num, session } = useApp()
  const [steamId, idChange] = useState('')
  const [preview, setPlan] = useState<Plan>()
  const [choices, choose] = useState<Selection>(new Map())
  const [busy, block] = useState(false),
    [message, warn] = useState(''),
    [q, query] = useState(''),
    [max, show] = useState(40)
  const [drag, hover] = useState(false)
  const live = useRef(true),
    key = useRef('')
  function discard() {
    if (!key.current) return
    const id = key.current
    key.current = ''
    void api('/api/v1/steam/' + id, undefined, 'DELETE').catch(() => {})
  }
  useEffect(
    () => () => {
      live.current = false
      discard()
    },
    [],
  )
  async function open(files: File[], direct = false) {
    if (busy || (!files.length && !direct)) return
    block(true)
    warn('')
    try {
      const games: Item[] = []
      if (files.length > 20000 || files.reduce((n, f) => n + f.size, 0) > 40 * 1024 * 1024)
        throw Error('steamSize')
      for (const file of files) {
        if (!live.current) return
        if (file.size > 24 * 1024 * 1024) throw Error('steamSize')
        games.push(...parseFile(file.name, await file.text()))
        if (games.length > 20000) throw Error('steamSize')
      }
      if (!live.current) return
      const plan = await api<Plan>('/api/v1/steam/preview', {
        version: acc.version,
        ...(direct ? { steamId } : { games }),
      })
      key.current = plan.id
      if (!live.current) {
        discard()
        return
      }
      setPlan(plan)
      choose(defaults(plan.preview.rows))
      query('')
      show(40)
    } catch (e) {
      if (direct && e instanceof Fault && e.status !== 409)
        warn(e.status === 404 ? 'steamPrivate' : e.status === 400 ? 'steamIncomplete' : 'connectionIssue')
      else if (e instanceof Fault && e.status === 409) {
        await reload().catch(() => {})
        warn('steamConflict')
      } else
        warn(
          e instanceof Error &&
            ['steamPrivate', 'steamIncomplete', 'steamBad', 'steamSize'].includes(e.message)
            ? e.message
            : 'steamBad',
        )
    } finally {
      block(false)
    }
  }
  async function apply() {
    if (!preview || busy || !choices.size) return
    block(true)
    warn('')
    try {
      const result = await api<{ added: number; matched: number; updated: number }>('/api/v1/steam/apply', {
        id: preview.id,
        selected: Array.from(choices, ([appid, target]) => ({ appid, target })),
      })
      key.current = ''
      await reload(true)
      close()
      toast(t('steamSaved', num(result.added), num(result.matched), num(result.updated)))
    } catch (e) {
      if (e instanceof Fault && [404, 409].includes(e.status)) {
        discard()
        setPlan(undefined)
        warn('steamConflict')
        await reload().catch(() => {})
      } else warn('unsaved')
    } finally {
      block(false)
    }
  }
  const rows = preview?.preview.rows || []
  const visible = rows.filter((r) => norm(r.name + ' ' + r.appid).includes(norm(q)))
  const options = rows.filter((r) => r.match !== 'same')
  const conflicts = Array.from(choices.values()).filter(Boolean)
  const blocked = new Set(conflicts).size !== conflicts.length
  const toggle = (id: number, target?: number) =>
    choose((v) => {
      const x = new Map(v)
      if (target === undefined) x.delete(id)
      else x.set(id, target)
      return x
    })
  return (
    <Modal
      heading={t('steam')}
      sub={t('localImport')}
      wide={!!preview}
      footer={
        preview ? (
          <>
            <button
              disabled={busy}
              className="btn"
              onClick={() => {
                discard()
                warn('')
                setPlan(undefined)
              }}
            >
              {t('back')}
            </button>
            {options.length ? (
              <button className="btn primary" disabled={busy || blocked || !choices.size} onClick={apply}>
                {t(busy ? 'loading' : 'importSelected', num(choices.size))}
              </button>
            ) : (
              <button className="btn primary" onClick={close}>
                {t('ready')}
              </button>
            )}
          </>
        ) : undefined
      }
    >
      <div className="steam-title">
        <div className="steam-symbol">
          <Gamepad2 />
        </div>
        <div>
          <strong>{preview ? 'Steam · ' + num(rows.length) : t('steamTitle')}</strong>
          <p>{t(preview ? 'steamPrompt' : 'steamIntro')}</p>
        </div>
      </div>
      {message && (
        <p className="notice red" role="alert">
          {t(message)}
        </p>
      )}
      {!preview ? (
        <>
          {session.steamDirect && (
            <form
              className="form"
              onSubmit={(e) => {
                e.preventDefault()
                void open([], true)
              }}
            >
              <p className="muted mini">{t('steamDirectHint')}</p>
              <label>
                SteamID64
                <input
                  inputMode="numeric"
                  pattern="[0-9]{17}"
                  value={steamId}
                  maxLength={17}
                  onChange={(e) => idChange(e.target.value.trim())}
                />
              </label>
              <button className="btn" disabled={busy || !/^\d{17}$/.test(steamId)}>
                {t('steamDirectPreview')}
              </button>
            </form>
          )}
          <label
            className={'file-input' + (drag ? ' hovering' : '')}
            onDragOver={(e) => {
              e.preventDefault()
              hover(true)
            }}
            onDragLeave={() => hover(false)}
            onDrop={(e) => {
              e.preventDefault()
              hover(false)
              open(Array.from(e.dataTransfer.files))
            }}
          >
            <FileUp />
            <strong>{t(busy ? 'loading' : 'chooseFiles')}</strong>
            <span>appmanifest_*.acf · GetOwnedGames.json</span>
            <input
              type="file"
              multiple
              accept=".json,.acf"
              disabled={busy}
              aria-label={t('chooseFiles')}
              onChange={(e) => {
                const files = Array.from(e.currentTarget.files || [])
                e.currentTarget.value = ''
                open(files)
              }}
            />
          </label>
          <details className="explain">
            <summary>{t('whereSteam')}</summary>
            <p>{t('steamFolders')}</p>
            <code>steamapps/appmanifest_*.acf</code>
            <p>{t('steamJson')}</p>
          </details>
          <div className="notice">
            <LockKeyhole />
            {t('steamPrivacy')}
          </div>
        </>
      ) : (
        <>
          <FileDelegate
            kind="steam"
            id={preview.id}
            disabled={busy}
            assigned={() => {
              key.current = ''
              close()
            }}
          />
          <div className="apart">
            <div className="mini muted">
              {t(
                'steamCounts',
                rows.filter((r) => r.match === 'new').length,
                rows.filter((r) => r.match === 'link' || r.match === 'choose').length,
                rows.filter((r) => r.match === 'minutes').length,
                rows.length - options.length + preview.preview.repeated,
              )}
            </div>
            {options.length > 0 && (
              <button className="quiet" onClick={() => choose(choices.size ? new Map() : defaults(rows))}>
                {t(choices.size ? 'selectNone' : 'selectAuto')}
              </button>
            )}
          </div>
          {!options.length && <p>{t('upToDate')}</p>}
          {rows.length > 10 && (
            <label className="compose">
              <Search />
              <input
                placeholder={t('search')}
                aria-label={t('search')}
                value={q}
                onChange={(e) => {
                  query(e.target.value)
                  show(40)
                }}
              />
            </label>
          )}
          {blocked && <p className="red">{t('steamTargetConflict')}</p>}
          <div className="import-rows">
            {visible.slice(0, max).map((r) => (
              <div className="import-row" key={r.appid}>
                <label className="tick">
                  <input
                    type="checkbox"
                    checked={choices.has(r.appid)}
                    disabled={r.match === 'same'}
                    onChange={(e) => toggle(r.appid, e.target.checked ? r.target : undefined)}
                  />
                  <span>
                    <b>{r.name}</b>
                    <small>
                      AppID {r.appid}
                      {r.wikidata && r.match === 'new' ? ' · Wikidata' : ''}
                      {r.playtime_forever !== undefined
                        ? ' · ' + num(r.playtime_forever / 60) + ' ' + t('hoursShort')
                        : ''}
                    </small>
                  </span>
                </label>
                {r.choices ? (
                  <select
                    aria-label={t('matchSteam') + ' · ' + r.name}
                    value={choices.get(r.appid) ?? -1}
                    onChange={(e) =>
                      toggle(r.appid, e.target.value === '-1' ? undefined : Number(e.target.value))
                    }
                  >
                    <option value="-1">{t('skipSteam')}</option>
                    {r.choices.map((g) => (
                      <option key={g.id} value={g.id}>
                        {t('matchSteam')} · {g.name} #{g.id}
                      </option>
                    ))}
                    <option value="0">{t('newGame')}</option>
                  </select>
                ) : (
                  <span className="tag">
                    {t(
                      r.match === 'new' ? 'newGame' : r.match === 'minutes' ? 'steamMinutes' : 'duplicate',
                    )}
                  </span>
                )}
              </div>
            ))}
          </div>
          {visible.length > max && (
            <button className="quiet" onClick={() => show(max + 40)}>
              {t('moreGames')}
            </button>
          )}
        </>
      )}
    </Modal>
  )
}
