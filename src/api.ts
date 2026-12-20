import type { Account, Game } from './library'

export type Session = {
  signedIn: boolean
  steamDirect?: boolean
  coverSearch?: boolean
  account: string
  release: string
  handle?: string
  csrf?: string
  version?: number
}
let proof = ''
export class Fault extends Error {
  constructor(public status: number) {
    super('HTTP ' + status)
  }
}
export async function api<T = void>(
  path: string,
  body?: unknown,
  method = body === undefined ? 'GET' : 'POST',
): Promise<T> {
  const response = await fetch(path, {
    method,
    credentials: 'same-origin',
    cache: 'no-store',
    signal: AbortSignal.timeout(25000),
    headers:
      method === 'GET'
        ? {}
        : { 'Content-Type': body instanceof Blob ? body.type : 'application/json', 'X-Kai-Session': proof },
    body: body === undefined ? undefined : body instanceof Blob ? body : JSON.stringify(body),
  })
  if (!response.ok) throw new Fault(response.status)
  if (response.status === 204) return undefined as T
  return response.json()
}
export async function session() {
  const s = await api<Session>('/api/v1/session')
  proof = s.csrf || ''
  return s
}
export const library = () => api<Account>('/api/v1/library')
export const loginURL = () => {
  const u = new URL(location.href)
  for (const k of ['authError', 'state', 'code', 'iss', 'client', 'consent', 'error'])
    u.searchParams.delete(k)
  return '/auth/start?next=' + encodeURIComponent('/' + u.search)
}
type Changes = Partial<
  Pick<Account, 'pins' | 'lists' | 'bio' | 'alias' | 'visibleBadges' | 'wish' | 'focus'>
> & {
  version: number
  games: Game[]
}
export async function save(before: Account, next: Account) {
  const delta: Changes = { version: before.version, games: [] }
  const different = (a: unknown, b: unknown) => JSON.stringify(a) !== JSON.stringify(b)
  for (const key of ['pins', 'lists', 'bio', 'alias', 'visibleBadges', 'wish', 'focus'] as const) {
    if (different(before[key], next[key])) Object.assign(delta, { [key]: next[key] })
  }
  for (const [i, g] of next.games.entries()) {
    if (different(g, before.games[i])) delta.games.push(g)
  }
  if (!delta.games.length && Object.keys(delta).length === 2) return next
  const { games, version, visibleBadges, rewards, milestones } = await api<
    Pick<Account, 'version' | 'games' | 'visibleBadges' | 'rewards' | 'milestones'>
  >('/api/v1/changes', delta)
  for (const g of games) {
    const i = next.games.findIndex((x) => x.id === g.id)
    if (i >= 0) next.games[i] = g
  }
  return { ...next, version, visibleBadges, rewards, milestones }
}
