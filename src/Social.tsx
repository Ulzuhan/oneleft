import type { Board } from './gifts'
import { PlatformPicker } from './PlatformPicker'
import { useEffect, useState, type FormEvent } from 'react'
import {
  ChevronUp,
  Gift,
  ChevronDown,
  ArrowLeft,
  Bookmark,
  BookMarked,
  Check,
  Copy as CopyIcon,
  Eye,
  ExternalLink,
  Heart,
  Link2,
  Link2Off,
  ListPlus,
  LockKeyhole,
  PenLine,
  Plus,
  Share2,
  ShieldCheck,
  Trash2,
  Trophy,
  Users,
  X,
} from 'lucide-react'
import {
  type Account,
  type Game,
  type Share,
  hardware,
  isSystem,
  has,
  badges,
  cardById,
  flip,
  listRows,
  hasScope,
  owned,
  norm,
  nextID,
  emptyGame,
  type System,
  unlocked,
} from './library'
import {
  Choice,
  Cover,
  Artwork,
  ArtCredit,
  Empty,
  Field,
  Grid,
  Modal,
  PageTop,
  badgeTitle,
  clipboard,
  useApp,
  type T,
} from './context'
import { Picker, reviewFor } from './Game'

import { SimpleHeader } from './Shell'
import { api, loginURL, Fault } from './api'
import { linkTo, revokeShare } from './links'
type PublicCard = {
  poster?: string
  art: number
  title: string
  review?: string
  reviewKey?: number
  edition?: number
}
type PublicView = {
  name: string
  bio: string
  heading: string
  cards: PublicCard[]
  badges: string[]
  audience: Share['audience']
}
const cardsIn = (a: Account, scope: string) =>
  listRows(a, scope)
    .map((id) => cardById(a, id))
    .filter((g): g is Game => !!g)
const titleOf = (a: Account, s: string, t: T) =>
  s.startsWith('sys-') && isSystem(s.slice(4))
    ? hardware(s.slice(4) as Parameters<typeof hardware>[0]).name
    : s === 'profile'
      ? t('picks')
      : s === 'favorites'
        ? t('favs')
        : s === 'wish'
          ? t('wish')
          : a.lists.find((l) => l.id === s)?.label || t('lists')
export function projection(
  a: Account,
  t: T,
  scope = 'profile',
  reviews = true,
  audience: Share['audience'] = 'link',
): PublicView {
  return {
    name: a.alias,
    bio: scope === 'profile' ? a.bio : '',
    heading: titleOf(a, scope, t),
    audience,
    cards: cardsIn(a, scope).map((g) => ({
      title: g.name,
      art: g.art,
      review: reviews ? reviewFor(g, t) : '',
    })),
    badges:
      scope === 'profile'
        ? badges(a)
            .filter((b) => unlocked(b) && a.visibleBadges.includes(b.key))
            .map((b) => badgeTitle(b, t))
        : [],
  }
}
export function Lists() {
  const { acc, t, route, navigate, open, mutate } = useApp()
  const scope = route.list && hasScope(acc, route.list) ? route.list : ''
  const rows = cardsIn(acc, scope)
  const manual = acc.lists.some((l) => l.id === scope)
  const group = ['favorites', 'wish', ...acc.lists.map((l) => l.id)]
  return (
    <>
      {scope && (
        <button className="quiet pre" onClick={() => navigate({ page: 'lists' })}>
          <ArrowLeft />
          {t('myLists')}
        </button>
      )}
      <PageTop
        title={scope ? titleOf(acc, scope, t) : t('myLists')}
        sub={scope ? (scope === 'wish' ? t('gxOldScope') : t('gameTotal', rows.length)) : t('draft')}
      >
        {(!scope || scope === 'wish') && (
          <button className="btn" onClick={() => navigate({ page: 'gifts' })}>
            <Gift />
            {t('gxWishEdition')}
          </button>
        )}
        {!scope ? (
          <button className="btn primary" onClick={() => open({ type: 'createList' })}>
            <Plus />
            {t('createList')}
          </button>
        ) : (
          <>
            {manual && (
              <>
                <button className="btn" onClick={() => open({ type: 'pick', scope })}>
                  <ListPlus />
                  {t('listAdd')}
                </button>
                <button
                  className="iconBtn"
                  aria-label={t('edit')}
                  onClick={() => open({ type: 'rename', scope })}
                >
                  <PenLine />
                </button>
                <button
                  className="iconBtn red"
                  aria-label={t('deleteList')}
                  onClick={() => open({ type: 'removeList', scope })}
                >
                  <Trash2 />
                </button>
              </>
            )}
            <button
              className="btn primary"
              disabled={!rows.length}
              onClick={() => open({ type: 'share', scope })}
            >
              <Share2 />
              {t('share')}
            </button>
          </>
        )}
      </PageTop>
      {!scope ? (
        <div className="list-tiles">
          {group.map((s) => {
            const titles = cardsIn(acc, s)
            return (
              <button
                className="panel list-tile"
                key={s}
                onClick={() => navigate({ page: 'lists', list: s })}
              >
                <div className="list-stack">
                  {titles.slice(0, 4).map((g) => (
                    <Cover key={g.id} g={g} small />
                  ))}
                  {!titles.length && <BookMarked />}
                </div>
                <span className="line-row">
                  {s === 'favorites' ? <Heart /> : s === 'wish' ? <Bookmark /> : <BookMarked />}
                  <strong>{titleOf(acc, s, t)}</strong>
                  <span className="last">{titles.length}</span>
                </span>
              </button>
            )
          })}
        </div>
      ) : rows.length ? (
        <Grid
          games={rows}
          mode="select"
          action={(g) => (
            <button
              className="quiet small"
              onClick={() =>
                mutate((a) => {
                  if (manual) {
                    const l = a.lists.find((r) => r.id === scope)!
                    l.games = flip(l.games, g.id)
                  } else if (scope === 'wish') a.wish = flip(a.wish, g.id)
                  else cardById(a, g.id)!.fav = false
                })
              }
            >
              <X />
              {t('listRemove')}
            </button>
          )}
        />
      ) : (
        <Empty
          text={t('nothing')}
          action={
            manual ? (
              <button className="btn" onClick={() => open({ type: 'pick', scope })}>
                {t('listAdd')}
              </button>
            ) : (
              <button className="btn" onClick={() => open({ type: 'add' })}>
                {t('allTitles')}
              </button>
            )
          }
        />
      )}
      <button className="quiet padded" onClick={() => open({ type: 'links' })}>
        <Link2 />
        {t('shared')} · {acc.links.length}
      </button>
    </>
  )
}
function ListEdit() {
  const { t, overlay, acc, mutate, navigate, back, close } = useApp()
  const entry = acc.lists.find((l) => l.id === overlay?.scope)
  const blank = overlay?.type === 'createList'
  const [label, change] = useState(entry?.label || ''),
    [bad, error] = useState(false)
  const fid = overlay?.id
  if (overlay?.type === 'removeList' && entry) {
    const remove = async () => {
      try {
        if (
          await mutate((a) => {
            a.lists = a.lists.filter((l) => l.id !== entry.id)
            a.links = a.links.filter((l) => l.scope !== entry.id)
          })
        )
          navigate({ page: 'lists' })
      } catch {
        error(true)
      }
    }
    return (
      <Modal heading={t('deleteList')}>
        <b>{entry.label}</b>
        <p>{t('listWarn')}</p>
        {bad && <p role="alert">{t('error')}</p>}
        <div className="actions end">
          <button className="btn" onClick={back}>
            {t('cancel')}
          </button>
          <button className="btn danger" onClick={remove}>
            {t('delete')}
          </button>
        </div>
      </Modal>
    )
  }
  async function save(e: FormEvent) {
    e.preventDefault()
    if (!label.trim()) return
    const id = entry?.id || crypto.randomUUID()
    if (
      await mutate((a) => {
        if (entry) a.lists.find((l) => l.id === entry.id)!.label = label.trim()
        else a.lists.unshift({ id, label: label.trim(), games: fid ? [fid] : [] })
      }, t('saved'))
    ) {
      if (fid) back()
      else if (blank) navigate({ page: 'lists', list: id })
      else close()
    }
  }
  return (
    <Modal heading={t(blank ? 'createList' : 'edit')}>
      <form onSubmit={save} className="form">
        <Field label={t('listName')}>
          <input
            value={label}
            data-autofocus
            maxLength={55}
            required
            onChange={(e) => change(e.target.value)}
          />
        </Field>
        <button className="btn primary" disabled={!label.trim()}>
          {t(blank ? 'create' : 'save')}
        </button>
      </form>
    </Modal>
  )
}
function Organize() {
  const { acc, overlay, t, mutate, open, back } = useApp()
  const g = cardById(acc, overlay!.id!)!
  return (
    <Modal heading={t('manageLists')} sub={g.name} back>
      <div className="pick-list">
        {acc.lists.map((l) => (
          <button
            key={l.id}
            aria-pressed={l.games.includes(g.id)}
            onClick={() =>
              mutate((a) => {
                const list = a.lists.find((v) => v.id === l.id)!
                list.games = flip(list.games, g.id)
              })
            }
          >
            {l.label}
            {l.games.includes(g.id) ? <Check /> : <Plus />}
          </button>
        ))}
      </div>
      <div className="actions end">
        <button className="btn" onClick={() => open({ type: 'createList', id: g.id })}>
          <Plus />
          {t('createList')}
        </button>
        <button className="btn primary" onClick={back}>
          {t('ready')}
        </button>
      </div>
    </Modal>
  )
}
function GameSetPicker() {
  const { acc, t, mutate, close, overlay: o } = useApp()
  const s = o?.scope || 'profile'
  const [chosen, set] = useState(listRows(acc, s))
  const [mode, display] = useState('choose')
  function move(i: number, step: number) {
    set((current) => {
      const next = [...current],
        k = next.splice(i, 1)[0]
      next.splice(i + step, 0, k)
      return next
    })
  }
  async function apply() {
    if (
      await mutate((a) => {
        if (s === 'profile') a.pins = chosen
        else a.lists.find((l) => l.id === s)!.games = chosen
      }, t('saved'))
    )
      close()
  }
  return (
    <Modal
      heading={t('profileSelect')}
      sub={titleOf(acc, s, t)}
      footer={
        <>
          <button className="btn" onClick={close}>
            {t('cancel')}
          </button>
          <button className="btn primary" onClick={apply}>
            {t('save')} · {chosen.length}
          </button>
        </>
      }
    >
      <Choice
        label={t('profileSelect')}
        value={mode}
        onChange={display}
        options={[
          ['choose', t('choose')],
          ['sort', t('arrange') + ' · ' + chosen.length],
        ]}
      />
      {mode === 'choose' ? (
        <Picker items={owned(acc)} selected={chosen} toggle={(id) => set(flip(chosen, id))} />
      ) : !chosen.length ? (
        <Empty text={t('nothing')} />
      ) : (
        <div className="ranked">
          {chosen.map((id, i) => {
            const g = cardById(acc, id)!
            return (
              <div className="entry" key={id}>
                <Cover small g={g} />
                <span className="grow">
                  <strong>{g.name}</strong>
                  <small>
                    {i + 1} / {chosen.length}
                  </small>
                </span>
                <button
                  className="iconBtn"
                  title={t('moveEarlier')}
                  aria-label={t('moveEarlier') + ' · ' + g.name}
                  disabled={i === 0}
                  onClick={() => move(i, -1)}
                >
                  <ChevronUp />
                </button>
                <button
                  className="iconBtn"
                  title={t('moveLater')}
                  aria-label={t('moveLater') + ' · ' + g.name}
                  disabled={i === chosen.length - 1}
                  onClick={() => move(i, 1)}
                >
                  <ChevronDown />
                </button>
              </div>
            )
          })}
        </div>
      )}
    </Modal>
  )
}
function ChooseBadges() {
  const { t, acc, mutate, close } = useApp()
  const [sel, set] = useState(acc.visibleBadges)
  const items = badges(acc).filter(unlocked)
  return (
    <Modal
      heading={t('pickBadges')}
      sub={t('draft')}
      footer={
        <button
          className="btn primary"
          onClick={async () => {
            if (
              await mutate((a) => {
                a.visibleBadges = sel
              }, t('saved'))
            )
              close()
          }}
        >
          {t('save')}
        </button>
      }
    >
      <div className="pick-list">
        {!items.length && <Empty text={t('noBadges')} />}
        {items.map((b) => (
          <button key={b.key} aria-pressed={sel.includes(b.key)} onClick={() => set(flip(sel, b.key))}>
            <Trophy />
            <span className="grow">{badgeTitle(b, t)}</span>
            {sel.includes(b.key) ? <Check /> : <Plus />}
          </button>
        ))}
      </div>
    </Modal>
  )
}
function EditProfile() {
  const { t, acc, mutate, close } = useApp()
  const [name, setName] = useState(acc.alias),
    [bio, setBio] = useState(acc.bio)
  return (
    <Modal heading={t('profileEdit')}>
      <Field label={t('name')}>
        <input value={name} maxLength={32} onChange={(e) => setName(e.target.value)} />
      </Field>
      <Field label={t('bio')}>
        <textarea
          value={bio}
          maxLength={200}
          rows={4}
          placeholder={t('bioText')}
          onChange={(e) => setBio(e.target.value)}
        />
      </Field>
      <button
        className="btn primary"
        disabled={!name.trim()}
        onClick={async () => {
          if (
            await mutate((a) => {
              a.alias = name.trim()
              a.bio = bio.trim()
            }, t('saved'))
          )
            close()
        }}
      >
        {t('save')}
      </button>
    </Modal>
  )
}
function Bio({ profile, visitor = false }: { profile: PublicView; visitor?: boolean }) {
  const { t } = useApp()
  return (
    <div className="bio-panel">
      <div className="portrait-head">
        <span className="eyebrow">
          {visitor ? (
            <>
              <Eye />
              {t('visitor')}
            </>
          ) : (
            <>
              <LockKeyhole />
              {t('draft')}
            </>
          )}
        </span>
        <h1>
          <bdi>{profile.name}</bdi>
          {visitor && <span className="bio-signature"> {t('onOneLeft')}</span>}
        </h1>
        {profile.bio && <p>{profile.bio}</p>}
      </div>
      <div className="bio-covers">
        {profile.cards.slice(0, 3).map((g, i) => (
          <Artwork key={i} item={g} />
        ))}
      </div>
    </div>
  )
}
function BadgesRow({ p }: { p: PublicView }) {
  return p.badges.length ? (
    <div className="tags miniTags">
      {p.badges.map((b) => (
        <span key={b} className="tag gold">
          <Trophy />
          {b}
        </span>
      ))}
    </div>
  ) : null
}
function MyPublicPages() {
  const { t, lang, theme } = useApp()
  const [pages, setPages] = useState<
    Pick<Board, 'id' | 'alias' | 'label' | 'unlisted' | 'titles' | 'artworkTitles'>[]
  >([])
  const [failed, fail] = useState(false)
  useEffect(() => {
    let active = true,
      epoch = 0
    async function refresh() {
      const current = ++epoch
      try {
        const r = await api<typeof pages>('/api/v1/showcases')
        if (active && current === epoch) {
          setPages(r)
          fail(false)
        }
      } catch {
        if (active && current === epoch) {
          setPages([])
          fail(true)
        }
      }
    }
    refresh()
    window.addEventListener('focus', refresh)
    return () => {
      active = false
      window.removeEventListener('focus', refresh)
    }
  }, [])
  if (failed) return <p role="alert">{t('publicLoadFailed')}</p>
  if (!pages.length) return null
  return (
    <section className="my-public-pages" aria-label={t('gxPublic')}>
      {pages.map((b) => (
        <a
          className="panel"
          key={b.id}
          href={`/?show=${b.alias ? '@' + b.alias : b.id}&lang=${lang}&theme=${theme}`}
          target="_blank"
          rel="noreferrer"
        >
          <span>
            <strong>{b.label}</strong>
            <small>
              {b.alias && '@' + b.alias + ' · '}
              {t(b.unlisted ? 'axUnlisted' : 'axListed')}{' '}
              {b.titles != null && <> · {t('gxResults', b.titles)}</>}
            </small>
            <small>{t('publishedArtwork', b.artworkTitles || 0)}</small>
          </span>
          <span className="btn slim">
            <Eye />
            {t('viewProfile')}
            <ExternalLink />
          </span>
        </a>
      ))}
    </section>
  )
}
export function Profile() {
  const { t, acc, navigate, open, mutate, session, toast } = useApp()
  const p = projection(acc, t)
  return (
    <>
      <div className="section-row pre">
        <h1>{t('profile')}</h1>
        <div className="actions">
          <button className="btn" onClick={() => navigate({ page: 'gifts', list: 'share' })}>
            <Gift />
            {t('gxShareProfile')}
          </button>
          <button className="btn" onClick={() => open({ type: 'profile' })}>
            <PenLine />
            {t('edit')}
          </button>
          <button className="btn" onClick={() => navigate({ page: 'guest' })}>
            <Eye />
            {t('picksPreview')}
          </button>
          <button className="btn primary" onClick={() => open({ type: 'share', scope: 'profile' })}>
            <Share2 />
            {t('share')}
          </button>
        </div>
      </div>
      <MyPublicPages />
      <Bio profile={p} />
      <div className="navline profiletools">
        <button
          className="quiet"
          title={t('copyHandle')}
          onClick={() => clipboard(session.handle!, toast, t)}
        >
          <CopyIcon />
          {t('myHandle')} · {session.handle}
        </button>
        <button className="quiet" onClick={() => open({ type: 'links' })}>
          <Link2 />
          {t('shared')} · {acc.links.length}
        </button>
        <button className="quiet" onClick={() => open({ type: 'badges' })}>
          <Trophy />
          {t('pickBadges')}
        </button>
        <button className="quiet" onClick={() => navigate({ page: 'directory' })}>
          <Users />
          {t('dir')}
        </button>
      </div>
      <BadgesRow p={p} />
      <div className="section-row padded">
        <div>
          <h2>{t('picks')}</h2>
          <p className="mini muted">{t('profileNote')}</p>
        </div>
        <button className="btn" onClick={() => open({ type: 'pick', scope: 'profile' })}>
          <ListPlus />
          {t('profileSelect')}
        </button>
      </div>
      {p.cards.length ? (
        <Grid
          games={cardsIn(acc, 'profile')}
          mode="select"
          action={(g) => (
            <button
              className="quiet small"
              onClick={() =>
                mutate((a) => {
                  a.pins = flip(a.pins, g.id)
                })
              }
            >
              <X />
              {t('unpin')}
            </button>
          )}
        />
      ) : (
        <Empty text={t('nothingPublic')} />
      )}
      <div className="notice">
        <ShieldCheck />
        {t('sharePrivate')}
      </div>
    </>
  )
}
function Visitor({ p, preview = false }: { p: PublicView; preview?: boolean }) {
  const { acc, t, mutate, num, session } = useApp()
  const [common, set] = useState(false),
    [n, limit] = useState(18),
    [pending, choose] = useState<number | null>(null)
  const titles = new Map(acc.games.map((g) => [norm(g.name), g]))
  const find = (g: PublicCard) => (g.edition ? cardById(acc, g.edition) : titles.get(norm(g.title)))
  const matches = p.cards.filter((g) => {
    const own = find(g)
    return !!own && has(own)
  })
  const [searchTitle, setSearchTitle] = useState('')
  const rows = (common ? matches : p.cards).filter((g) => norm(g.title).includes(norm(searchTitle)))
  const canSave = !preview && session.signedIn
  async function toggle(card: PublicCard, sys?: System) {
    const mine = find(card)
    const saved = await mutate((a) => {
      if (mine) {
        if (has(mine)) {
          const g = cardById(a, mine.id)!
          g.fav = !g.fav
        } else a.wish = flip(a.wish, mine.id)
      } else if (sys) {
        const g = emptyGame(nextID(a), card.title, sys)
        g.art = card.art
        a.games.push(g)
        a.wish.unshift(g.id)
      }
    }, t('saved'))
    if (saved) choose(null)
  }
  return (
    <>
      <Bio profile={p} visitor />
      {p.cards.some((g) => g.poster) && <ArtCredit />}
      <BadgesRow p={p} />
      <div className="section-row padded">
        <h2>
          {p.heading} <span className="number">{num(rows.length)}</span>
        </h2>
        {canSave ? (
          <Choice
            value={common ? 'common' : 'all'}
            label={t('compare')}
            onChange={(v) => {
              set(v === 'common')
              limit(18)
              choose(null)
            }}
            options={[
              ['all', t('all')],
              ['common', t('inCommon') + ' · ' + matches.length],
            ]}
          />
        ) : (
          !preview && (
            <a href={loginURL()} target="_top" className="quiet">
              {t('signCompare')}
            </a>
          )
        )}
      </div>
      {p.cards.length > 0 && (
        <label className="gx-search gx-legacy">
          <input
            type="search"
            value={searchTitle}
            placeholder={t('search')}
            aria-label={t('search')}
            onChange={(e) => {
              setSearchTitle(e.target.value)
              limit(18)
              choose(null)
            }}
          />
        </label>
      )}
      {!rows.length && searchTitle ? (
        <Empty text={t('gxNothing', p.name)} />
      ) : (
        !rows.length && <Empty text={t(common ? 'noResults' : 'nothingPublic')} />
      )}
      <div className="public-grid">
        {rows.slice(0, n).map((g, i) => {
          const mine = find(g)
          const yes = mine ? (has(mine) ? mine.fav : acc.wish.includes(mine.id)) : false
          return (
            <article key={i + g.title} className="panel public-card">
              <Artwork item={g} />
              <div>
                <h3>{g.title}</h3>
                {g.review && <p>{g.review}</p>}
                {canSave &&
                  (!mine && pending === i ? (
                    <PlatformPicker autoOpen onPick={(id) => toggle(g, id)} />
                  ) : (
                    <button
                      className="quiet"
                      onClick={() => (mine ? toggle(g) : choose(i))}
                      aria-pressed={yes}
                    >
                      {yes ? <Check /> : <Bookmark />}
                      {t(mine && has(mine) ? (yes ? 'unfavor' : 'favor') : yes ? 'inWish' : 'toWish')}
                    </button>
                  ))}
              </div>
            </article>
          )
        })}
      </div>
      {rows.length > n && (
        <div className="more">
          <button className="btn" onClick={() => limit(n + 18)}>
            {t('seeAll')}
          </button>
        </div>
      )}
    </>
  )
}
export function Preview() {
  const { acc, t, navigate } = useApp()
  return (
    <>
      <button className="quiet pre" onClick={() => navigate({ page: 'profile' })}>
        <ArrowLeft />
        {t('profile')}
      </button>
      <p className="notice">{t('picksHint')}</p>
      <Visitor p={projection(acc, t)} preview />
    </>
  )
}
type Snapshot = {
  name: string
  bio: string
  kind: string
  label: string
  cards: PublicCard[]
  audience: Share['audience']
  badgeKeys: string[]
}
export function snapshotTitle(s: { kind: string; label: string }, t: T) {
  if (s.kind === 'list') return s.label
  if (s.kind.startsWith('sys-') && isSystem(s.kind.slice(4)))
    return hardware(s.kind.slice(4) as System).name
  return t(s.kind === 'profile' ? 'picks' : s.kind === 'wish' ? 'wish' : 'favs')
}
function translated(s: Snapshot, t: T): PublicView {
  const badges = s.badgeKeys.map((k) => {
    const [sys, set] = k.split('-')
    return isSystem(sys)
      ? hardware(sys).name + ' · ' + t(set === 'disc' ? 'badgePhysical' : 'badgeSet')
      : t(k)
  })
  return {
    ...s,
    badges,
    heading: snapshotTitle(s, t),
    cards: s.cards.map((g) => ({ ...g, review: g.reviewKey ? t('review' + (g.reviewKey - 1)) : g.review })),
  }
}
export function Published({ id }: { id: string }) {
  const { t } = useApp()
  const [state, setState] = useState<'loading' | 'gone' | 'lockedShare' | 'connectionIssue' | Snapshot>(
    'loading',
  )
  useEffect(() => {
    let live = true,
      busy = false
    async function check() {
      if (!live || busy || document.hidden) return
      busy = true
      try {
        const next = await api<Snapshot>('/api/v1/shares/' + encodeURIComponent(id))
        if (live) setState(next)
      } catch (e) {
        if (live)
          setState(
            e instanceof Fault && e.status === 401
              ? 'lockedShare'
              : e instanceof Fault && e.status === 404
                ? 'gone'
                : 'connectionIssue',
          )
      } finally {
        busy = false
      }
    }
    check()
    const timer = setInterval(check, 9000)
    document.addEventListener('visibilitychange', check)
    window.addEventListener('focus', check)
    return () => {
      live = false
      clearInterval(timer)
      window.removeEventListener('focus', check)
      document.removeEventListener('visibilitychange', check)
    }
  }, [id])
  return (
    <>
      <SimpleHeader directory />
      <main className="bounds main guest-root">
        {typeof state === 'string' ? (
          <Empty
            text={t(state)}
            action={
              state === 'lockedShare' ? (
                <a className="btn primary" href={loginURL()} target="_top">
                  {t('signInAccount')}
                </a>
              ) : (
                <a className="btn" href="/">
                  {t('back')}
                </a>
              )
            }
          />
        ) : (
          <Visitor p={translated(state, t)} />
        )}
      </main>
    </>
  )
}
type Entry = {
  poster?: string
  alias?: string
  id: string
  name: string
  n: number
  kind: string
  label: string
}
export function Directory() {
  const { t, navigate, lang, theme, session } = useApp()
  const [term, search] = useState('')
  const [entries, update] = useState<Entry[]>([])
  const [status, set] = useState<'loading' | 'error' | 'empty'>('loading')
  useEffect(() => {
    let active = true
    async function refresh() {
      try {
        const rows = await api<Entry[]>('/api/v1/directory')
        if (active) {
          update(rows)
          set('empty')
        }
      } catch {
        if (active) {
          update([])
          set('error')
        }
      }
    }
    refresh()
    window.addEventListener('focus', refresh)
    return () => {
      active = false
      window.removeEventListener('focus', refresh)
    }
  }, [])
  const matches = entries.filter((s) => norm([s.name, s.alias, s.label].join(' ')).includes(norm(term)))
  return (
    <>
      {session.signedIn ? (
        <button className="quiet pre" onClick={() => navigate({ page: 'profile' })}>
          <ArrowLeft />
          {t('profile')}
        </button>
      ) : (
        <a className="quiet pre" href={`/?lang=${lang}&theme=${theme}`}>
          <ArrowLeft />
          OneLeft
        </a>
      )}
      <PageTop title={t('dir')} sub={t('directoryHint')} />
      <div className="dir-search">
        <input
          type="search"
          aria-label={t('directoryFind')}
          placeholder={t('directoryFind')}
          maxLength={120}
          value={term}
          onChange={(e) => search(e.target.value)}
        />
        <span className="number" role="status">
          {matches.length}
        </span>
      </div>
      {!entries.length ? (
        <Empty text={t(status === 'empty' ? 'noPublic' : status)} />
      ) : (
        !matches.length && <Empty text={t('noResults')} />
      )}
      <div className="dir-grid">
        {matches.map((s) => (
          <a
            className="entry panel dir-entry"
            key={s.id}
            href={
              s.kind === 'showcase'
                ? `/?show=${s.alias ? '@' + s.alias : s.id}&lang=${lang}&theme=${theme}`
                : linkTo(s, lang, theme)
            }
          >
            <span className="avatar" aria-hidden="true">
              {Array.from(s.name)[0]?.toUpperCase()}
            </span>
            <span>
              <strong>
                <bdi>{s.name}</bdi>
              </strong>
              {s.alias && <small>@{s.alias}</small>}
              <small>
                {s.kind === 'showcase' ? s.label : snapshotTitle(s, t)} · {t('gxResults', s.n)}
              </small>
            </span>
            {s.poster ? (
              <Artwork item={{ title: s.label, poster: s.poster }} />
            ) : (
              <ArrowLeft className="dir-next" style={{ transform: 'rotate(180deg)' }} />
            )}
          </a>
        ))}
      </div>
      {matches.some((s) => s.poster) && <ArtCredit />}
    </>
  )
}
function LinkRow({ s }: { s: Share }) {
  const { lang, theme, t, mutate, toast, overlay, open } = useApp()
  const url = linkTo(s, lang, theme)
  const [bad, setBad] = useState(false)
  async function remove() {
    try {
      await revokeShare(s)
      await mutate(
        (a) => {
          a.links = a.links.filter((k) => k.id !== s.id)
        },
        overlay?.type === 'links' ? t('revoked') : undefined,
      )
    } catch {
      setBad(true)
    }
  }
  return (
    <div className="link-row">
      <div className="apart">
        <strong>{s.label || snapshotTitle({ kind: s.scope, label: s.label }, t)}</strong>
        <span className="tag">{t(s.audience)}</span>
      </div>
      <input readOnly aria-label={t('link')} value={url} onFocus={(e) => e.target.select()} />
      <div className="actions">
        <button className="btn slim" onClick={() => clipboard(url, toast, t)}>
          <CopyIcon />
          {t('copyLink')}
        </button>
        <a className="quiet" target="_blank" rel="noopener noreferrer" href={url}>
          <ExternalLink />
          {t('open')}
        </a>
        <button className="quiet red last" onClick={remove}>
          <Link2Off />
          {t('revoke')}
        </button>
      </div>
      <button className="btn slim" onClick={() => open({ type: 'refreshShare', scope: s.id })}>
        <Eye />
        {t('updateShare')}
      </button>
      {bad && <span role="alert">{t('error')}</span>}
    </div>
  )
}
function ChooseSystem() {
  const { overlay, acc, t, open, close } = useApp()
  const [ids, select] = useState<number[]>([])
  const sys = overlay!.sys!,
    items = overlay!
      .ids!.map((i) => cardById(acc, i))
      .filter((g): g is Game => !!g && has(g, sys, !!overlay?.physical))
  return (
    <Modal
      heading={t('forFriends')}
      sub={hardware(sys).name}
      footer={
        <>
          <button className="btn" onClick={close}>
            {t('cancel')}
          </button>
          <button
            className="btn primary"
            disabled={!ids.length}
            onClick={() => open({ type: 'share', scope: 'sys-' + sys, ids, sys })}
          >
            {t('next')} · {ids.length}
          </button>
        </>
      }
    >
      <p className="muted">{t('shareSwitchInfo')}</p>
      <Picker items={items} selected={ids} toggle={(id) => select(flip(ids, id))} sys={sys} />
    </Modal>
  )
}
function SharePanel() {
  const { t, acc, overlay, reload, session } = useApp()
  const scope = overlay?.scope || 'profile'
  const [current, created] = useState(''),
    [invite, address] = useState('')
  const [audience, set] = useState<Share['audience']>('link'),
    [reviews, include] = useState(scope === 'profile'),
    [busy, wait] = useState(false),
    [error, bad] = useState(false)
  const p = projection(acc, t, scope, reviews, audience)
  if (overlay?.ids && overlay.sys) {
    const selection = new Set(overlay.ids)
    p.cards = acc.games
      .filter((g) => selection.has(g.id) && has(g, overlay.sys))
      .map((g) => ({ title: g.name, art: g.art, review: reviews ? reviewFor(g, t) : '' }))
  }
  const link = acc.links.find((s) => s.id === current)
  async function submit() {
    wait(true)
    bad(false)
    try {
      const info = await api<Share>('/api/v1/shares', {
        scope,
        version: acc.version,
        ids: overlay?.ids || [],
        audience,
        reviews,
        invite: audience === 'invite' ? invite.trim() : '',
      })
      await reload()
      created(info.id)
    } catch {
      bad(true)
    } finally {
      wait(false)
    }
  }
  return (
    <Modal heading={t(current ? 'linkedTo' : 'shareTitle')} sub={t('previewOnly')}>
      {current ? (
        link ? (
          <LinkRow s={link} />
        ) : (
          <p role="status">{t('revoked')}</p>
        )
      ) : (
        <>
          <div className="share-mini">
            <div className="minicovers">
              {p.cards.slice(0, 4).map((g, i) => (
                <Cover small key={i} g={{ name: g.title, art: g.art }} />
              ))}
            </div>
            <div>
              <b>{p.heading}</b>
              <p className="mini muted">
                {t('games')} · {p.cards.length} &nbsp; {t('awards')} · {p.badges.length}
              </p>
            </div>
          </div>
          <Field label={t('audience')}>
            <select value={audience} onChange={(e) => set(e.target.value as Share['audience'])}>
              {['link', 'invite', 'public'].map((i) => (
                <option key={i} value={i}>
                  {t(i)}
                </option>
              ))}
            </select>
          </Field>
          <p className="mini muted">{t(audience + 'Help')}</p>
          {audience === 'invite' && (
            <Field label={t('inviteTo')}>
              <input
                value={invite}
                placeholder="p_…"
                autoComplete="off"
                onChange={(e) => address(e.target.value)}
                maxLength={18}
              />
            </Field>
          )}
          <label className="tick">
            <input type="checkbox" checked={reviews} onChange={() => include(!reviews)} />
            {t('includeReviews')}
          </label>
          <details className="explain">
            <summary>
              {t('preview')} · {p.cards.length}
            </summary>
            <div className="share-preview" tabIndex={0} role="region" aria-label={t('preview')}>
              {p.cards.map((g) => (
                <p key={g.title}>
                  <b>{g.title}</b> {g.review}
                </p>
              ))}
              {p.badges.map((b) => (
                <p key={b}>{b}</p>
              ))}
            </div>
          </details>
          <div className="notice">
            <ShieldCheck />
            <span>
              {t('shareHelp')} {t('sharePrivate')}
            </span>
          </div>
          {p.cards.length + p.badges.length ? (
            <button
              disabled={
                busy ||
                (audience === 'invite' && (!/^p_[\w-]{16}$/.test(invite) || invite === session.handle))
              }
              className="btn primary"
              onClick={submit}
            >
              <Link2 />
              {t(busy ? 'loading' : 'makeLink')}
            </button>
          ) : (
            <p>{t('shareBlank')}</p>
          )}
          {error && <span role="alert">{t('error')}</span>}
        </>
      )}
    </Modal>
  )
}
export function SocialDialogs() {
  const { overlay, acc, t } = useApp()
  switch (overlay?.type) {
    case 'createList':
    case 'rename':
    case 'removeList':
      return <ListEdit />
    case 'organize':
      return <Organize />
    case 'pick':
      return <GameSetPicker />
    case 'pickSystem':
      return <ChooseSystem />
    case 'badges':
      return <ChooseBadges />
    case 'profile':
      return <EditProfile />
    case 'share':
      return <SharePanel />
    case 'refreshShare':
      return <RefreshShare s={acc.links.find((l) => l.id === overlay.scope)} />
    case 'links':
      return (
        <Modal heading={t('shared')} sub={t('previewOnly')}>
          {acc.links.length ? acc.links.map((s) => <LinkRow s={s} key={s.id} />) : <p>{t('noShared')}</p>}
        </Modal>
      )
    default:
      return null
  }
}
type Publication = { before: Snapshot; after: Snapshot; revision: string }
function comparison(a: Snapshot, b: Snapshot) {
  const bucket = (arr: PublicCard[]) => {
    const counts = new Map<string, number>()
    return arr.map((c) => {
      const key = JSON.stringify([c.edition, c.title])
      const n = (counts.get(key) ?? 0) + 1
      counts.set(key, n)
      return [key + '#' + n, c] as const
    })
  }
  const before = new Map(bucket(a.cards)),
    after = new Map(bucket(b.cards))
  const plus: string[] = [],
    minus: string[] = [],
    changed: string[] = []
  for (const [k, c] of after) {
    const prev = before.get(k)
    if (!prev) plus.push(c.title)
    else if (JSON.stringify(prev) !== JSON.stringify(c)) changed.push(c.title)
  }
  for (const [k, c] of before) if (!after.has(k)) minus.push(c.title)
  return {
    plus,
    minus,
    changed,
    identity:
      a.name !== b.name ||
      a.bio !== b.bio ||
      a.label !== b.label ||
      JSON.stringify(a.badgeKeys) !== JSON.stringify(b.badgeKeys),
  }
}
function PublicationList({ title, data }: { title: string; data: Snapshot }) {
  const { t } = useApp()
  const p = translated(data, t)
  const [limit, more] = useState(40)
  return (
    <details className="explain" open={title === t('afterShare')}>
      <summary>
        {title} · {p.cards.length}
      </summary>
      <div role="region" aria-label={title} tabIndex={0} className="share-preview">
        <strong>
          {p.name} · {p.heading}
        </strong>
        {p.bio && <p>{p.bio}</p>}
        {p.badges.length > 0 && <p>{p.badges.join(' · ')}</p>}
        {p.cards.slice(0, limit).map((g, i) => (
          <p key={i}>
            {g.title}
            {g.review && (
              <>
                <br />
                <span className="muted">{g.review}</span>
              </>
            )}
          </p>
        ))}
        {limit < p.cards.length && (
          <button className="btn slim" onClick={() => more(limit + 40)}>
            {t('more')}
          </button>
        )}
      </div>
    </details>
  )
}
function RefreshShare({ s }: { s?: Share }) {
  const { acc, t, reload, toast, back } = useApp()
  const [view, show] = useState<Publication>()
  const [reviews, include] = useState(false)
  const [ids, select] = useState<number[]>([])
  const [busy, wait] = useState(false)
  const [error, warn] = useState('')
  const [version] = useState(acc.version)
  const sys = s?.scope.startsWith('sys-') ? s.scope.slice(4) : ''
  const active = isSystem(sys) ? sys : undefined
  const changed = view && comparison(view.before, view.after)
  const same = !!view && JSON.stringify(view.before) === JSON.stringify(view.after)
  const empty = s && s.scope !== 'profile' && !(active ? ids : listRows(acc, s.scope)).length
  async function send() {
    if (!s || busy || version !== acc.version) return
    wait(true)
    warn('')
    try {
      const result = await api<Publication>('/api/v1/shares/' + s.id + '/refresh', {
        version,
        reviews,
        ids,
        revision: view?.revision,
      })
      if (!view) show(result)
      else {
        await reload()
        back()
        toast(t('shareUpdated'))
      }
    } catch (e) {
      if (e instanceof Fault && [404, 409].includes(e.status)) {
        show(undefined)
        warn(t('shareStale'))
        await reload().catch(() => {})
      } else warn(t('error'))
    } finally {
      wait(false)
    }
  }
  return (
    <Modal
      heading={t('updateShare')}
      back
      footer={
        <>
          <button disabled={busy} className="btn" onClick={() => (view ? show(undefined) : back())}>
            {t(view ? 'edit' : 'cancel')}
          </button>
          <button
            disabled={!s || empty || same || busy || version !== acc.version}
            className="btn primary"
            onClick={send}
          >
            {t(busy ? 'loading' : view ? 'publishSameLink' : 'preview')}
          </button>
        </>
      }
    >
      <div className="form">
        {s && (
          <div className="notice">
            <b>
              {s.label || snapshotTitle({ kind: s.scope, label: s.label }, t)} · {t(s.audience)} {s.invite}
            </b>
            <p>{t('sameAudience')}</p>
          </div>
        )}
        {(!s || version !== acc.version || error) && <p role="alert">{error || t('shareStale')}</p>}
        {s && !view && (
          <>
            {active ? (
              <Picker
                items={owned(acc).filter((g) => has(g, active))}
                selected={ids}
                toggle={(i) => select(flip(ids, i))}
                sys={active}
              />
            ) : (
              <p>{t(empty ? 'noSelectionForShare' : 'chooseVisible')}</p>
            )}
            <label className="tick">
              <input type="checkbox" disabled={busy} checked={reviews} onChange={() => include(!reviews)} />
              {t('includeReviews')}
            </label>
          </>
        )}
        {view && changed && (
          <>
            <div role="status" className="restore-data">
              <b>
                {same
                  ? t('samePublication')
                  : t('shareCounts', changed.plus.length, changed.minus.length, changed.changed.length)}
              </b>
              {changed.identity && <span>{t('identityChanged')}</span>}
              {(
                [
                  ['+', changed.plus],
                  ['−', changed.minus],
                  ['↻', changed.changed],
                ] as const
              )
                .filter(([, arr]) => arr.length)
                .map(([k, arr]) => (
                  <p key={k}>
                    {k} {arr.slice(0, 8).join(' · ')}
                    {arr.length > 8 ? ' …' : ''}
                  </p>
                ))}
            </div>
            <PublicationList title={t('current')} data={view.before} />
            <PublicationList title={t('afterShare')} data={view.after} />
          </>
        )}
      </div>
    </Modal>
  )
}
