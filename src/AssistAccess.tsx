import { useEffect, useRef, useState } from 'react'
import { ArrowRight, ChevronDown, FileCheck2, ShieldCheck } from 'lucide-react'
import { api, Fault } from './api'
import { useApp } from './context'
import type { Assignment, Connection, ExtraAccess, Network } from './mcp'
import { translations } from './words'
import type { T } from './context'

export function activityLabel(t: T, event: string) {
  if (Object.hasOwn(translations, 'ev_' + event)) return t('ev_' + event)
  const [verb, subject] = event.split('_')
  return [
    Object.hasOwn(translations, 'ev_' + verb) ? t('ev_' + verb) : t('activity'),
    Object.hasOwn(translations, 'axKind_' + subject) ? t('axKind_' + subject) : '',
  ]
    .filter(Boolean)
    .join(' · ')
}

export function ExtraGrants({
  client,
  initial,
  available,
  refresh,
  pending,
}: {
  client: Connection
  initial: ExtraAccess
  available: boolean
  refresh: () => void
  pending: number
}) {
  const { t, toast } = useApp()
  const [grants, set] = useState(initial)
  const [busy, wait] = useState(false)
  const ref = useRef<HTMLDetailsElement>(null)
  useEffect(() => {
    if (new URL(location.href).searchParams.get('connection') === client.id && ref.current) {
      ref.current.open = true
      ref.current.querySelector('summary')?.focus()
      ref.current.scrollIntoView({ block: 'nearest' })
    }
  }, [client.id])
  const keys = ['copies', 'notes', 'money', 'listings', 'igdb'] as const
  const count = keys.filter((k) => initial[k]).length
  const permissionsChanged = keys.some((k) => initial[k] !== grants[k])
  const dirty = permissionsChanged || !!grants.direct !== !!initial.direct
  const enabling = grants.direct && !initial.direct
  async function save() {
    wait(true)
    try {
      await api('/api/v1/connections/' + encodeURIComponent(client.id) + '/access', {
        ...grants,
        expected: initial,
        confirmDirect: !!enabling,
      })
      refresh()
      toast(t('saved'))
    } catch (e) {
      if (e instanceof Fault && e.status === 409) {
        refresh()
        toast(t('axAccessChanged'))
      } else toast(t('error'))
    } finally {
      wait(false)
    }
  }
  return (
    <details className="ax-extra" ref={ref}>
      <summary>
        <ShieldCheck />
        {t('axAccess')}
        <small>{initial.direct ? t('axDirectOn') : count + ' / 5'}</small>
        <ChevronDown />
      </summary>
      <p>{t('axAccessHelp')}</p>
      {keys.map((k) => (
        <label className="ax-grant" key={k}>
          <input
            type="checkbox"
            checked={grants[k]}
            disabled={busy || (k === 'igdb' && !available && !initial[k])}
            onChange={(e) => set({ ...grants, [k]: e.target.checked })}
          />
          <span>
            <b>{t('axGrant_' + k)}</b>
            <small>{t(k === 'igdb' && !available ? 'axIGDBOff' : 'axExplain_' + k)}</small>
          </span>
        </label>
      ))}
      {client.scope.includes('library.write') && !client.local && (
        <label className="ax-grant ax-direct">
          <input
            type="checkbox"
            checked={!!grants.direct}
            disabled={busy}
            onChange={(e) => set({ ...grants, direct: e.target.checked })}
          />
          <span>
            <b>{t('axDirect')}</b>
            <small>{t('axDirectHelp', client.name)}</small>
          </span>
        </label>
      )}
      {enabling && (
        <p className="notice" role="status">
          {t('axDirectRisk')}
        </p>
      )}
      {permissionsChanged && pending > 0 && <p className="notice">{t('axGrantPending')}</p>}
      <div className="actions">
        <button className="btn primary slim" disabled={!dirty || busy} onClick={save}>
          {t(enabling ? 'axDirectEnable' : 'save')}
        </button>
        {dirty && (
          <button className="quiet" disabled={busy} onClick={() => set(initial)}>
            {t('cancel')}
          </button>
        )}
      </div>
    </details>
  )
}

export function FileDelegate({
  kind,
  id,
  prepare,
  assigned,
  disabled,
}: {
  kind: 'steam' | 'restore'
  id: string
  prepare?: () => Promise<void>
  assigned: () => void
  disabled: boolean
}) {
  const { t, toast } = useApp()
  const [clients, show] = useState<Connection[]>()
  const [selected, choose] = useState('')
  const [busy, wait] = useState(false)
  const [error, fail] = useState('')
  const live = useRef(true)
  useEffect(() => {
    live.current = true
    return () => {
      live.current = false
    }
  }, [])
  async function load() {
    if (clients || busy) return
    wait(true)
    try {
      const r = await api<Network>('/api/v1/connections?review=4')
      const options = r.connections.filter((c) => !c.local && c.scope.includes('library.write'))
      show(options)
      if (options.length === 1) choose(options[0].id)
    } catch {
      fail(t('connectionIssue'))
    } finally {
      wait(false)
    }
  }
  async function attach() {
    if (busy || disabled || !selected) return
    fail('')
    wait(true)
    try {
      await prepare?.()
      if (!live.current) return
      await api('/api/v1/connections/' + encodeURIComponent(selected) + '/files', { kind, id })
      if (!live.current) return
      assigned()
      toast(t('axAssigned'))
    } catch (e) {
      fail(t(e instanceof Fault && [404, 409].includes(e.status) ? 'axExpired' : 'connectionIssue'))
    } finally {
      wait(false)
    }
  }
  return (
    <details
      className="ax-delegate"
      onToggle={(e) => {
        if (e.currentTarget.open) void load()
      }}
    >
      <summary>
        <FileCheck2 />
        {t('axDelegate')}
        <ChevronDown />
      </summary>
      <p>{t(kind === 'steam' ? 'axFileSteam' : 'axFileRestore')}</p>
      {clients?.length === 0 ? (
        <p className="notice">{t('axNoClients')}</p>
      ) : (
        clients && (
          <div className="ax-picker">
            <select
              value={selected}
              onChange={(e) => choose(e.target.value)}
              aria-label={t('clients')}
              disabled={busy || disabled}
            >
              <option value="">{t('axPick')}</option>
              {clients.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name} · {c.kind === 'oauth' ? 'OAuth' : t('token')} · {c.id.slice(-5)}
                </option>
              ))}
            </select>
            <button className="btn slim" onClick={attach} disabled={!selected || busy || disabled}>
              {t('axAssign')}
              <ArrowRight />
            </button>
          </div>
        )
      )}
      {busy && <p role="status">{t('loading')}</p>}
      {error && <p role="alert">{error}</p>}
    </details>
  )
}

export function FileGrant({ file, refresh }: { file: Assignment; refresh: () => void }) {
  const { t, toast } = useApp()
  const [busy, wait] = useState(false)
  async function revoke() {
    wait(true)
    try {
      await api(
        '/api/v1/connections/' +
          encodeURIComponent(file.connection) +
          '/files/' +
          encodeURIComponent(file.id),
        undefined,
        'DELETE',
      )
      refresh()
      toast(t('revoked'))
    } catch (e) {
      if (e instanceof Fault && e.status === 409) {
        refresh()
        toast(t('axAccessChanged'))
      } else toast(t('error'))
    } finally {
      wait(false)
    }
  }
  return (
    <div className="ax-assigned">
      <FileCheck2 />
      <div className="grow">
        <b>{file.name}</b>
        <small>{t(file.kind === 'steam' ? 'axSteamFile' : 'axRestoreFile')}</small>
      </div>
      <button type="button" disabled={busy} className="quiet" onClick={revoke}>
        {t('revoke')}
      </button>
    </div>
  )
}
