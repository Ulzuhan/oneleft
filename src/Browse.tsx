import { useMemo, useRef, useState } from 'react'
import {
  ArrowLeft,
  ArrowRight,
  Bookmark,
  Check,
  ChevronLeft,
  ChevronRight,
  ChevronsUpDown,
  Clock3,
  Disc3,
  Files,
  Gamepad2,
  Heart,
  Info,
  LockKeyhole,
  Monitor,
  Plus,
  Pin,
  Share2,
  SlidersHorizontal,
  Star,
  Trophy,
} from 'lucide-react'
import { InventoryTools } from './Inventory'
import { PlatformPicker } from './PlatformPicker'
import { Hardware, MedalArt } from './Art'
import { OneLeftMark } from './Brand'
import { story } from './Game'
import { QuickWish } from './GiftEditors'
import {
  Choice,
  Cover,
  Empty,
  Field,
  Grid,
  PageTop,
  Progress,
  RangePicker,
  SearchInput,
  badgeTitle,
  dateFmt,
  locale,
  matchGame,
  money,
  useApp,
} from './context'
import {
  type Account,
  type System,
  type Game,
  badges,
  cardById,
  formatCount,
  focusSystem,
  collected,
  platformTotals,
  findPlatforms,
  genres,
  hardware,
  has,
  isSystem,
  only,
  owned,
  sets,
  states,
  systems,
  unlocked,
  won,
} from './library'
import { type CSSProperties } from 'react'
export function Feature() {
  const { acc, t, navigate } = useApp()
  const sys = focusSystem(acc)
  if (!sys)
    return (
      <button className="challenge shelf-start" onClick={() => navigate({ page: 'systems' })}>
        <span className="challenge-label">
          <Gamepad2 />
          {t('systems')}
        </span>
        <span className="challenge-title">{t('exploreAll')}</span>
        <span className="challenge-go">
          {t('toSystems')}
          <ArrowRight />
        </span>
      </button>
    )
  const set = sets(acc, sys),
    n = set.missing.length
  if (!set.max)
    return (
      <button
        className="challenge"
        style={{ '--hue': hardware(sys).a } as CSSProperties}
        onClick={() => navigate({ page: 'console', system: sys })}
      >
        <span className="challenge-label">
          <Gamepad2 />
          {t('myGames')}
        </span>
        <Hardware sys={sys} />
        <span className="challenge-title">{hardware(sys).name}</span>
        <span className="challenge-n">
          {t('owned')} <b>{platformTotals(acc).get(sys) || 0}</b>
        </span>
        <span className="challenge-go">
          {t('viewSystem')}
          <ArrowRight />
        </span>
      </button>
    )
  return (
    <button
      className={'challenge sys-' + sys}
      style={{ '--hue': hardware(sys).a } as CSSProperties}
      onClick={() => navigate({ page: 'console', system: sys, filter: n ? 'missing' : 'exclusives' })}
    >
      <span className="challenge-label">
        {n === 1 ? <OneLeftMark /> : <Trophy />}
        {t('catalogSample')}
      </span>
      <Hardware sys={sys} />
      <span className="challenge-title">{hardware(sys).name}</span>
      <span className="challenge-n">
        <span>{t('exclusives')}</span>
        <b>
          {set.n} <em>/ {set.max}</em>
        </b>
      </span>
      <Progress label={t('exclusives')} value={set.n} total={set.max} />
      <span className="challenge-go">
        {n === 1 ? t('missingGo1') : n ? t('missingGo') : t('complete')} <ArrowRight />
      </span>
    </button>
  )
}
export function Hero() {
  const { acc, t, open, mutate } = useApp()
  const [pos, setPos] = useState(0)
  const h = owned(acc)
    .filter((g) => g.state === 'playing' || g.fav)
    .slice(0, 5)
  const hero = h.length ? h : owned(acc).slice(0, 4)
  const g = hero[pos % hero.length]
  if (!g)
    return (
      <div className="features">
        <section className="feature start-shelf">
          <div className="scene" aria-hidden="true">
            <img src="/art/sol.webp" alt="" />
          </div>
          <div className="hero-info">
            <div className="eyebrow">{t('private')} · KaiCorp Account</div>
            <h2>{t('firstGame')}</h2>
            <div className="actions">
              <button className="btn white" onClick={() => open({ type: 'add' })}>
                <Plus />
                {t('addGame')}
              </button>
              <button className="btn glass" onClick={() => open({ type: 'steam' })}>
                Steam
              </button>
            </div>
          </div>
        </section>
        <Feature />
      </div>
    )
  const i = pos % hero.length
  return (
    <div className="features">
      <section aria-label={t('swipe')} className={'feature feat-' + g.art}>
        <div key={g.id} className="scene" aria-hidden="true">
          {g.art === 0 && !g.cover && g.id <= 1536 ? (
            <img alt="" src="/art/sol.webp" fetchPriority="high" />
          ) : (
            <Cover g={g} small />
          )}
        </div>
        <div className="hero-info">
          <div className="eyebrow">
            <i className={'state-dot ' + g.state} />
            {t(g.state)}
          </div>
          <h2
            className={g.name.length > 28 ? 'extended-title' : g.name.length > 14 ? 'multi-title' : ''}
            title={g.name}
          >
            {g.name}
          </h2>
          <div className="hero-meta">
            <span>{t(g.genre === 'unknown' ? 'noGenre' : g.genre)}</span>
            <i />
            <span>
              <Clock3 />
              {g.hrs} {t('hoursShort')}
            </span>
            <i />
            <span>{[...new Set(g.copies.map((c) => hardware(c.sys).short))].slice(0, 3).join(' + ')}</span>
          </div>
          <div className="actions">
            <button className="btn white" onClick={() => open({ type: 'detail', id: g.id })}>
              {t('view')} <ArrowRight />
            </button>
            <button
              className={'btn glass square' + (g.fav ? ' liked' : '')}
              aria-label={t(g.fav ? 'unfavor' : 'favor')}
              aria-pressed={g.fav}
              onClick={() =>
                mutate((v) => {
                  cardById(v, g.id)!.fav = !g.fav
                })
              }
            >
              <Heart fill={g.fav ? 'currentColor' : 'none'} />
            </button>
          </div>
        </div>
        {hero.length > 1 && (
          <div className="slide">
            <button aria-label={t('prev')} onClick={() => setPos((i - 1 + hero.length) % hero.length)}>
              <ChevronLeft />
            </button>
            <span>
              {i + 1} / {hero.length}
            </span>
            <button aria-label={t('next')} onClick={() => setPos((i + 1) % hero.length)}>
              <ChevronRight />
            </button>
          </div>
        )}
      </section>
      <Feature />
    </div>
  )
}
export function Library() {
  const { acc, t, num, open, route, navigate, lang } = useApp()
  const [query, setQ] = useState(''),
    [tab, setTab] = useState(route.filter || 'all'),
    [sys, setS] = useState('all'),
    [format, setFormat] = useState('all'),
    [genre, setG] = useState('all'),
    [sort, setSort] = useState('recent'),
    [exclusive, setEx] = useState(false),
    [show, setShow] = useState(false)
  const rows = useMemo(
    () =>
      owned(acc)
        .filter(
          (g) =>
            matchGame(g, query, acc) &&
            (tab === 'all' || (tab === 'favs' ? g.fav : tab === 'completed' ? won(g) : tab === g.state)) &&
            (!exclusive || only(g)) &&
            (genre === 'all' || g.genre === genre) &&
            g.copies.some(
              (c) => (sys === 'all' || sys === c.sys) && (format === 'all' || format === c.kind),
            ),
        )
        .sort((a, b) => {
          if (sort === 'alpha') return a.name.localeCompare(b.name, lang)
          if (sort === 'most') return b.hrs - a.hrs
          if (sort === 'best') return b.rating - a.rating
          if (sort === 'catalogued')
            return (
              Math.max(...b.copies.map((c) => c.added || 0)) -
              Math.max(...a.copies.map((c) => c.added || 0))
            )
          if (sort === 'latest')
            return b.copies
              .map((c) => c.date)
              .sort()
              .at(-1)!
              .localeCompare(
                a.copies
                  .map((c) => c.date)
                  .sort()
                  .at(-1)!,
              )
          return (b.touched || 0) - (a.touched || 0)
        }),
    [acc, tab, query, sys, genre, sort, format, lang, exclusive],
  )
  const reset = () => {
    setTab('all')
    setQ('')
    setFormat('all')
    setS('all')
    setG('all')
    setEx(false)
    setSort('recent')
  }
  const extra = [sys !== 'all', genre !== 'all', format !== 'all', sort !== 'recent', exclusive].filter(
    Boolean,
  ).length
  const searching = tab !== 'all' || !!query || extra > 0
  return (
    <>
      {!searching && <Hero />}
      <section className="library-section">
        <div className="section-row">
          <h1>
            {t('myGames')} <span className="number">{num(rows.length)}</span>
          </h1>
          <div className="lib-actions">
            <SearchInput v={query} change={setQ} />
            <button
              className="btn"
              aria-label={t('filters')}
              aria-expanded={show}
              onClick={() => setShow(!show)}
            >
              <SlidersHorizontal />
              <span className="s-hide">{t('filters')}</span>
              {extra > 0 && <b>{extra}</b>}
            </button>
            <button className="btn primary" onClick={() => open({ type: 'add' })}>
              <Plus />
              {t('add')}
            </button>
          </div>
        </div>
        {show && (
          <div className="filterbox">
            <PlatformPicker
              label
              value={sys}
              onPick={setS}
              onClear={() => setS('all')}
              allowed={[...platformTotals(acc).keys()]}
            />
            <Field label={t('format')}>
              <select value={format} onChange={(e) => setFormat(e.target.value)}>
                {['all', 'physical', 'digital'].map((s) => (
                  <option key={s} value={s}>
                    {t(s === 'all' ? 'allFormats' : s)}
                  </option>
                ))}
              </select>
            </Field>
            <Field label={t('genre')}>
              <select value={genre} onChange={(e) => setG(e.target.value)}>
                {['all', ...genres].map((s) => (
                  <option key={s} value={s}>
                    {t(s === 'all' ? 'allGenres' : s === 'unknown' ? 'noGenre' : s)}
                  </option>
                ))}
              </select>
            </Field>
            <Field label={t('status')}>
              <select value={tab} onChange={(e) => setTab(e.target.value)}>
                {['all', ...states, 'favs'].map((s) => (
                  <option key={s} value={s}>
                    {t(s === 'all' ? 'allStates' : s)}
                  </option>
                ))}
              </select>
            </Field>
            <Field label={t('order')}>
              <select value={sort} onChange={(e) => setSort(e.target.value)}>
                {['recent', 'catalogued', 'latest', 'alpha', 'best', 'most'].map((s) => (
                  <option value={s} key={s}>
                    {t(s)}
                  </option>
                ))}
              </select>
            </Field>
            <label className="tick">
              <input type="checkbox" checked={exclusive} onChange={() => setEx(!exclusive)} />
              {t('exclusiveFilter')}
            </label>
            <button className="quiet" onClick={reset}>
              {t('clear')}
            </button>
            <button className="btn slim" onClick={() => setShow(false)}>
              {t('apply')}
            </button>
          </div>
        )}
        <div className="navline">
          <div className="tags" role="group" aria-label={t('status')}>
            {['all', 'playing', 'pending', 'completed', 'favs'].map((z) => (
              <button key={z} aria-pressed={tab === z} onClick={() => setTab(z)}>
                {z === 'favs' && <Heart />}
                {t(['all', 'favs'].includes(z) ? z : z + 'Tab')}
              </button>
            ))}
          </div>
          <div className="side-actions">
            {searching ? (
              <button className="quiet" onClick={reset}>
                {t('clear')}
              </button>
            ) : (
              <button onClick={() => navigate({ page: 'systems' })} className="quiet">
                <Gamepad2 />
                {t('group')}
              </button>
            )}
            <button className="quiet" onClick={() => navigate({ page: 'lists' })}>
              <Bookmark />
              {t('myLists')}
            </button>
          </div>
        </div>
        {!rows.length && !searching ? (
          <Empty
            text={t('shelfHint')}
            action={
              <button className="btn" onClick={() => navigate({ page: 'systems' })}>
                {t('systems')}
                <ArrowRight />
              </button>
            }
          />
        ) : !rows.length ? (
          <Empty
            action={
              <button className="btn" onClick={reset}>
                {t('clear')}
              </button>
            }
          />
        ) : (
          <Grid
            key={[tab, sys, query, format, genre, sort, exclusive].join()}
            games={rows}
            sys={isSystem(sys) ? sys : undefined}
          />
        )}
      </section>
    </>
  )
}
export function Consoles() {
  const { acc, t, num, navigate, open } = useApp()
  const [query, search] = useState(''),
    [tab, switchTab] = useState('all'),
    [family, choose] = useState('all'),
    [limit, more] = useState(12)
  const totals = useMemo(() => platformTotals(acc), [acc])
  const goals = new Map(
    badges(acc)
      .filter((b) => b.type === 'set')
      .map((b) => [b.sys, b]),
  )
  const featured: System[] = [
    'sw2',
    'sw',
    'ps5',
    'xbox',
    'pc',
    'ps4',
    '3ds',
    'cube',
    'gba',
    'ps2',
    'snes',
    'md',
  ]
  const order = (sys: System) => (featured.includes(sys) ? featured.indexOf(sys) : featured.length)
  const rows = findPlatforms(query).filter(
    (s) =>
      (family === 'all' || s.family === family) &&
      (tab === 'all' || (tab === 'mine' ? totals.has(s.id) : goals.has(s.id))),
  )
  if (!query.trim())
    rows.sort((a, b) => Number(totals.has(b.id)) - Number(totals.has(a.id)) || order(a.id) - order(b.id))
  function clear() {
    search('')
    choose('all')
    switchTab('all')
    more(12)
  }
  return (
    <>
      <PageTop title={t('consolesTitle')} sub={t('libraryNote')}>
        <button className="btn" onClick={() => navigate({ page: 'awards' })}>
          <Trophy />
          {t('toAwards')}
        </button>
      </PageTop>
      <div className="platform-controls">
        <Choice
          label={t('systems')}
          value={tab}
          onChange={(v) => {
            switchTab(v)
            more(12)
          }}
          options={[
            ['all', t('allSystems') + ' · ' + systems.length],
            ['mine', t('onShelf') + ' · ' + totals.size],
            ['challenges', t('withGoals') + ' · ' + goals.size],
          ]}
        />
        <div className="platform-filters">
          <SearchInput
            hint={t('searchPlatforms')}
            v={query}
            change={(v) => {
              search(v)
              more(12)
            }}
          />
          <select
            aria-label={t('familyAll')}
            value={family}
            onChange={(e) => {
              choose(e.target.value)
              more(12)
            }}
          >
            <option value="all">{t('familyAll')}</option>
            {Array.from(new Set(systems.map((s) => s.family)))
              .sort()
              .map((name) => (
                <option key={name}>{name}</option>
              ))}
          </select>
        </div>
      </div>
      <div className="sr-only" role="status">
        {t('platformCount', rows.length, systems.length)}
      </div>
      {!rows.length && (
        <Empty
          text={t('noResults')}
          action={
            <button className="btn" onClick={clear}>
              {t('clear')}
            </button>
          }
        />
      )}
      <div className="machine-grid">
        {rows.slice(0, limit).map((s) => {
          const count = totals.get(s.id) ?? 0,
            group = goals.get(s.id)
          return (
            <article key={s.id} className="machine" style={{ '--hue': s.a } as CSSProperties}>
              <button className="machine-link" onClick={() => navigate({ page: 'console', system: s.id })}>
                <div className="hardware-img">
                  <Hardware sys={s.id} />
                </div>
                <div className="machine-data">
                  <p className="eyebrow">
                    {s.family} · {t('gameTotal', num(count))}
                  </p>
                  <h2>
                    {s.name}
                    <ChevronRight />
                  </h2>
                </div>
              </button>
              {group ? (
                <button
                  className="machine-meter"
                  onClick={() => navigate({ page: 'console', system: s.id, filter: 'exclusives' })}
                >
                  <span className="apart">
                    <span>
                      <Trophy />
                      {t('exclusives')}
                    </span>
                    <b>
                      {group.n} / {group.max}
                    </b>
                  </span>
                  <Progress value={group.n} total={group.max} label={t('exclusives')} fill={s.a} />
                </button>
              ) : (
                <button
                  className="machine-meter machine-add"
                  aria-label={t('systemAdd', s.name)}
                  onClick={() => open({ type: 'add', sys: s.id })}
                >
                  <Plus />
                  {t('addGame')}
                </button>
              )}
            </article>
          )
        })}
      </div>
      {rows.length > limit && (
        <div className="platform-more">
          <button className="btn" onClick={() => more((n) => n + 12)}>
            {t('more')} · {num(limit)} / {num(rows.length)} <ChevronRight />
          </button>
        </div>
      )}
      <Rules />
    </>
  )
}
export function Rules() {
  const { t, session } = useApp()
  return (
    <details className="explain">
      <summary>
        <Info />
        {t('artExplain')}
      </summary>
      <p>{t('rule')}</p>
      <p>{t('rule2')}</p>
      <p>{t('setsOwnership')}</p>
      <p>{t('releaseNote', session.release)}</p>
      <div className="source-links">
        <a href="https://www.nintendo.com/au/pokemon/" target="_blank" rel="noreferrer">
          Pokémon · Nintendo ↗
        </a>
        <a
          href="https://github.com/Ulzuhan/oneleft/blob/main/docs/DATOS.md#retos-de-exclusivos"
          target="_blank"
          rel="noreferrer"
        >
          {t('reviewedSet')} ↗
        </a>
        {Object.entries({
          sw: 'Nintendo_Switch',
          sw2: 'Nintendo_Switch_2',
          ps5: 'PlayStation_5',
          ps4: 'PlayStation_4',
          '3ds': 'Nintendo_3DS',
          cube: 'GameCube',
          gba: 'Game_Boy_Advance',
          ds: 'Nintendo_DS',
          wii: 'Wii',
          ps3: 'PlayStation_3',
        }).map(([id, name]) => (
          <a
            key={id}
            href={'https://en.wikipedia.org/wiki/Category:' + name + '-only_games'}
            target="_blank"
            rel="noreferrer"
          >
            {hardware(id as System).short} ↗
          </a>
        ))}
      </div>
    </details>
  )
}
function LastTitle({ sys, physical, game }: { sys: System; physical: boolean; game: Game }) {
  const { acc, t, open } = useApp()
  const badge = badges(acc).find((b) => b.sys === sys && b.type === (physical ? 'physical' : 'set'))!
  const info = () => open({ type: 'detail', id: game.id, sys, physical })
  const digital = collected(game, sys)
  return (
    <article className="last-game">
      <button className="last-cover" onClick={info} aria-label={t('view') + ' · ' + game.name}>
        <Cover g={game} />
      </button>
      <div className="last-data">
        <span className="eyebrow">{t('closeToBadge')}</span>
        <h2>{game.name}</h2>
        <p className="mini">
          {t(game.genre)} · {game.studio} · {game.year}
        </p>
        <p>{story(game, t)}</p>
        <div className="actions">
          <button
            className="btn primary"
            onClick={() => open({ type: 'copy', id: game.id, sys, physical })}
          >
            <Plus />
            {t(physical ? 'addPhysical' : 'addTo')}
          </button>
          <QuickWish game={game} sys={sys} physical={physical} />
          <button className="quiet" onClick={info}>
            {t('view')}
            <ArrowRight />
          </button>
        </div>
      </div>
      <section className="reward">
        <MedalArt b={badge} />
        <div>
          <span className="mini">{t('reward')}</span>
          <h3>{t(physical ? 'badgePhysical' : 'badgeSet')}</h3>
          <p className="mini">
            {t(
              has(game, sys) && !digital
                ? 'setsOwnership'
                : digital
                  ? 'physicalRequired'
                  : physical
                    ? 'physicalOnlyCount'
                    : 'allFormatsCount',
            )}
          </p>
        </div>
      </section>
    </article>
  )
}
import { CatalogReview } from './CatalogReview'
export function Console() {
  const { acc, t, navigate, route, num, open, mutate } = useApp()
  const [query, setQ] = useState('')
  const sys = route.system || 'sw',
    box = hardware(sys)
  const physical = !!route.phys
  const group = sets(acc, sys, physical)
  const tab = group.max && route.filter ? route.filter : 'all'
  const systemGames = acc.games.filter((g) => has(g, sys, physical))
  const list =
    tab === 'missing'
      ? group.missing
      : tab === 'exclusives'
        ? [...group.all].sort(
            (a, b) => Number(collected(a, sys, physical)) - Number(collected(b, sys, physical)),
          )
        : systemGames
  const rows = list.filter((g) => matchGame(g, query, acc))
  const finalSlot = tab === 'missing' && list.length === 1
  const done = group.max > 0 && tab === 'missing' && !list.length
  function change(filter: string, phys = physical) {
    setQ('')
    navigate({ page: 'console', system: sys, filter, phys }, true)
  }
  return (
    <>
      <div className="section-row pre">
        <button className="quiet" onClick={() => navigate({ page: 'systems' })}>
          <ArrowLeft />
          {t('systems')}
        </button>
        <PlatformPicker
          value={sys}
          onPick={(id) => {
            setQ('')
            navigate({ ...route, system: id })
          }}
        />
      </div>
      <section className="console-hero" style={{ '--hue': box.a } as CSSProperties}>
        <div>
          <div className="eyebrow">
            <Trophy />
            {t(group.max ? 'reviewedSet' : 'library')}
          </div>
          <h1>{box.name}</h1>
          <button
            className="quiet focus-goal"
            aria-pressed={acc.focus === sys}
            onClick={() =>
              mutate((a) => {
                a.focus = acc.focus === sys ? '' : sys
              }, t('saved'))
            }
          >
            <Pin />
            {t(acc.focus === sys ? 'autoFocusGoal' : 'pinGoal')}
          </button>
          {group.max ? (
            <>
              <div className="apart">
                <span>{t(physical ? 'badgePhysical' : 'exclusives')}</span>
                <strong>
                  {group.n} / {group.max}
                </strong>
              </div>
              <Progress label={t('exclusives')} value={group.n} total={group.max} fill={box.a} />
              <div className="apart mini">
                <span>
                  {group.missing.length
                    ? group.missing.length === 1
                      ? t('missingOne')
                      : t('missingN', group.missing.length)
                    : t('complete')}
                </span>
                <span>{Math.round((group.n * 100) / group.max)}%</span>
              </div>
            </>
          ) : (
            <p className="muted">{t('noSelection')}</p>
          )}
        </div>
        <Hardware sys={sys} />
      </section>
      <CatalogReview key={sys} sys={sys} />
      <div className="navline switch-filters">
        <Choice
          label={t('collection')}
          value={tab}
          onChange={(k) => change(k)}
          options={
            !group.max
              ? [['all', t('owned') + ' ' + num(systemGames.length)]]
              : [
                  ['all', t('owned') + ' ' + num(systemGames.length)],
                  ['exclusives', t('exclusives') + ' ' + group.max],
                  [
                    'missing',
                    t(group.missing.length === 1 ? 'absent' : 'missing') + ' ' + group.missing.length,
                  ],
                ]
          }
        />
        <Choice
          label={t('goal')}
          value={physical ? 'physical' : 'all'}
          onChange={(k) => change(tab, k === 'physical')}
          options={[
            ['all', t('anyCopy')],
            ['physical', t('physicalGames')],
          ]}
        />
      </div>
      {!finalSlot && !done && (
        <div className="section-row system-info">
          <div>
            <h2>{t(tab === 'all' ? 'myGames' : 'exclusivesOf', box.name)}</h2>
            <div className="muted mini">
              {tab === 'all' ? '' : t('catalogSample') + ' · '}
              {t('shown', num(rows.length), num(list.length))}
            </div>
          </div>
          <div className="actions">
            <SearchInput v={query} change={setQ} />
            {tab === 'all' && list.length > 0 && (
              <button className="btn primary" onClick={() => open({ type: 'add', sys, physical })}>
                <Plus />
                {t('add')}
              </button>
            )}
            {tab !== 'missing' && list.some((g) => has(g, sys, physical)) && (
              <button
                className="btn"
                onClick={() =>
                  open({
                    type: 'pickSystem',
                    sys,
                    physical,
                    ids: list.filter((g) => has(g, sys, physical)).map((g) => g.id),
                  })
                }
              >
                <Share2 />
                {t('forFriends')}
              </button>
            )}
          </div>
        </div>
      )}
      {finalSlot ? (
        <LastTitle sys={sys} physical={physical} game={list[0]} />
      ) : done ? (
        <div className="empty finish-box">
          <MedalArt
            b={badges(acc).find((b) => b.sys === sys && b.type === (physical ? 'physical' : 'set'))!}
          />
          <h3>{t('unlockedNow')}</h3>
          <div className="actions">
            <button className="btn" onClick={() => change('exclusives')}>
              {t('exclusives')}
            </button>
            <button className="btn primary" onClick={() => navigate({ page: 'awards' })}>
              <Trophy />
              {t('toAwards')}
            </button>
          </div>
        </div>
      ) : rows.length ? (
        <Grid
          key={sys + tab + query + physical}
          games={rows}
          mode={tab === 'all' ? 'normal' : 'set'}
          action={(g) =>
            tab !== 'all' && !collected(g, sys, physical) ? (
              <QuickWish compact key={sys + physical + g.id} game={g} sys={sys} physical={physical} />
            ) : null
          }
          sys={sys}
          phys={physical}
        />
      ) : (
        <Empty
          text={query ? t('noResults') : tab === 'missing' ? t('allDone') : t('nothing')}
          action={
            <button
              className="btn"
              onClick={() => (query ? setQ('') : open({ type: 'add', sys, physical }))}
            >
              {t(query ? 'clear' : 'addGame')}
            </button>
          }
        />
      )}
      <Rules />
    </>
  )
}
export function Awards() {
  const { t, acc, navigate, open, lang } = useApp()
  const [filter, set] = useState('all'),
    all = badges(acc),
    done = all.filter(unlocked)
  const rows = all.filter((b) => filter === 'all' || unlocked(b) === (filter === 'won'))
  return (
    <>
      <PageTop title={t('trophies')} sub={t('earned') + ' · ' + done.length + ' / ' + all.length}>
        <button className="btn" onClick={() => open({ type: 'badges' })}>
          <Star />
          {t('pickBadges')}
        </button>
      </PageTop>
      <div className="award-intro">
        <Choice
          label={t('status')}
          value={filter}
          onChange={set}
          options={[
            ['all', t('all')],
            ['won', t('won')],
            ['locked', t('locked')],
          ]}
        />
        <p className="mini muted">{t('awardNote')}</p>
      </div>
      {Object.keys(acc.milestones || {}).length > 0 && (
        <details className="explain milestone-history">
          <summary>
            <Trophy />
            {t('milestoneHistory')} · {Object.keys(acc.milestones || {}).length}
          </summary>
          <p>{t('milestoneHint')}</p>
          {Object.entries(acc.milestones || {})
            .sort((a, b) => b[1].at - a[1].at)
            .map(([key, m]) => {
              const b = all.find((b) => b.key === key)
              if (!b) return null
              const when = m.previous
                ? t('beforeUpdate')
                : new Intl.DateTimeFormat(locale(lang), { dateStyle: 'medium' }).format(m.at * 1000)
              return (
                <div className="milestone-entry" key={key}>
                  <strong>{badgeTitle(b, t)}</strong>
                  <span>
                    {when} · {m.target}/{m.target}
                    {b.sys ? ' · ' + m.selection : ''}
                  </span>
                  {b.max !== m.target && <p className="mini">{t('changedSelection', m.target, b.max)}</p>}
                  {!unlocked(b) && <p className="mini">{t('currentGoal', b.n, b.max)}</p>}
                </div>
              )
            })}
        </details>
      )}
      <div className="awards-grid">
        {rows.map((b) => {
          const ok = unlocked(b)
          return (
            <button
              key={b.key}
              className={'a-item ' + (ok ? 'achieved' : '')}
              onClick={() =>
                b.sys
                  ? navigate({
                      page: 'console',
                      system: b.sys,
                      phys: b.type === 'physical',
                      filter: ok ? 'exclusives' : 'missing',
                    })
                  : open({ type: 'badge', badge: b.key })
              }
              title={badgeTitle(b, t) + ' · ' + t(ok ? 'won' : 'locked')}
            >
              <MedalArt b={b} />
              <div className="a-details">
                <div className="eyebrow">{b.sys ? hardware(b.sys).name : t('collection')}</div>
                <h3>
                  {t(b.type === 'set' ? 'badgeSet' : b.type === 'physical' ? 'badgePhysical' : b.type)}
                </h3>
                {ok ? (
                  <span className="success">
                    <Check />
                    {t('won')}
                  </span>
                ) : (
                  <div className="level">
                    <Progress value={b.n} total={b.max} label={t('progress')} />
                    <span>
                      {b.n}/{b.max}
                    </span>
                  </div>
                )}
              </div>
              <ChevronRight />
            </button>
          )
        })}
      </div>
      <Rules />
    </>
  )
}
export function inventory(a: Account) {
  return a.games.flatMap((g) => g.copies.map((c) => ({ g, c })))
}
type Row = ReturnType<typeof inventory>[number]
export function Ledger() {
  const { acc, lang, t, num, open } = useApp()
  const [q, setQ] = useState(''),
    [sys, system] = useState('all'),
    [fm, format] = useState('all'),
    [n, limit] = useState(40),
    [order, sort] = useState('default')
  const jumpTo = useRef<HTMLDivElement>(null)
  const [start, setStart] = useState(0)
  function jump(i: number) {
    setStart(i)
    limit(40)
    requestAnimationFrame(() => {
      jumpTo.current?.scrollIntoView({ block: 'start' })
      jumpTo.current?.querySelector<HTMLButtonElement>('.record')?.focus({ preventScroll: true })
    })
  }
  const cols = ['game', 'platform', 'format', 'shop', 'date', 'price'] as const
  const get = ({ g, c }: Row, k: string) =>
    k === 'game'
      ? g.name
      : k === 'platform'
        ? hardware(c.sys).name
        : k === 'format'
          ? t(c.kind)
          : k === 'shop'
            ? c.store
            : k === 'date'
              ? c.date
              : c.price
  const rows = inventory(acc).filter(
    ({ g, c }) =>
      matchGame(g, q, acc) && (fm === 'all' || c.kind === fm) && (sys === 'all' || c.sys === sys),
  )
  if (order !== 'default')
    rows.sort((a, b) => {
      const key = order.replace('-', '')
      return (
        (order.startsWith('-') ? -1 : 1) *
        (key === 'price'
          ? Number(a.c.price) - Number(b.c.price)
          : get(a, key).localeCompare(get(b, key), lang))
      )
    })
  const offset = start < rows.length ? start : 0
  function exportRows() {
    const cell = (x: string) => '"' + (/^[\s]*[=+\-@]/.test(x) ? "'" : '') + x.replaceAll('"', '""') + '"'
    const exportCols = [
      ...cols,
      'edition',
      'condition',
      'addedOn',
      'itemRegion',
      'itemLanguage',
      'itemCode',
      'itemMedium',
      'itemAccess',
      'itemSeal',
      'itemBox',
      'itemManual',
    ]
    const content = [
      exportCols.map((k) => t(k)),
      ...rows.map((row) => [
        ...cols.map((k) => get(row, k)),
        row.c.edition || t('standard'),
        row.c.kind === 'physical' && row.c.condition ? t(row.c.condition) : '',
        row.c.added ? new Date(row.c.added * 1000).toISOString().slice(0, 10) : '',
        row.c.region || '',
        row.c.boxLanguage || '',
        row.c.barcode || '',
        ...(['medium', 'access', 'seal', 'box', 'manual'] as const).map((key) =>
          row.c[key] ? t('item_' + row.c[key]) : '',
        ),
      ]),
    ]
      .map((r) => r.map(cell).join(';'))
      .join('\r\n')
    const a = document.createElement('a')
    a.href = URL.createObjectURL(new Blob(['\uFEFF', content], { type: 'text/csv;charset=utf-8' }))
    a.download = 'OneLeft-' + t('ledger') + '.csv'
    a.click()
    setTimeout(() => URL.revokeObjectURL(a.href), 1000)
  }
  return (
    <>
      <PageTop
        title={t('ledger')}
        sub={
          <>
            <LockKeyhole />
            {t('you')} · {t('inventorySub', num(owned(acc).length), num(formatCount(acc)))}
          </>
        }
      >
        <button
          className="btn"
          onClick={() => open({ type: 'files', csv: rows.length ? exportRows : undefined })}
        >
          <Files />
          {t('fileMenu')}
        </button>
        <button className="btn primary" onClick={() => open({ type: 'add' })}>
          <Plus />
          {t('add')}
        </button>
      </PageTop>
      <InventoryTools />
      <div className="ledger-tools">
        <Choice
          label={t('format')}
          value={fm}
          onChange={(v) => {
            format(v)
            limit(40)
            setStart(0)
          }}
          options={[
            ['all', t('all')],
            ['physical', t('physical')],
            ['digital', t('digital')],
          ]}
        />
        <PlatformPicker
          value={sys}
          allowed={[...platformTotals(acc).keys()]}
          onPick={(id) => {
            system(id)
            limit(40)
            setStart(0)
          }}
          onClear={() => {
            system('all')
            limit(40)
            setStart(0)
          }}
        />
        <SearchInput
          v={q}
          change={(v) => {
            setQ(v)
            limit(40)
            setStart(0)
          }}
        />
      </div>
      {rows.length ? (
        <>
          <div className="ledger-table" ref={jumpTo}>
            <div className="ledger-row table-top">
              {cols.map((k) => (
                <button
                  key={k}
                  className={'col-' + k}
                  onClick={() => {
                    setStart(0)
                    limit(40)
                    sort(order === k ? '-' + k : k)
                  }}
                >
                  {t(k)}
                  {order.replace('-', '') === k ? order.startsWith('-') ? '↓' : '↑' : <ChevronsUpDown />}
                </button>
              ))}
            </div>
            {rows.slice(offset, offset + n).map(({ g, c }) => (
              <button
                className="ledger-row record"
                key={g.id + '/' + c.id}
                onClick={() => open({ type: 'copy', copy: c.id, id: g.id })}
              >
                <span className="entry col-game">
                  <Cover g={g} small />
                  <span>
                    <strong>{g.name}</strong>
                    <small
                      className={
                        c.edition || c.region || c.medium || c.access || c.boxLanguage ? 'edition-info' : ''
                      }
                    >
                      {[
                        c.edition,
                        c.region,
                        c.medium ? t('item_' + c.medium) : '',
                        c.access ? t('item_' + c.access) : '',
                        c.boxLanguage,
                      ]
                        .filter(Boolean)
                        .join(' · ') || t('standard')}
                    </small>
                    <span className="mini-platform">
                      {hardware(c.sys).short} · {t(c.kind)}
                      {c.store ? ' · ' + c.store : ''}
                    </span>
                  </span>
                </span>
                <span className="col-platform">{hardware(c.sys).name}</span>
                <span className="col-format">
                  {c.kind === 'physical' ? <Disc3 /> : <Monitor />}
                  {t(c.kind)}
                </span>
                <span className="col-shop">{c.store || '—'}</span>
                <span className="col-date">{dateFmt(c.date, lang)}</span>
                <strong className="col-price">{money(c.price, lang)}</strong>
                <ChevronRight />
              </button>
            ))}
          </div>
          <div className="more">
            <RangePicker go={jump} offset={offset} total={rows.length} step={40} end={offset + n} />
            {rows.length > offset + n && (
              <button className="btn" onClick={() => limit(n + 40)}>
                {t('moreCopies')}
              </button>
            )}
          </div>
        </>
      ) : (
        <Empty />
      )}
    </>
  )
}
