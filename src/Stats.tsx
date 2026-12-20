import { PlatformPicker } from './PlatformPicker'
import { useState } from 'react'
import { ChevronRight, Clock3, Disc3, Star, Trophy, Wallet } from 'lucide-react'
import { PageTop, locale, money, Progress, useApp, Cover } from './context'
import { type System, owned, platformTotals, won, states, systems } from './library'
import { inventory } from './Browse'
export function Stats() {
  const { t, acc, num, lang, navigate, open } = useApp()
  const rows = inventory(acc),
    shelf = owned(acc)
  const [year, choose] = useState(new Date().getFullYear()),
    [sys, system] = useState<System | 'all'>('all')
  const priced = rows.filter((r) => r.c.price !== '')
  const undated = rows.filter((r) => !r.c.date)
  const years = Array.from(
    new Set([
      new Date().getFullYear(),
      ...rows.map((r) => Number(r.c.date.slice(0, 4))).filter((n) => n > 0),
    ]),
  ).sort((a, b) => b - a)
  const copies = rows.filter((r) => r.c.date.startsWith(year + '-') && (sys === 'all' || r.c.sys === sys))
  const months = Array.from({ length: 12 }, (_, i) => ({
    name: new Intl.DateTimeFormat(locale(lang), { month: 'short' })
      .format(new Date(year, i, 10))
      .replace('.', ''),
    n: copies.filter((r) => Number(r.c.date.slice(5, 7)) === i + 1).length,
  }))
  const max = Math.max(1, ...months.map((m) => m.n))
  const byStatus = states.map((st, i) => ({
    name: t(st),
    color: ['#62b6fd', '#9a88ff', '#48c8a4', '#f2a35c', '#f0cc72', '#a0acbf'][i],
    n: shelf.filter((g) => g.state === st).length,
    k: st,
  }))
  const total = shelf.length || 1
  let off = 0
  const stops = byStatus
    .map((s) => {
      const start = off
      off += (s.n / total) * 100
      return s.color + ' ' + start + '% ' + off + '%'
    })
    .join(', ')
  const rated = shelf.filter((g) => g.rating > 0)
  const totals = platformTotals(acc)
  const systemsCount = systems
    .map((s) => ({ ...s, n: totals.get(s.id) ?? 0 }))
    .filter((s) => s.n > 0)
    .sort((a, b) => b.n - a.n)
  return (
    <>
      <PageTop title={t('stats')} sub={t('inventorySub', num(shelf.length), num(rows.length))}>
        <button className="btn" onClick={() => navigate({ page: 'awards' })}>
          <Trophy />
          {t('toAwards')}
        </button>
      </PageTop>
      <div className="stats-kpis">
        {[
          [<Clock3 />, t('totalHours'), num(shelf.reduce((n, r) => n + r.hrs, 0)) + ' ' + t('hoursShort')],
          [
            <Star />,
            t('avg'),
            rated.length ? num(rated.reduce((n, g) => n + g.rating, 0) / rated.length) + ' / 10' : '—',
          ],
          [<Disc3 />, t('physical'), num(rows.filter((r) => r.c.kind === 'physical').length)],
          [
            <Wallet />,
            t('spent'),
            money(priced.length ? priced.reduce((n, r) => n + Number(r.c.price), 0) : '', lang),
          ],
        ].map(([icon, label, value], i) => (
          <div key={i} className="metric">
            <span>
              {icon}
              {label}
            </span>
            <b>{value}</b>
          </div>
        ))}
      </div>
      {rows.length > 0 && (undated.length > 0 || priced.length < rows.length) && (
        <p className="data-coverage">
          {t('statsCoverage', num(undated.length), num(priced.length), num(rows.length))}
        </p>
      )}
      <div className="charts">
        <section className="panel">
          <h2>{t('byState')}</h2>
          <div className="donut-body">
            <div className="ring" style={{ background: 'conic-gradient(' + stops + ')' }}>
              <div>
                <b>{Math.round((shelf.filter(won).length / total) * 100)}%</b>
                <small>{t('completedTab')}</small>
              </div>
            </div>
            <div className="chart-legend">
              {byStatus.map((s) => (
                <button key={s.k} onClick={() => navigate({ page: 'library', filter: s.k })}>
                  <i style={{ background: s.color }} />
                  {s.name} <b>{num(s.n)}</b>
                </button>
              ))}
            </div>
          </div>
        </section>
        <section className="panel">
          <h2>{t('perSystem')}</h2>
          {!systemsCount.length && <p className="muted">{t('nothing')}</p>}
          <div className="system-bars">
            {systemsCount.map((s) => (
              <button key={s.id} onClick={() => navigate({ page: 'console', system: s.id })}>
                <span>{s.name}</span>
                <Progress value={s.n} total={systemsCount[0].n} fill={s.a} label={s.name} />
                <b>{num(s.n)}</b>
              </button>
            ))}
          </div>
        </section>
        <section className="panel trend">
          <div className="section-row">
            <div>
              <h2>{t('trend')}</h2>
              <p className="mini muted">{t('yearTotal', num(copies.length), year)}</p>
            </div>
            <div className="actions">
              <PlatformPicker
                value={sys}
                onPick={system}
                onClear={() => system('all')}
                allowed={[...totals.keys()]}
              />
              <select
                aria-label={t('calendar')}
                value={year}
                onChange={(e) => choose(Number(e.target.value))}
              >
                {years.map((y) => (
                  <option key={y}>{y}</option>
                ))}
              </select>
            </div>
          </div>
          <div className="months">
            {months.map((m) => (
              <div key={m.name}>
                <b>{m.n}</b>
                <i style={{ height: (110 * m.n) / max + 'px' }} />
                <span>{m.name}</span>
              </div>
            ))}
          </div>
        </section>
      </div>
      <h2 className="subsection">{t('most')}</h2>
      <div className="list-tiles">
        {shelf
          .sort((a, b) => b.hrs - a.hrs)
          .slice(0, 4)
          .map((g) => (
            <button key={g.id} onClick={() => open({ type: 'detail', id: g.id })} className="entry panel">
              <Cover g={g} small />
              <span>
                <strong>{g.name}</strong>
                <small>
                  {num(g.hrs)} {t('hoursShort')}
                </small>
              </span>
              <ChevronRight className="last" />
            </button>
          ))}
      </div>
      <p className="muted mini padded">
        {t('spentNote')} {t('libraryNote')}
      </p>
    </>
  )
}
