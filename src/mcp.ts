import { Fault } from './api'
import type { System } from './library'
export type Grant = { connection_id: string; access_token: string; scope: string; expires_in: number }
export type Action = {
  batch?: string
  position?: string
  unsure?: boolean
  purchaseDate?: string
  priceEUR?: string
  region?: string
  boxLanguage?: string
  barcode?: string
  medium?: string
  access?: string
  seal?: string
  box?: string
  manual?: string
  op: string
  allowDuplicate?: boolean
  wikidata?: string
  condition?: string
  steam?: { appid: number; name: string; target: number; playtime_forever?: number }[]
  ids?: number[]
  shareRef?: string
  gameId?: number
  title?: string
  system?: System
  kind?: 'physical' | 'digital'
  copyId?: string
  store?: string
  edition?: string
  hours?: number
  rating?: number
  state?: string
  enabled?: boolean
  listId?: string
}
export type Connection = {
  findings?: boolean
  id: string
  name: string
  kind: 'token' | 'oauth'
  scope: string
  local: boolean
  created: number
  used: number
  until: number
}
export type Proposal = {
  proof?: string
  connection?: string
  source?: { name: string; year: number; wikidata: string }
  id: string
  name: string
  action: Action
  expires: number
  stale: boolean
}
export type HistoryItem = {
  id: string
  kind: 'batch' | 'move' | 'correction' | 'merge' | 'revision' | 'copy' | 'covers' | 'metadata'
  at: number
  count: number
  decisions?: number
}
export type ExtraAccess = Record<'copies' | 'notes' | 'money' | 'listings' | 'igdb', boolean> & {
  direct?: boolean
}
export type Assignment = { id: string; name: string; connection: string; kind: string; expires: number }
export type AssistTask = Assignment & { operation: string }
export type Network = {
  tasks?: AssistTask[]
  access?: Record<string, ExtraAccess>
  files?: Assignment[]
  igdb?: boolean
  drafts?: Proposal[]
  history?: HistoryItem[]
  connections: Connection[]
  proposals: Proposal[]
  events: { event: string; at: number; name: string }[]
}
export type Answer = {
  games?: { id: number; title: string }[]
  missing?: { id: number; title: string }[]
  total?: number
  owned?: number
  system?: System
  physical?: boolean
  id?: string
  status?: string
}
export const endpoint = location.origin + '/mcp'
const redirect = location.origin + '/?page=dots&client=local'
const client = 'local-catalogue'
const proofKey = 'kc-proof'
const encode = (v: Uint8Array) =>
  btoa(String.fromCharCode(...v))
    .replaceAll('+', '-')
    .replaceAll('/', '_')
    .replace(/=+$/, '')
const random = () => encode(crypto.getRandomValues(new Uint8Array(32)))
export async function connect() {
  const verifier = random(),
    state = random()
  const challenge = encode(
    new Uint8Array(await crypto.subtle.digest('SHA-256', new TextEncoder().encode(verifier))),
  )
  const params = new URLSearchParams({
    resource: endpoint,
    response_type: 'code',
    client_id: client,
    scope: 'library.read library.write',
    redirect_uri: redirect,
    state,
    code_challenge: challenge,
    code_challenge_method: 'S256',
  })
  sessionStorage.setItem(proofKey, JSON.stringify({ verifier, state, expires: Date.now() + 600000 }))
  location.assign('/oauth/authorize?' + params)
}
export function redirectAfterAuth() {
  const params = new URLSearchParams(location.search)
  const authorization = params.get('authorization')
  if (!authorization) return false
  location.replace('/oauth/authorize?' + new URLSearchParams(authorization))
  return true
}
// Only the short-lived PKCE verifier crosses the authorization redirect.
// The local client's access token never goes to web storage or a URL.
let active: Grant | undefined
export function forget() {
  active = undefined
}
export function connected() {
  return active
}
export async function exchange() {
  const p = new URLSearchParams(location.search)
  if (p.get('client') !== 'local') return active
  const cleanup = new URL(location.href)
  for (const k of ['client', 'code', 'state', 'iss', 'error']) cleanup.searchParams.delete(k)
  history.replaceState(null, '', cleanup)
  const proof = JSON.parse(sessionStorage.getItem(proofKey) || '{}')
  sessionStorage.removeItem(proofKey)
  if (
    !proof.verifier ||
    p.get('iss') !== location.origin ||
    p.get('state') !== proof.state ||
    proof.expires < Date.now()
  )
    throw new Fault(400)
  if (p.get('error')) return
  const code = p.get('code')
  if (!code) throw new Fault(400)
  const result = await fetch('/oauth/token', {
    method: 'POST',
    credentials: 'omit',
    body: new URLSearchParams({
      grant_type: 'authorization_code',
      client_id: client,
      redirect_uri: redirect,
      code,
      resource: endpoint,
      code_verifier: proof.verifier,
    }),
  })
  if (!result.ok) throw new Fault(result.status)
  active = await result.json()
  return active
}
async function request(token: string, method: string, params: unknown) {
  const data = method.startsWith('notifications/') ? {} : { id: random() }
  const res = await fetch('/mcp', {
    method: 'POST',
    credentials: 'omit',
    cache: 'no-store',
    headers: {
      Authorization: 'Bearer ' + token,
      'Content-Type': 'application/json',
      Accept: 'application/json, text/event-stream',
      'MCP-Protocol-Version': '2025-11-25',
    },
    body: JSON.stringify({ jsonrpc: '2.0', ...data, method, params }),
    signal: AbortSignal.timeout(14000),
  })
  if (!res.ok) throw new Fault(res.status)
  if (res.status === 202 || res.status === 204) return
  const out = await res.json()
  if (out.error || out.result?.isError) throw new Fault(422)
  return out.result
}
export async function probe(token: string) {
  await request(token, 'initialize', {
    protocolVersion: '2025-11-25',
    capabilities: {},
    clientInfo: { name: 'Local library', version: '0.1' },
  })
  await request(token, 'notifications/initialized', {})
  const list = await request(token, 'tools/list', {})
  return (list.tools as { name: string }[]).map((t) => t.name)
}
export async function invoke<T>(token: string, name: string, params: Record<string, unknown>) {
  const result = await request(token, 'tools/call', { name, arguments: params })
  if (!result?.structuredContent) throw new Fault(422)
  return result.structuredContent as T
}
