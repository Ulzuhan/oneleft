import { Component, useEffect, useRef, useState, type ReactNode, type FormEvent } from 'react'
import {
  ArrowRight,
  Check,
  ChevronRight,
  Copy as CopyIcon,
  KeyRound,
  Link2,
  LockKeyhole,
  MessageSquare,
  PlugZap,
  RefreshCw,
  Send,
  ShieldCheck,
  Unplug,
} from 'lucide-react'
import { Field, Modal, PageTop, clipboard, useApp, locale, Choice } from './context'
import { DotMark } from './Art'
import { OneLeftMark } from './Brand'
import { SimpleHeader } from './Shell'
import { snapshotTitle } from './Social'
import { Steam } from './Steam'
import { type System, hardware, isSystem, systems, cardById, sets, has } from './library'
import { api, Fault } from './api'
import { translations } from './words'
import {
  connect,
  connected,
  endpoint,
  exchange,
  forget,
  invoke,
  probe,
  type Grant,
  type Action,
  type Proposal,
  type Network,
  type Answer,
  type Connection,
} from './mcp'

import { ReviewBatches, Revise, Drafts, attributes } from './Review'
import { ExtraGrants, FileGrant, activityLabel } from './AssistAccess'
import { TaskInbox } from './AssistReview'
import { HistoryPanel } from './History'
const events = 'library-connections'
function refresh() {
  window.dispatchEvent(new Event(events))
}
function useNetwork() {
  const [data, load] = useState<Network>({ connections: [], proposals: [], events: [] })
  const [issue, warn] = useState(false)
  const [ready, setReady] = useState(false)
  const settled = useRef(new Set<string>())
  function dismiss(id: string) {
    settled.current.add(id)
    load((prev) => ({
      ...prev,
      tasks: prev.tasks?.filter((p) => p.id !== id),
      proposals: prev.proposals.filter((p) => p.id !== id),
    }))
  }
  useEffect(() => {
    let live = true,
      last = 0,
      waiting = false
    async function update() {
      if (document.hidden) return
      const request = ++last,
        client = connected()
      waiting = true
      try {
        const network = await api<Network>('/api/v1/connections?review=4')
        if (live && request === last) {
          if (
            client &&
            client === connected() &&
            !network.connections.some((c) => c.id === client.connection_id)
          )
            forget()
          const valid = network.proposals.filter((p) => typeof p?.id === 'string' && p.id.length > 0)
          load({
            ...network,
            tasks: network.tasks?.filter((p) => !settled.current.has(p.id)),
            proposals: valid.filter((p) => !settled.current.has(p.id)),
          })
          setReady(true)
          warn(valid.length !== network.proposals.length)
        }
      } catch {
        if (live && request === last) warn(true)
      } finally {
        if (request === last) waiting = false
      }
    }
    update()
    // Slow responses must still get a chance to render. Manual refreshes
    // and new decisions can always supersede the last read.
    const timer = setInterval(() => {
      if (!waiting) void update()
    }, 6500)
    document.addEventListener('visibilitychange', update)
    window.addEventListener(events, update)
    window.addEventListener('online', update)
    return () => {
      live = false
      clearInterval(timer)
      window.removeEventListener(events, update)
      window.removeEventListener('online', update)
      document.removeEventListener('visibilitychange', update)
    }
  }, [])
  return { data, issue, dismiss, ready }
}
function Permissions({
  write,
  onChange,
  canWrite = true,
}: {
  write: boolean
  onChange: (v: boolean) => void
  canWrite?: boolean
}) {
  const { t } = useApp()
  return (
    <div className="permissions">
      {(canWrite ? ['read', 'write'] : ['read']).map((k) => (
        <label key={k}>
          <input
            name="scope"
            type="radio"
            checked={write === (k === 'write')}
            onChange={() => onChange(k === 'write')}
          />
          <span>
            <strong>{t(k)}</strong>
            <small>{t(k + 'Info')}</small>
          </span>
        </label>
      ))}
    </div>
  )
}
type Client = { local: boolean; name: string; redirect: string; scope: string }
export function Consent({ id }: { id: string }) {
  const { t, acc } = useApp()
  const [client, show] = useState<Client>(),
    [write, set] = useState(false),
    [error, warn] = useState(false),
    [busy, block] = useState(false)
  const path = '/api/v1/consent/' + encodeURIComponent(id)
  useEffect(() => {
    api<Client>(path)
      .then(show)
      .catch(() => warn(true))
  }, [path])
  async function decide(approve: boolean) {
    if (!client || busy) return
    block(true)
    try {
      const next = await api<{ redirect: string }>(path, { approve, write })
      const received = new URL(next.redirect),
        expected = new URL(client.redirect)
      if (received.origin !== expected.origin || received.pathname !== expected.pathname) throw Error()
      location.replace(received)
    } catch {
      warn(true)
      block(false)
    }
  }
  return (
    <>
      <SimpleHeader />
      <main className="bounds consent-root">
        <section className="panel consent">
          <div className="auth">
            <div className="tile">
              <OneLeftMark label="OneLeft" />
            </div>
            <Link2 />
            <div className="tile">
              {client?.name === 'ChatGPT' || client?.local ? <DotMark /> : <PlugZap />}
            </div>
          </div>
          {error ? (
            <>
              <p role="alert">{t('authFailed')}</p>
              <a className="btn" href="/?page=dots">
                {t('back')}
              </a>
            </>
          ) : !client ? (
            <p>{t('loading')}</p>
          ) : (
            <>
              <span className="eyebrow">{acc.alias} · OAuth 2.1</span>
              <h1>{client.local ? t('allowLocal') : t('allowAccess', client.name)}</h1>
              <p className="muted">{t(client.local ? 'localGrant' : 'externalGrant')}</p>
              <Permissions write={write} onChange={set} canWrite={client.scope.includes('library.write')} />
              <div className="notice">
                <ShieldCheck />
                {t('gxAccess')}
              </div>
              <div>
                <small>{t('callback')}</small>
                <code className="callback">{client.redirect}</code>
              </div>
              <div className="actions end">
                <button disabled={busy} className="btn" onClick={() => decide(false)}>
                  {t('cancel')}
                </button>
                <button className="btn primary" disabled={busy} onClick={() => decide(true)}>
                  {t('authorize')}
                  <ArrowRight />
                </button>
              </div>
            </>
          )}
        </section>
      </main>
    </>
  )
}
function KeyForm() {
  const { t, toast, back } = useApp()
  const [write, set] = useState(false),
    [name, label] = useState(''),
    [days, duration] = useState(7),
    [busy, block] = useState(false),
    [token, created] = useState(''),
    [result, report] = useState('')
  async function submit(e: FormEvent) {
    e.preventDefault()
    if (busy || !name.trim()) return
    block(true)
    try {
      const saved = await api<{ token: string }>('/api/v1/connections', { name: name.trim(), days, write })
      created(saved.token)
      refresh()
    } catch {
      toast(t('error'))
    } finally {
      block(false)
    }
  }
  async function check() {
    block(true)
    try {
      await probe(token)
      const info = await invoke<{ games: number }>(token, 'library_summary', {})
      report(t('probeOk', info.games))
    } catch {
      report(t('denied'))
    } finally {
      block(false)
    }
  }
  return (
    <Modal heading={t('token')} sub="API · MCP" back>
      {token ? (
        <>
          <div className="notice">
            <LockKeyhole />
            {t('shownOnce')}
          </div>
          <input aria-label={t('token')} readOnly value={token} onFocus={(e) => e.currentTarget.select()} />
          <div className="actions">
            <button className="btn primary" onClick={() => clipboard(token, toast, t)}>
              <CopyIcon />
              {t('copyToken')}
            </button>
            <button className="btn" onClick={check} disabled={busy}>
              {t('testToken')}
            </button>
          </div>
          {result && <p role="status">{result}</p>}
          <button className="quiet" onClick={back}>
            {t('ready')}
            <ChevronRight />
          </button>
        </>
      ) : (
        <form className="form" onSubmit={submit}>
          <p className="muted">{t('tokenHelp')}</p>
          <div className="fields">
            <Field label={t('clientName')}>
              <input
                value={name}
                required
                maxLength={48}
                onChange={(e) => label(e.target.value)}
                placeholder="MCP · Desktop"
                autoComplete="off"
              />
            </Field>
            <Field label={t('validFor')}>
              <select value={days} onChange={(e) => duration(Number(e.target.value))}>
                {[1, 7, 30, 90].map((n) => (
                  <option key={n} value={n}>
                    {n === 1 ? '24 h' : t('nDays', n)}
                  </option>
                ))}
              </select>
            </Field>
          </div>
          <Permissions write={write} onChange={set} />
          <div className="notice">
            <ShieldCheck />
            {t('gxAccess')}
          </div>
          <button className="btn primary" disabled={!name.trim() || busy}>
            <KeyRound />
            {t('genToken')}
          </button>
        </form>
      )}
    </Modal>
  )
}
async function remove(id: string) {
  await api('/api/v1/connections/' + encodeURIComponent(id), undefined, 'DELETE')
  if (connected()?.connection_id === id) forget()
  refresh()
}
function ConnectionRow({ item, data }: { item: Connection; data: Network }) {
  const initial = data.access?.[item.id]
  const { t, toast, lang } = useApp()
  const [prompt, ask] = useState(false)
  const [pending, wait] = useState(false)
  async function grant(allow: boolean) {
    wait(true)
    try {
      await api('/api/v1/connections/' + encodeURIComponent(item.id) + '/findings', { allow })
      refresh()
      toast(t('saved'))
    } catch {
      toast(t('error'))
    } finally {
      wait(false)
    }
  }
  const fmt = (ts: number) =>
    new Date(ts * 1000).toLocaleString(locale(lang), { dateStyle: 'short', timeStyle: 'short' })
  async function revoke() {
    try {
      await remove(item.id)
      toast(t('revoked'))
    } catch {
      toast(t('error'))
    }
  }
  return (
    <section className="connection-entry">
      <div className="grow">
        <strong>{item.local ? t('mcpTester') : item.name}</strong>
        <small>
          {item.kind === 'token' ? t('token') : 'OAuth'} ·{' '}
          {t(initial?.direct ? 'axDirectOn' : item.scope.includes('library.write') ? 'write' : 'read')}
        </small>
        <small>{t('expiresAt', fmt(item.until))}</small>
        <small>{item.used ? t('usedAt', fmt(item.used)) : t('unused')}</small>
        {initial && !item.local && (
          <ExtraGrants
            key={JSON.stringify(initial)}
            initial={initial}
            client={item}
            available={!!data.igdb}
            refresh={refresh}
            pending={
              [...(data.tasks || []), ...(data.files || [])].filter((v) => v.connection === item.id).length
            }
          />
        )}
        {item.scope.includes('library.write') && !item.local && (
          <>
            <label className="gx-check gx-perm">
              <input
                type="checkbox"
                disabled={pending}
                checked={!!item.findings}
                onChange={(e) => grant(e.target.checked)}
              />
              {t('gxGrant')}
            </label>
            <small>{t('gxGrantHint')}</small>
          </>
        )}
      </div>
      {prompt ? (
        <div className="actions">
          <button className="btn slim" onClick={() => ask(false)}>
            {t('cancel')}
          </button>
          <button className="btn slim danger" onClick={revoke}>
            {t('revoke')}
          </button>
        </div>
      ) : (
        <button className="quiet red" onClick={() => ask(true)}>
          <Unplug />
          {t('revoke')}
        </button>
      )}
    </section>
  )
}
function API() {
  const { t, open, toast, lang } = useApp()
  const { data, issue } = useNetwork()
  const [tab, switchTab] = useState('clients')
  return (
    <Modal heading={t('api')} sub="MCP · OAuth · REST">
      <Choice
        label={t('api')}
        value={tab}
        onChange={switchTab}
        options={[
          ['clients', t('clients')],
          ['api', 'API'],
          ['activity', t('activity')],
        ]}
      />
      {issue && <div role="alert">{t('connectionIssue')}</div>}
      {tab === 'clients' ? (
        <>
          <button className="btn primary" onClick={() => open({ type: 'auth' })}>
            <KeyRound />
            {t('genToken')}
          </button>
          {data.connections.length ? (
            data.connections.map((c) => <ConnectionRow key={c.id} item={c} data={data} />)
          ) : (
            <p className="muted">{t('noClients')}</p>
          )}
          <div className="notice">
            <ShieldCheck />
            {t('revokeHint')}
          </div>
        </>
      ) : tab === 'api' ? (
        <>
          <Field label="MCP · Streamable HTTP">
            <div className="compose">
              <input readOnly value={endpoint} onFocus={(e) => e.target.select()} />
              <button
                className="btn"
                aria-label={t('copyLink')}
                onClick={() => clipboard(endpoint, toast, t)}
              >
                <CopyIcon />
              </button>
            </div>
          </Field>
          <p className="muted">{t('localMCP')}</p>
          <details className="explain">
            <summary>{t('gxClients')}</summary>
            <p>{t('gxClientsHelp')}</p>
            <pre>{'mcp_servers:\n  oneleft:\n    url: "' + endpoint + '"\n    auth: oauth'}</pre>
            <a
              className="quiet"
              href="https://github.com/Ulzuhan/oneleft/blob/main/docs/MCP.md"
              target="_blank"
              rel="noreferrer"
            >
              {t('gxDocs')}
              <ArrowRight />
            </a>
          </details>
          <details className="explain">
            <summary>OAuth · PKCE S256</summary>
            <p>{t('oauthInfo')}</p>
            <code>{location.origin}/.well-known/oauth-authorization-server</code>
          </details>
          <details className="explain" open>
            <summary>REST · JSON</summary>
            <p>{t('restInfo')}</p>
            <pre>
              {'POST ' +
                location.origin +
                '/api/v1/tools/console_challenge\\nAuthorization: Bearer <token>\\nContent-Type: application/json\\n\\n{"system":"sw","physical":true}'.replaceAll(
                  '\\n',
                  '\n',
                )}
            </pre>
          </details>
        </>
      ) : data.events.length ? (
        data.events.map((ev, i) => (
          <div className="connection-entry" key={i}>
            <div>
              <b>{ev.name}</b>
              <small>{new Date(ev.at * 1000).toLocaleString(locale(lang))}</small>
            </div>
            <span className="tag">{activityLabel(t, ev.event)}</span>
          </div>
        ))
      ) : (
        <p className="muted">{t('noActivity')}</p>
      )}
    </Modal>
  )
}
export function ConnectDialogs() {
  const { overlay } = useApp()
  if (overlay?.type === 'steam') return <Steam />
  if (overlay?.type === 'api') return <API />
  if (overlay?.type === 'auth') return <KeyForm />
  return null
}
// A bad entry from an older or newer client must not take down the whole queue.
function readable(a: Action | null | undefined) {
  if (!a || typeof a.op !== 'string' || !Object.hasOwn(translations, 'action_' + a.op)) return false
  if (a.system !== undefined && !isSystem(a.system)) return false
  if (
    a.op === 'add_copy' &&
    (!a.system || (a.kind !== 'digital' && a.kind !== 'physical') || !(a.gameId || a.wikidata || a.title))
  )
    return false
  if (a.op === 'share_titles' && (!a.system || !a.ids?.length)) return false
  if (a.ids !== undefined && (!Array.isArray(a.ids) || !a.ids.every(Number.isInteger))) return false
  if (a.op === 'import_steam' && !a.steam?.length) return false
  return (
    a.steam === undefined ||
    (Array.isArray(a.steam) &&
      a.steam.every((row) => Number.isInteger(row?.appid) && typeof row?.name === 'string'))
  )
}

class ReviewBoundary extends Component<
  { children: ReactNode; fallback: ReactNode; attempt: number },
  { failed: boolean }
> {
  state = { failed: false }
  static getDerivedStateFromError() {
    return { failed: true }
  }
  componentDidUpdate(previous: Readonly<typeof this.props>) {
    // Retrying a failed card should not remount its neighbours during a write.
    if (this.state.failed && this.props.attempt !== previous.attempt) this.setState({ failed: false })
  }
  render() {
    return this.state.failed ? this.props.fallback : this.props.children
  }
}
type Decision = 'approved' | 'rejected' | 'pending' | 'stale'
function RequestCard({ item, complete }: { item: Proposal; complete: (v: Decision) => void }) {
  const { acc, t, toast, lang } = useApp()
  const sending = useRef(false)
  const [confirmed, confirm] = useState(false)

  const [busy, block] = useState(false)
  const a = item.action,
    g = cardById(acc, a.gameId || -1)
  // A related approval may have just created the game. Do not offer an
  // approval without a title while the updated library is still arriving.
  if (!item.stale && ((a.gameId && !g) || (a.wikidata && !item.source?.name)))
    return <p role="alert">{t('queueFailure')}</p>
  const copy = g?.copies.find((c) => c.id === a.copyId)
  const sys = a.system || copy?.sys,
    kind = a.kind || copy?.kind
  const list = acc.lists.find((l) => l.id === a.listId)
  const shared = acc.links.find((s) => s.ref === a.shareRef)
  const blocking = item.stale || (a.op === 'revoke_share' && !shared)
  const sensitive = ['remove_copy', 'revoke_share'].includes(a.op)
  const summary = [
    a.title || g?.name || item.source?.name,
    item.source?.year || g?.year || '',
    a.op === 'add_copy' ? '' : item.source?.wikidata,
    list?.label,
    shared && (shared.label || snapshotTitle({ kind: shared.scope, label: shared.label }, t)),
    shared && t(shared.audience),
    shared && new Date(shared.created * 1000).toLocaleString(locale(lang)),
    a.op === 'share_titles' && acc.alias,
    sys ? hardware(sys).name : '',
    kind ? t(kind) : '',
    a.edition || copy?.edition,
    a.store || copy?.store,
    ...attributes(a, t),
    a.state ? t(a.state) : '',
    a.hours !== undefined ? a.hours + ' ' + t('hoursShort') : '',
    a.rating !== undefined ? a.rating + '/10' : '',
    a.enabled !== undefined ? t(a.enabled ? 'enabledOn' : 'enabledOff') : '',
  ].filter(Boolean)
  async function decide(approve: boolean) {
    if (sending.current || (approve && (blocking || (a.allowDuplicate && !confirmed)))) return
    sending.current = true
    block(true)
    const url = '/api/v1/proposals/' + encodeURIComponent(item.id)
    try {
      await api(url, {
        approve,
        proof: item.proof,
        ...(approve && a.allowDuplicate ? { confirmDuplicate: confirmed } : {}),
      })
      complete(approve ? 'approved' : 'rejected')
    } catch {
      // A dropped response can follow a successful commit. Re-read its receipt,
      // including decisions made in another tab. Never retry a write blindly.
      try {
        const { status } = await api<{ status: Decision }>(url)
        if (status === 'approved' || status === 'rejected') complete(status)
        else toast(t(status === 'stale' ? 'oldProposal' : 'checkDecision'))
      } catch (error) {
        toast(t(error instanceof Fault && error.status === 404 ? 'goneDecision' : 'checkDecision'))
      }
    } finally {
      sending.current = false
      block(false)
      refresh()
    }
  }
  return (
    <div
      tabIndex={-1}
      className={'response review-action' + (blocking ? ' outdated' : '')}
      aria-busy={busy}
    >
      <div className="eyebrow">
        <ShieldCheck />
        <span translate="no">{item.name}</span> ·{' '}
        <span>{t(blocking || a.unsure ? 'needsReview' : 'pendingApproval')}</span>
      </div>
      <strong translate="no">
        {a.op === 'add_copy' && summary.length > 0 ? summary.shift() : t('action_' + a.op)}
      </strong>
      {summary.length > 0 && <p translate="no">{summary.join(' · ')}</p>}
      {a.op === 'add_copy' && item.proof && <Revise item={item} refresh={refresh} />}
      {a.op === 'add_copy' && (item.source?.wikidata || g?.wikidata) && (
        <details>
          <summary>{t('reference')}</summary>
          <small className="muted">Wikidata · {item.source?.wikidata || g?.wikidata}</small>
        </details>
      )}
      {a.allowDuplicate && !blocking && (
        <div className="copy-warning">
          <b>{t('reviewCopy')}</b>
          <p>{t('existing')}</p>
          {g && (
            <ul className="compare-copies">
              {g.copies
                .filter((c) => c.sys === a.system && c.kind === a.kind)
                .map((c) => (
                  <li key={c.id}>
                    {[
                      hardware(c.sys).short,
                      t(c.kind),
                      c.edition || t('standard'),
                      c.region,
                      c.store,
                      c.medium ? t('item_' + c.medium) : '',
                      c.boxLanguage,
                      c.barcode,
                    ]
                      .filter(Boolean)
                      .join(' · ')}
                  </li>
                ))}
            </ul>
          )}
          <label>
            <input type="checkbox" checked={confirmed} onChange={(e) => confirm(e.target.checked)} />
            {t('intentionalCopy')}
          </label>
        </div>
      )}
      {a.ids && (
        <>
          <p>{t('confirmSelection')}</p>
          <ol className="proposal-list">
            {a.ids.map((id) => (
              <li key={id}>{cardById(acc, id)?.name}</li>
            ))}
          </ol>
        </>
      )}
      {a.steam && (
        <>
          <small>{t('steamReviewMcp')}</small>
          <ol className="proposal-list">
            {a.steam.map((row) => (
              <li key={row.appid}>
                <strong>{row.name}</strong> · {row.appid}
                {row.playtime_forever !== undefined ? ' · ' + row.playtime_forever + ' min' : ''}
                <small>
                  {row.target
                    ? '→ ' + (cardById(acc, row.target)?.name ?? '') + ' · #' + row.target
                    : t('newGame')}
                </small>
              </li>
            ))}
          </ol>
        </>
      )}
      {shared && (
        <small>
          {t('reference')} · {shared.ref}
        </small>
      )}
      {copy && (
        <small>
          {copy.id} · {copy.date} · {copy.price && copy.price + ' €'}
        </small>
      )}
      <div className="mini muted">
        {blocking
          ? t('oldProposal')
          : t(
              'expiresAt',
              new Date(item.expires * 1000).toLocaleTimeString(locale(lang), { timeStyle: 'short' }),
            )}
      </div>
      <div className="actions">
        {!blocking && (
          <button
            className={'btn ' + (sensitive ? 'danger' : 'primary')}
            disabled={busy || (a.allowDuplicate && !confirmed)}
            onClick={() => decide(true)}
          >
            <Check />
            <span>
              {busy
                ? t('savingDecision')
                : t(
                    a.allowDuplicate
                      ? 'another'
                      : a.op === 'add_copy'
                        ? 'action_add_copy'
                        : a.op === 'share_titles'
                          ? 'confirmLink'
                          : a.op === 'revoke_share'
                            ? 'action_revoke_share'
                            : 'applyChange',
                  )}
            </span>
          </button>
        )}
        <button className="btn" disabled={busy} onClick={() => decide(false)}>
          {t('reject')}
        </button>
      </div>
    </div>
  )
}
type Result = { label: string; tool: string; data: Answer }
export function Dots() {
  const { t, acc, open, toast, navigate } = useApp()
  const { data, issue, dismiss, ready } = useNetwork()
  const lastBatch = data.history?.find((h) => h.kind === 'batch')
  const allowPhotos = data.connections.some((c) => c.scope.includes('library.write') && !c.local)
  function focusPending() {
    requestAnimationFrame(() => {
      if (document.activeElement !== document.body || document.querySelector('dialog[open]')) return
      const next = document.querySelector<HTMLElement>('.photo-batch,.review-action,.dots-inbox')
      next?.focus({ preventScroll: true })
      next?.scrollIntoView({ block: 'nearest' })
    })
  }
  const { reload } = useApp()
  const [outOfSync, warnSync] = useState(false)
  const [attempt, retry] = useState(0)
  async function sync(announce = false) {
    try {
      await reload(announce)
      warnSync(false)
    } catch {
      warnSync(true)
    }
  }
  useEffect(() => {
    const online = () => {
      void sync()
    }
    window.addEventListener('online', online)
    return () => window.removeEventListener('online', online)
  }, [reload])
  function complete(item: Proposal, decision: Decision) {
    dismiss(item.id)
    focusPending()
    refresh()
    toast(t(decision === 'approved' ? 'approved' : 'cancelled'))
    if (decision === 'approved')
      void sync(true).then(() => {
        if (item.action.op === 'share_titles') open({ type: 'links' })
      })
  }
  const [grant, setGrant] = useState<Grant | undefined>(connected)
  const [working, block] = useState(false),
    [text, setText] = useState(''),
    [answer, show] = useState<Result>(),
    [failure, fail] = useState(false)
  const [sys, system] = useState<System>('sw')
  const writable = grant?.scope.includes('library.write')
  useEffect(() => {
    let live = true
    if (new URLSearchParams(location.search).get('client') === 'local') {
      block(true)
      exchange()
        .then(async (g) => {
          if (g) {
            await probe(g.access_token)
            if (live) setGrant(g)
          }
        })
        .catch(() => {
          if (live) fail(true)
          forget()
        })
        .finally(() => {
          if (live) block(false)
          refresh()
        })
    }
    return () => {
      live = false
    }
  }, [])
  useEffect(() => {
    if (grant && !connected()) {
      setGrant(undefined)
      show(undefined)
    }
  }, [data, grant])
  useEffect(() => {
    show(undefined)
  }, [acc.version])
  async function run(tool: string, args: Record<string, unknown>, label: string) {
    if (!grant || working) return
    block(true)
    fail(false)
    try {
      const output = await invoke<Answer>(grant.access_token, tool, args)
      if (tool === 'propose_change') {
        refresh()
      } else show({ label, tool, data: output })
    } catch (e) {
      if (e instanceof Fault && e.status === 401) {
        forget()
        setGrant(undefined)
        refresh()
        toast(t('denied'))
      } else fail(true)
    } finally {
      block(false)
    }
  }
  function missing(physical = false) {
    const label = t(physical ? 'missingPhysical' : 'missingTitles', hardware(sys).name)
    run('console_challenge', { system: sys, physical }, label)
  }
  function message(e: FormEvent) {
    e.preventDefault()
    if (!text.trim()) return
    run('library_search', { query: text.trim(), limit: 12 }, text)
    setText('')
  }
  function propose(a: Action) {
    run('propose_change', { ...a, requestId: crypto.randomUUID() }, '')
  }
  const rows = answer?.data.missing || answer?.data.games || []
  const pending = new Set(
    data.proposals.filter((p) => !p.stale && readable(p.action)).map((p) => p.action.gameId),
  )
  async function revoke() {
    if (!grant) return
    try {
      await remove(grant.connection_id)
      setGrant(undefined)
      show(undefined)
      toast(t('revoked'))
    } catch {
      toast(t('error'))
    }
  }
  return (
    <>
      <PageTop title={t('gxConnections')} sub={t('mcpSubtitle')}>
        <button className="btn" onClick={() => open({ type: 'api' })}>
          <PlugZap />
          {t('api')}
        </button>
      </PageTop>
      <div className="gx-flex gx-assist">
        <details className="gx-details">
          <summary>
            <PlugZap /> {t('gxClients')}
          </summary>
          <p>{t('gxClientsHelp')}</p>
          <div className="actions">
            <button className="quiet" onClick={() => clipboard(endpoint, toast, t)}>
              <CopyIcon />
              {endpoint}
            </button>
            <a
              className="quiet"
              href="https://github.com/Ulzuhan/oneleft/blob/main/docs/MCP.md"
              target="_blank"
              rel="noreferrer"
            >
              {t('gxDocs')}
              <ArrowRight />
            </a>
          </div>
        </details>
        <button className="btn slim" onClick={() => navigate({ page: 'gifts', list: 'offers' })}>
          {t('gxFindings')}
          <ArrowRight />
        </button>
      </div>
      <div className="connector-summary">
        {data.connections
          .filter((x) => !x.local)
          .map((c) => (
            <span key={c.id}>
              <i /> <strong translate="no">{c.name}</strong> ·{' '}
              {t(
                data.access?.[c.id]?.direct
                  ? 'axDirectOn'
                  : c.scope.includes('library.write')
                    ? 'write'
                    : 'read',
              )}
            </span>
          ))}
      </div>
      {data.files?.map((file) => (
        <FileGrant file={file} key={file.id} refresh={refresh} />
      ))}
      {ready && (
        <TaskInbox
          tasks={data.tasks || []}
          onDone={(id, changed) => {
            dismiss(id)
            refresh()
            if (changed) void sync(true)
          }}
        />
      )}
      {ready && !data.tasks?.length && !data.proposals.length && !issue && !outOfSync && (
        <section className="panel dots-inbox" tabIndex={-1} aria-labelledby="inbox-title">
          <div className="between">
            <h2 id="inbox-title">{t(allowPhotos ? 'queueEmpty' : 'noConnector')}</h2>
            <button className="btn slim" onClick={refresh} aria-label={t('refreshQueue')}>
              <RefreshCw />
            </button>
          </div>
          <p>{t(allowPhotos ? 'noQueue' : 'connectPrompt')}</p>
          {lastBatch && (
            <p className="last-tally">
              {t('lastImport', lastBatch.count, lastBatch.decisions || lastBatch.count)}
            </p>
          )}
          <details className="explain">
            <summary>{t('photoGuide')}</summary>
            <p>{t('photoGuideBody')}</p>
            <p className="mini muted">{t('shelfPrompt')}</p>
            <button className="btn" onClick={() => clipboard(t('shelfPrompt'), toast, t)}>
              <CopyIcon />
              {t('copyPrompt')}
            </button>
          </details>
        </section>
      )}
      {(data.proposals.length > 0 || outOfSync || issue) && (
        <section className="panel review-queue" aria-labelledby="queue-heading">
          <div className="between">
            <div>
              <h2 id="queue-heading">{t('queueTitle')}</h2>
              <small role="status">
                {data.proposals.length === 1 ? t('queueSingle') : t('queueLeft', data.proposals.length)}
              </small>
            </div>
            <button
              className="btn slim"
              aria-label={t('refreshQueue')}
              title={t('refreshQueue')}
              onClick={() => {
                retry((n) => n + 1)
                refresh()
                void sync()
              }}
            >
              <RefreshCw />
            </button>
          </div>
          {outOfSync && <p role="alert">{t('approvedSync')}</p>}
          {issue && <p role="alert">{t('connectionIssue')}</p>}
          <ReviewBatches
            rows={data.proposals}
            readable={readable}
            refresh={refresh}
            decided={(ids) => {
              ids.forEach(dismiss)
              focusPending()
              refresh()
              void sync(true)
            }}
            render={(item) => (
              <ReviewBoundary
                key={item.id + (item.proof || '')}
                attempt={attempt}
                fallback={<p role="alert">{t('queueFailure')}</p>}
              >
                {readable(item.action) ? (
                  <RequestCard item={item} complete={(decision) => complete(item, decision)} />
                ) : (
                  <p role="alert">{t('queueFailure')}</p>
                )}
              </ReviewBoundary>
            )}
          />
        </section>
      )}
      <Drafts rows={data.drafts || []} refresh={refresh} />
      <HistoryPanel rows={data.history} refresh={refresh} dots />
      <details
        className="shelf-details tools-panel"
        open={grant || new URLSearchParams(location.search).get('client') === 'local' ? true : undefined}
      >
        <summary>
          <PlugZap /> {t('clientLab')} <span aria-hidden="true">⌄</span>
        </summary>
        <div className="dot-layout">
          <section className="panel dot-aside">
            <div className="dot-icon">
              <DotMark />
            </div>
            <h2>{t('mcpTester')}</h2>
            <span className={'tag ' + (grant ? 'green' : '')}>{t(grant ? 'connected' : 'localOnly')}</span>
            <p>
              {t('dotIntro')}{' '}
              <a
                className="source"
                href="https://help.openai.com/en/articles/12584461-connecting-custom-mcp-servers-in-chatgpt"
                target="_blank"
                rel="noreferrer"
              >
                {t('availability')} ↗
              </a>
            </p>
            <hr />
            <div className="between">
              <span>OAuth</span>
              <b>{grant ? t(writable ? 'write' : 'read') : '—'}</b>
            </div>
            <button
              className={'btn ' + (!grant ? 'primary' : '')}
              disabled={working}
              onClick={() => connect().catch(() => fail(true))}
            >
              <ShieldCheck />
              {t(grant ? 'perms' : 'connectDot')}
            </button>
            {grant && (
              <button className="quiet red" onClick={revoke}>
                <Unplug />
                {t('revoke')}
              </button>
            )}
          </section>
          <section className="panel conversation">
            <h2 className="entry">
              <MessageSquare />
              {t('chat')}
            </h2>
            <p className="muted">{t(grant ? 'chatWelcome' : 'dotGuide')}</p>
            {failure && !issue && (
              <div className="notice red" role="alert">
                <RefreshCw />
                {t(issue ? 'connectionIssue' : 'probeFailed')}
              </div>
            )}
            <div className="mcp-query">
              <select
                aria-label={t('platform')}
                value={sys}
                onChange={(e) => {
                  system(e.target.value as System)
                  show(undefined)
                }}
              >
                {systems
                  .filter((s) => sets(acc, s.id).max)
                  .map((s) => (
                    <option key={s.id} value={s.id}>
                      {s.name}
                    </option>
                  ))}
              </select>
              <div className="prompt-examples">
                <button disabled={!grant || working} onClick={() => missing()}>
                  {t('missingQuery')}
                </button>
                <button disabled={!grant || working} onClick={() => missing(true)}>
                  {t('physicalQuery')}
                </button>
                <button
                  disabled={!grant || working}
                  onClick={() => run('library_search', { steam: true, limit: 10 }, t('steamTitle'))}
                >
                  {t('steamTitle')}
                </button>
              </div>
            </div>
            {!grant && !data.proposals.length && (
              <div className="response">
                <span className="eyebrow">
                  <DotMark /> MCP · {t('example')}
                </span>
                <strong>{t('missingTitles', hardware(sys).name)}</strong>
                <span className="muted mini">{t('testHelp')}</span>
              </div>
            )}
            {working && <p role="status">{t('loading')}</p>}
            {answer && (
              <>
                <div className="own-message">{answer.label}</div>
                <div className="response">
                  <span className="eyebrow">
                    <DotMark />
                    {answer.tool}
                  </span>
                  <p>
                    {answer.data.missing
                      ? t(
                          'challengeResult',
                          answer.data.owned!,
                          answer.data.total!,
                          hardware(answer.data.system!).name,
                        )
                      : t('shown', rows.length, answer.data.total || 0)}
                  </p>
                  {rows.length === 0 && (
                    <span className="muted">{t(answer.data.missing ? 'allDone' : 'noResults')}</span>
                  )}
                  <div className="request-rows">
                    {rows.map((item) => {
                      const g = cardById(acc, item.id)
                      if (!g) return null
                      const add = answer.tool === 'console_challenge'
                      return (
                        <div key={g.id} className="request-game">
                          <button className="grow" onClick={() => open({ type: 'detail', id: g.id })}>
                            <b>{item.title}</b>
                            <small>{has(g) ? t(g.state) : hardware(g.platforms[0]).short}</small>
                          </button>
                          {writable && !pending.has(g.id) && (
                            <button
                              className="quiet"
                              disabled={working}
                              onClick={() =>
                                propose(
                                  add
                                    ? {
                                        op: 'add_copy',
                                        system: answer.data.system,
                                        kind: g.physical ? 'physical' : 'digital',
                                        gameId: g.id,
                                      }
                                    : { op: 'favorite', gameId: g.id, enabled: !g.fav },
                                )
                              }
                            >
                              {t(
                                add
                                  ? g.physical
                                    ? 'proposePhysical'
                                    : 'proposeDigital'
                                  : g.fav
                                    ? 'unfavor'
                                    : 'favor',
                              )}
                              <ArrowRight />
                            </button>
                          )}
                        </div>
                      )
                    })}
                  </div>
                  {answer.data.system && (
                    <button
                      className="quiet"
                      onClick={() =>
                        navigate({
                          page: 'console',
                          system: answer.data.system,
                          filter: 'missing',
                          phys: answer.data.physical,
                        })
                      }
                    >
                      {t('exclusives')}
                      <ArrowRight />
                    </button>
                  )}
                  {!writable && rows.length > 0 && <p className="mini muted">{t('requestWrite')}</p>}
                </div>
              </>
            )}
            <form className="compose" onSubmit={message}>
              <input
                type="search"
                disabled={!grant || working}
                value={text}
                onChange={(e) => setText(e.target.value)}
                maxLength={120}
                placeholder={t('search')}
                aria-label={t('search')}
              />
              <button
                className="btn primary square"
                type="submit"
                disabled={!grant || working || !text.trim()}
                aria-label={t('send')}
              >
                <Send />
              </button>
            </form>
          </section>
        </div>
      </details>
    </>
  )
}
