import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { createRoot } from 'react-dom/client'
import { Check, CircleAlert, Trophy } from 'lucide-react'
import { emptyAccount, badges, unlocked, isSystem, type Account, type Badge, flip } from './library'
import {
  Ctx,
  translate,
  compact,
  badgeTitle,
  Modal,
  type Lang,
  type Theme,
  type Overlay,
  type Route,
  type Page,
} from './context'
import { useResolvedTheme, type Mode } from './suite/Embedded'
import { Guide, Header, SignIn, SimpleHeader } from './Shell'
import { OneLeftMark } from './Brand'
import { Library, Ledger, Consoles, Console, Awards } from './Browse'
import { MedalArt } from './Art'
import { InventoryDialogs } from './Inventory'
import { GameDialogs } from './Game'
import { Lists, SocialDialogs, Profile, Preview, Directory, Published } from './Social'
import { Dots, ConnectDialogs, Consent } from './Dots'
import { redirectAfterAuth } from './mcp'
import { Stats } from './Stats'
import { api, library, session, save, Fault, type Session } from './api'
import { Gifts } from './GiftDashboard'
import { PublicGifts } from './GiftPublic'
import './style.css'
import './connected.css'
import './assist.css'
import './collection.css'
import './gifts.css'
import './suite/nav.css'

const query = () => new URLSearchParams(location.search)
const initialLang = document.documentElement.lang as Lang
function setAppearance(lang: Lang, theme: Theme) {
  const doc = document.documentElement
  doc.lang = lang
  doc.dataset.theme = theme
  doc.style.colorScheme = theme
  document
    .querySelector('meta[name="theme-color"]')
    ?.setAttribute('content', theme === 'dark' ? '#0d1018' : '#ffffff')
  const t = translate(lang)
  document
    .querySelector('meta[name="description"]')
    ?.setAttribute(
      'content',
      'OneLeft · ' + t('libraryKind') + '. ' + t('personalLibrary') + ' ' + t('personalSecond'),
    )
}
const pages: Page[] = [
  'library',
  'systems',
  'console',
  'ledger',
  'stats',
  'awards',
  'lists',
  'profile',
  'dots',
  'guest',
  'directory',
  'gifts',
]
const fromUrl = (): Route => {
  const params = query(),
    p = params.get('page') as Page,
    s = params.get('system'),
    f = params.get('filter') || ''
  const page = pages.includes(p) ? p : 'library'
  const filters =
    page === 'console'
      ? ['all', 'missing', 'exclusives']
      : ['playing', 'pending', 'completed', 'favs', 'paused', 'dropped', 'mastered']
  return {
    page,
    system: isSystem(s) ? s : undefined,
    filter: filters.includes(f) ? f : undefined,
    phys: params.get('goal') === 'physical',
    list: params.get('list') || undefined,
  }
}
const updateUrl = (r: Route, replace = true, overlay?: Overlay) => {
  const u = new URL(location.href)
  if (u.searchParams.has('share') || u.searchParams.has('show')) {
    return
  }
  const p = u.searchParams
  ;['page', 'system', 'filter', 'goal', 'list', 'panel'].forEach((k) => p.delete(k))
  if (r.page !== 'library') p.set('page', r.page)
  if (r.system) p.set('system', r.system)
  if (overlay?.type === 'add' && overlay.sys) p.set('system', overlay.sys)
  if (overlay?.type !== 'add') p.delete('title')
  if (r.filter) p.set('filter', r.filter)
  if (r.phys) p.set('goal', 'physical')
  if (r.list) p.set('list', r.list)
  if (r.page !== 'dots') {
    p.delete('task')
    p.delete('connection')
  }
  if (overlay?.type !== 'api') p.delete('connection')
  if (overlay?.type === 'steam' || overlay?.type === 'add' || overlay?.type === 'archive')
    p.set('panel', overlay.type)
  if (u.href !== location.href) {
    if (replace) history.replaceState(null, '', u)
    else history.pushState(null, '', u)
  }
}
function panel(): Overlay[] {
  const p = query().get('panel')
  if (p === 'add')
    return [{ type: 'add', sys: fromUrl().system, scope: query().get('title')?.slice(0, 120) }]
  if (query().get('page') === 'dots' && query().has('connection')) return [{ type: 'api' }]
  return p === 'steam' || p === 'archive' ? [{ type: p }] : []
}
function App() {
  const share = query().get('share'),
    showcase = query().get('show')
  const [acc, account] = useState(emptyAccount)
  const [viewer, setViewer] = useState<Session>({ signedIn: false, account: '', release: '' })
  const [status, setStatus] = useState<'loading' | 'ready' | 'fail'>('loading')
  const [busy, setBusy] = useState(false)
  const saving = useRef(false)
  const consent = query().get('consent')
  const directoryOnly = useRef(!share && !showcase && !consent && fromUrl().page === 'directory').current
  const model = useRef(acc)
  const [lang, setLang] = useState(initialLang),
    [mode, setMode] = useState<Mode>((document.documentElement.dataset.mode || 'dark') as Mode)
  const theme = useResolvedTheme(mode)
  const t = translate(lang),
    num = (v: number) => compact(v, lang)
  const [route, setRoute] = useState(fromUrl),
    [stack, setStack] = useState<Overlay[]>(panel)
  const overlay = stack.at(-1) ?? null
  const [text, notice] = useState(''),
    [flash, celebrate] = useState<Badge[]>([])
  const timer = useRef(0)
  function toast(s: string) {
    notice(s)
    clearTimeout(timer.current)
    timer.current = window.setTimeout(() => notice(''), 2900)
  }

  function install(next: Account, announce = false) {
    const oldWins = new Set(
      badges(model.current)
        .filter(unlocked)
        .map((b) => b.key),
    )
    const newWins = badges(next).filter((b) => unlocked(b) && !oldWins.has(b.key))
    model.current = next
    account(next)
    if (announce && newWins.length) {
      celebrate(newWins)
      setStack([])
    }
    return !!newWins.length
  }
  async function reload(announce = false) {
    const next = await library()
    if (next.version >= model.current.version) install(next, announce)
  }
  async function mutate(fn: (draft: Account) => void, msg?: string) {
    if (saving.current || !viewer.signedIn) return false
    saving.current = true
    setBusy(true)
    try {
      const before = model.current
      const draft = structuredClone(before)
      fn(draft)
      const next = await save(before, draft)
      const won = install(next, true)
      if (!won && msg) toast(msg)
      return true
    } catch (e) {
      if (e instanceof Fault && e.status === 409) {
        close()
        try {
          await reload()
          toast(t('conflict'))
        } catch {
          toast(t('unsaved'))
        }
      } else if (e instanceof Fault && [401, 403].includes(e.status)) {
        location.reload()
      } else toast(t(e instanceof Fault && e.status === 507 ? 'storageLimit' : 'unsaved'))
      return false
    } finally {
      saving.current = false
      setBusy(false)
    }
  }
  function open(o: Overlay) {
    notice('')
    setStack((prev) => [...prev, o])
  }
  function close() {
    setStack([])
  }
  function back() {
    setStack((prev) => prev.slice(0, -1))
  }
  function navigate(r: Route, replace = false) {
    close()
    celebrate([])
    setRoute(r)
    updateUrl(r, replace)
    window.scrollTo(0, 0)
  }
  async function logout() {
    try {
      await api('/auth/logout', {})
      sessionStorage.removeItem('kc-proof')
      if (window.parent !== window)
        window.parent.postMessage({ kc: 'out', url: location.origin + '/' }, location.origin)
      else location.replace('/')
    } catch {
      toast(t('error'))
    }
  }
  useEffect(() => {
    let active = true
    ;(async () => {
      if (showcase || directoryOnly) {
        setStatus('ready')
        return
      }
      try {
        const s = await session()
        if (!active) return
        if (s.signedIn && redirectAfterAuth()) return
        const next = s.signedIn ? await library() : emptyAccount()
        if (!active) return
        install(next)
        setViewer(s)
        setStatus('ready')
      } catch {
        if (active) setStatus('fail')
      }
    })()
    return () => {
      active = false
    }
  }, [])
  useLayoutEffect(() => {
    document.documentElement.dataset.mode = mode
    setAppearance(lang, theme)
    document.title =
      (share || showcase
        ? t('sharedItems')
        : !viewer.signedIn
          ? t('libraryKind')
          : consent
            ? t('demoDot')
            : t(
                route.page === 'console'
                  ? 'systems'
                  : route.page === 'guest'
                    ? 'visitor'
                    : route.page === 'dots'
                      ? 'demoDot'
                      : route.page === 'directory'
                        ? 'dir'
                        : route.page,
              )) + ' · OneLeft'
    const u = new URL(location.href)
    u.searchParams.delete('kc_theme')
    u.searchParams.set('lang', lang)
    u.searchParams.set('theme', mode)
    history.replaceState(null, '', u)
    if (!share && !showcase) {
      try {
        if (location.origin === 'https://oneleft.kaicorplabs.com' && !consent) {
          for (const [name, value] of [
            ['lang', lang],
            ['theme', mode],
          ]) {
            document.cookie =
              'kc_ui_' +
              name +
              '=' +
              value +
              '; Path=/; Domain=kaicorplabs.com; Secure; SameSite=Lax; Max-Age=15552000'
          }
        }
        localStorage.setItem('kc-library-locale', lang)
        localStorage.setItem('kc-library-theme', mode)
      } catch {}
    }
  }, [lang, theme, mode, route.page, share, showcase, viewer.signedIn, consent])
  useEffect(() => {
    if (!consent && viewer.signedIn) updateUrl(route, true, overlay ?? undefined)
  }, [route, overlay, viewer, consent])
  useEffect(() => {
    const pop = () => {
      setRoute(fromUrl())
      setStack(panel())
      celebrate([])
      window.scrollTo(0, 0)
    }

    async function sync() {
      if (
        showcase ||
        directoryOnly ||
        saving.current ||
        status !== 'ready' ||
        document.visibilityState === 'hidden'
      )
        return
      try {
        const active = await api<Session>('/api/v1/session')
        if (active.csrf !== viewer.csrf) {
          location.reload()
          return
        }
        if (active.signedIn && !saving.current && !overlay && active.version !== model.current.version)
          await reload()
      } catch {
        /* Keep the current view on transient disconnections. */
      }
    }
    function restore(e: PageTransitionEvent) {
      if (e.persisted) location.reload()
    }
    window.addEventListener('pageshow', restore)
    window.addEventListener('popstate', pop)
    const recheck = viewer.signedIn ? window.setInterval(sync, 60000) : undefined
    window.addEventListener('focus', sync)
    document.addEventListener('visibilitychange', sync)
    return () => {
      window.removeEventListener('pageshow', restore)
      window.removeEventListener('popstate', pop)
      if (recheck) clearInterval(recheck)
      window.removeEventListener('focus', sync)
      document.removeEventListener('visibilitychange', sync)
    }
  }, [status, viewer, overlay])
  const context = {
    acc,
    t,
    feedback: text,
    lang,
    theme,
    num,
    route,
    setLang,
    mode,
    setMode,
    toast,
    open,
    close,
    overlay,
    back,
    session: viewer,
    logout,
    reload,
    busy,
    navigate,
    mutate,
  }
  const menus = {
    library: <Library />,
    systems: <Consoles />,
    ledger: <Ledger />,
    console: <Console />,
    awards: <Awards />,
    lists: <Lists />,
    stats: <Stats />,
    profile: <Profile />,
    guest: <Preview />,
    directory: <Directory />,
    dots: <Dots />,
    gifts: <Gifts />,
  }
  const medal = overlay?.type === 'badge' ? badges(acc).filter((b) => b.key === overlay.badge) : flash
  const done = () => {
    close()
    celebrate([])
  }
  return (
    <Ctx.Provider value={context}>
      {status === 'loading' ? (
        <div className="boot" role="status">
          <OneLeftMark label="OneLeft" />
          {t('loading')}
        </div>
      ) : status === 'fail' ? (
        <SignIn failed />
      ) : showcase ? (
        <PublicGifts slug={showcase} />
      ) : share ? (
        <Published id={share} />
      ) : directoryOnly ? (
        <>
          <SimpleHeader />
          <main className="bounds main">
            <Directory />
          </main>
        </>
      ) : !viewer.signedIn ? (
        <SignIn />
      ) : consent ? (
        <Consent id={consent} />
      ) : (
        <>
          <a href="#content" className="skip">
            {t('skip')}
          </a>
          <Header />
          <main className="bounds main" id="content" key={route.page + (route.list || '')}>
            {menus[route.page]}
          </main>
          <footer className="bounds foot">
            <span>© KaiCorp Labs</span>
            <button onClick={() => open({ type: 'demo' })}>{t('guide')}</button>
            <button onClick={() => open({ type: 'api' })}>API &amp; MCP</button>
            <a href="https://github.com/Ulzuhan/oneleft" target="_blank" rel="noopener noreferrer">
              GitHub
            </a>
          </footer>
          {overlay && (
            <div key={stack.length + overlay.type + (overlay.id ?? '')}>
              {overlay.type === 'demo' ? <Guide /> : null}
              <GameDialogs />
              <InventoryDialogs />
              <ConnectDialogs />
              <SocialDialogs />
            </div>
          )}
          {!!medal.length && (
            <Ctx.Provider value={{ ...context, close: done }}>
              <Modal heading={t(flash.length ? 'newBadge' : 'achievement')}>
                <section className="win">
                  {medal.map((b) => (
                    <div key={b.key}>
                      <MedalArt b={b} big />
                      <h2>{badgeTitle(b, t)}</h2>
                      <span className="success">
                        <Check />
                        {b.n} / {b.max}
                      </span>
                      <button
                        className="btn slim"
                        aria-pressed={acc.visibleBadges.includes(b.key)}
                        onClick={() =>
                          mutate((a) => {
                            a.visibleBadges = flip(a.visibleBadges, b.key)
                          })
                        }
                      >
                        {t(acc.visibleBadges.includes(b.key) ? 'pinned' : 'pin')}
                      </button>
                    </div>
                  ))}
                  {medal.some((b) => b.key === 'sw-all') && <p>{t('switchFinished')}</p>}
                  <div className="actions">
                    <button className="btn" onClick={done}>
                      {t('ready')}
                    </button>
                    <button className="btn primary" onClick={() => navigate({ page: 'awards' })}>
                      <Trophy />
                      {t('toAwards')}
                    </button>
                  </div>
                </section>
              </Modal>
            </Ctx.Provider>
          )}
        </>
      )}
      {text && !overlay && !medal.length && (
        <div className="toast" role="status">
          <CircleAlert />
          {text}
        </div>
      )}
    </Ctx.Provider>
  )
}
createRoot(document.getElementById('root')!).render(<App />)
