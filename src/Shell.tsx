import { useEffect, useRef, useState, type ReactNode } from 'react'
import {
  LayoutGrid,
  Sun,
  Moon,
  UserRound,
  Check,
  Gamepad2,
  ChartNoAxesCombined,
  Library,
  BookMarked,
  Trophy,
  Gift,
  List,
  ArrowDownToLine,
  LogOut,
  ShieldCheck,
  ExternalLink,
  Users,
  Globe2,
  UserCircle,
  CircleHelp,
  ArrowRight,
  PlugZap,
} from 'lucide-react'
import catalog from './catalog.json'
import { languages, Modal, type Lang, type Page, useApp } from './context'
import { DotMark } from './Art'
import { Brand, OneLeftMark } from './Brand'
import { sets } from './library'
import { loginURL } from './api'
const navs = [
  ['library', Library],
  ['systems', Gamepad2],
  ['ledger', List],
  ['awards', Trophy],
  ['gifts', Gift],
  ['stats', ChartNoAxesCombined],
  ['profile', UserRound],
] as const
export function Pop({
  label,
  button,
  children,
  cls = '',
  align = 'right',
}: {
  label: string
  button: ReactNode
  children: ReactNode
  cls?: string
  align?: 'left' | 'right'
}) {
  const [on, set] = useState(false)
  const node = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (!on) return
    const underneath = [...document.querySelectorAll<HTMLElement>('.main,.mobile-nav,.foot')]
    underneath.forEach((el) => (el.inert = true))
    const outside = (e: Event) => {
      if (!node.current?.contains(e.target as Node)) set(false)
    }
    function esc(e: KeyboardEvent) {
      if (e.key === 'Escape') {
        set(false)
        node.current?.querySelector('button')?.focus()
      }
    }
    document.addEventListener('click', outside, true)
    document.addEventListener('focusin', outside, true)
    document.addEventListener('keydown', esc)
    return () => {
      underneath.forEach((el) => (el.inert = false))
      document.removeEventListener('click', outside, true)
      document.removeEventListener('focusin', outside, true)
      document.removeEventListener('keydown', esc)
    }
  }, [on])
  return (
    <div ref={node} className={'pop ' + cls}>
      <button
        className="pop-trigger"
        title={label}
        aria-label={label}
        aria-expanded={on}
        onClick={() => set(!on)}
      >
        {button}
      </button>
      {on && (
        <div
          className={'pop-content ' + align}
          onClick={(e) => {
            if ((e.target as Element).closest('button')) set(false)
          }}
        >
          {children}
        </div>
      )}
    </div>
  )
}
export function Preferences() {
  const { t, lang, setLang, theme, toggleTheme } = useApp()
  return (
    <>
      <Pop
        label={t('language') + ' · ' + lang.toUpperCase()}
        cls="locale"
        button={
          <>
            <Globe2 />
            <span>{lang.toUpperCase()}</span>
          </>
        }
      >
        {Object.entries(languages).map(([k, v]) => (
          <button key={k} lang={k} onClick={() => setLang(k as Lang)} aria-pressed={lang === k}>
            {v}
            {lang === k && <Check className="last" />}
          </button>
        ))}
      </Pop>
      <button
        className="iconBtn theme"
        aria-label={t(theme === 'dark' ? 'light' : 'dark')}
        title={t(theme === 'dark' ? 'light' : 'dark')}
        onClick={toggleTheme}
      >
        {theme === 'dark' ? <Sun /> : <Moon />}
      </button>
    </>
  )
}
export function Header() {
  const { acc, t, route, navigate, open, lang, logout, session } = useApp()
  const initials = acc.alias
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((name) => Array.from(name)[0])
    .join('')
    .toLocaleUpperCase()
  const active = (name: Page) =>
    route.page === name ||
    (name === 'systems' && route.page === 'console') ||
    (name === 'library' && route.page === 'lists') ||
    (name === 'profile' && ['guest', 'directory'].includes(route.page))
  const opt = (name: Page, ico: ReactNode) => (
    <button type="button" onClick={() => navigate({ page: name })}>
      {ico}
      {t(name === 'directory' ? 'dir' : name)}
    </button>
  )
  return (
    <>
      <header className="top">
        <div className="bounds mast">
          <div className="brandhouse">
            <button
              className="iconBtn grid-launch"
              aria-label={catalog.labels[lang].apps}
              onClick={() => open({ type: 'apps' })}
            >
              <LayoutGrid />
            </button>
            <button
              className="home"
              aria-label={'OneLeft · ' + t('library')}
              onClick={() => navigate({ page: 'library' })}
            >
              <Brand />
            </button>
          </div>
          <nav className="nav" aria-label={catalog.labels[lang].navigation}>
            {navs.map(([name, Icon]) => (
              <button
                key={name}
                aria-current={active(name) ? 'page' : undefined}
                onClick={() => navigate({ page: name })}
              >
                <Icon />
                {t(name)}
              </button>
            ))}
          </nav>
          <div className="account-actions">
            <button
              className="dot-trigger"
              aria-label="Dots"
              onClick={() => navigate({ page: 'dots' })}
              aria-pressed={route.page === 'dots'}
            >
              <DotMark />
              <span>Dots</span>
            </button>
            <Preferences />
            <Pop
              cls="avatar-menu"
              label={t('welcome') + ' · ' + initials}
              button={<span className="avatar">{initials}</span>}
            >
              <div className="who">
                <b>{acc.alias}</b>
                <small>{t('private')}</small>
              </div>
              {opt('profile', <UserRound />)}
              {opt('lists', <BookMarked />)}
              {opt('gifts', <Gift />)}
              {opt('awards', <Trophy />)}
              {opt('stats', <ChartNoAxesCombined />)}
              {opt('directory', <Users />)}
              <hr />
              <button onClick={() => open({ type: 'steam' })}>
                <ArrowDownToLine />
                {t('steam')}
              </button>
              <button onClick={() => open({ type: 'api' })}>
                <PlugZap />
                {t('api')}
              </button>
              <button onClick={() => open({ type: 'demo' })}>
                <CircleHelp />
                {t('guide')}
              </button>
              <button
                onClick={() => window.open(session.account + '/cuenta', '_blank', 'noopener,noreferrer')}
              >
                <ExternalLink />
                KaiCorp Account
              </button>
              <button onClick={logout}>
                <LogOut />
                {t('logout')}
              </button>
              <button className="mini-apps" onClick={() => open({ type: 'apps' })}>
                <LayoutGrid />
                {catalog.labels[lang].apps}
              </button>
            </Pop>
          </div>
        </div>
      </header>
      <nav className="mobile-nav" aria-label={catalog.labels[lang].navigation}>
        {navs
          .filter(([name]) => ['library', 'systems', 'ledger', 'gifts'].includes(name))
          .map(([name, Icon]) => (
            <button
              key={name}
              aria-current={active(name) ? 'page' : undefined}
              onClick={() => navigate({ page: name })}
            >
              <Icon />
              {t(name)}
            </button>
          ))}
        <button
          aria-current={['profile', 'directory', 'guest'].includes(route.page) ? 'page' : undefined}
          onClick={() => navigate({ page: 'profile' })}
        >
          <UserRound />
          {t('profile')}
        </button>
      </nav>
    </>
  )
}
export function Guide() {
  const { t, open, navigate, acc } = useApp()
  const quick: [ReactNode, string, () => void][] = [
    [
      <TargetIcon />,
      t(sets(acc, 'sw').missing.length === 1 ? 'lastGame' : 'exclusivesOf', 'Switch'),
      () => navigate({ page: 'console', system: 'sw', filter: 'missing' }),
    ],
    [<ArrowDownToLine />, t('steam'), () => open({ type: 'steam' })],
    [<Gift />, t('gifts'), () => navigate({ page: 'gifts' })],
    [<UserCircle />, t('profile'), () => navigate({ page: 'profile' })],
    [<DotMark />, t('demoDot'), () => navigate({ page: 'dots' })],
    [<ChartNoAxesCombined />, t('stats'), () => navigate({ page: 'stats' })],
  ]
  return (
    <Modal heading={t('guide')} sub={t('byLabs')}>
      <p className="muted">{t('guideBody')}</p>
      <div className="menu-rows">
        {quick.map(([ic, label, fn]) => (
          <button key={label} onClick={fn}>
            {ic}
            {label}
            <ArrowRight className="last" />
          </button>
        ))}
      </div>
    </Modal>
  )
}
function TargetIcon() {
  return <Trophy />
}
export function Apps() {
  const { t, lang, close } = useApp()
  const labels = catalog.labels[lang] as Record<string, string>
  return (
    <Modal heading={labels.applications} sub="KaiCorp Labs">
      <div className="apps-list">
        {catalog.services.map((s) => (
          <a
            key={s.slug}
            className="entry"
            href={
              s.slug === 'oneleft'
                ? '/?page=library&lang=' + lang
                : s.url + (s.app_path || '/') + '?lang=' + lang
            }
            aria-current={s.slug === 'oneleft' ? 'true' : undefined}
            target={s.slug === 'oneleft' ? undefined : '_blank'}
            rel="noopener noreferrer"
          >
            <span className={'service ' + s.slug}>
              {s.slug === 'oneleft' ? (
                <OneLeftMark />
              ) : s.slug === 'trippanel' ? (
                'tp'
              ) : (
                <svg width="19" height="19">
                  <use href={'/kc/icons-v1.svg?v=68144469#' + s.slug} />
                </svg>
              )}
            </span>
            <span>
              <b>{s.name}</b>
              <small>{labels[s.slug + '.desc']}</small>
            </span>
          </a>
        ))}
      </div>
      <div className="notice">{t('externalApps')}</div>
      <button className="btn full" onClick={close}>
        {t('back')}
      </button>
    </Modal>
  )
}
export function SimpleHeader({ directory = false }: { directory?: boolean }) {
  const { t, lang, theme } = useApp()
  return (
    <header className="top">
      <div className="bounds mast">
        <a href="/" className="home">
          <Brand signed />
        </a>
        <div className="account-actions">
          {directory && (
            <a
              className="quiet dir-link"
              aria-label={t('dir')}
              href={`/?page=directory&lang=${lang}&theme=${theme}`}
            >
              <Users />
              <span>{t('dir')}</span>
            </a>
          )}
          <Preferences />
        </div>
      </div>
    </header>
  )
}
export function SignIn({ failed = false }: { failed?: boolean }) {
  const { t, lang, theme } = useApp()
  const url = loginURL()
  const error = new URLSearchParams(location.search).get('authError')
  return (
    <>
      <SimpleHeader />
      <main className="bounds login-stage">
        <section className="login-art">
          <img src="/art/sol.webp" alt="" fetchPriority="high" />
          <div className="login-copy">
            <span className="eyebrow">
              <Gamepad2 />
              {t('libraryKind')}
            </span>
            <h1>
              {t('personalLibrary')} <span>{t('personalSecond')}</span>
            </h1>
            <p>{t('personalPitch')}</p>
          </div>
          <small>Solsticio</small>
        </section>
        <section className="login-form">
          <div className="login-brand">
            <OneLeftMark />
          </div>
          <h2>{t(failed ? 'connectionIssue' : 'accessTitle')}</h2>
          <p className="muted">{t(failed ? 'retryAccount' : 'loginText')}</p>
          {error && !failed && (
            <div className="notice red" role="alert">
              {t('authFailed')}
            </div>
          )}
          {failed ? (
            <button className="btn primary full" onClick={() => location.reload()}>
              {t('retry')}
            </button>
          ) : (
            <a className="btn primary full account-login" href={url} target="_top">
              {t('signInAccount')}
              <ArrowRight />
            </a>
          )}
          <a className="btn full public-directory" href={`/?page=directory&lang=${lang}&theme=${theme}`}>
            <Users />
            {t('dir')}
          </a>
          <div className="safety">
            <ShieldCheck />
            <span>{t('loginPrivacy')}</span>
          </div>
        </section>
      </main>
      <footer className="foot bounds">
        <a href="https://kaicorplabs.com/" rel="noreferrer">
          © KaiCorp Labs
        </a>
        <span>{t('private')} · KaiCorp Account</span>
      </footer>
    </>
  )
}
