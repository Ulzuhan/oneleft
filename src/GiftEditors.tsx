import { useMemo, useState, type FormEvent } from 'react'
import { Bookmark, Check, ChevronDown, CircleHelp, Star, Trash2 } from 'lucide-react'
import { useApp } from './context'
import { api, Fault } from './api'
import { PlatformPicker } from './PlatformPicker'
import { Lookup } from './Lookup'
import { type Game, type System, norm } from './library'
import { GiftModal } from './GiftPublic'
import {
  type Edition,
  type Audience,
  type Offer,
  type Wish,
  type OfferInput,
  type Update,
  type GiftData,
  indexOwned,
  fullEdition,
  bandText,
  editionOf,
  forShelf,
  parseAmount,
  sameTitle,
  wishFromGame,
  dayText,
  compatible,
} from './gifts'
export const visibility = (a: Audience) =>
  a === 'private' ? 'gxPrivate' : a === 'family' ? 'gxFamily' : 'gxPublic'
export function QuickWish({
  game,
  sys,
  physical,
  compact = false,
}: {
  game: Game
  sys: System
  physical: boolean
  compact?: boolean
}) {
  const { t, toast, navigate } = useApp(),
    [added, mark] = useState(false),
    [busy, pending] = useState(false)
  const label = t(added ? 'gxGoWishes' : 'gxQuickWish') + ' · ' + game.name
  async function add() {
    if (added) {
      navigate({ page: 'gifts' })
      return
    }
    pending(true)
    try {
      const data = await api<GiftData>('/api/v1/gifts')
      const wish = wishFromGame(game, sys, physical)
      const exists = data.shelf.wishes.some(
        (w) => !w.complete && w.sys === sys && sameTitle(w, wish) && (!physical || w.kind === 'physical'),
      )
      if (!exists) await api('/api/v1/gifts', { ...forShelf(data), action: 'wish', wish })
      mark(true)
      toast(t(exists ? 'gxExisting' : 'gxQuickDone'))
    } catch (e) {
      toast(t(e instanceof Fault && e.status === 409 ? 'gxStale' : 'error'))
    } finally {
      pending(false)
    }
  }
  return (
    <button
      type="button"
      className={compact ? 'heart gx-quick' + (added ? ' liked' : '') : 'btn'}
      disabled={busy}
      aria-label={label}
      title={label}
      onClick={add}
    >
      {added ? <Check /> : <Bookmark />}
      {!compact && t(added ? 'gxGoWishes' : 'gxQuickWish')}
    </button>
  )
}
export function AudienceChoice({
  value,
  set,
  limit = 'public',
}: {
  value: Audience
  set: (v: Audience) => void
  limit?: Audience
}) {
  const { t } = useApp()
  return (
    <label className="gx-field">
      {t('gxVisibility')}
      <select value={value} onChange={(e) => set(e.target.value as Audience)}>
        <option value="private">{t('gxPrivate')}</option>
        {limit !== 'private' && <option value="family">{t('gxFamily')}</option>}
        {limit === 'public' && <option value="public">{t('gxPublic')}</option>}
      </select>
    </label>
  )
}
function EditionForm({
  value: v,
  change,
  listing = false,
}: {
  value: Edition
  change: (a: Partial<Edition>) => void
  listing?: boolean
}) {
  const { t, acc } = useApp()
  const [lookup, expand] = useState(false)
  const [details, toggle] = useState(
    !!(v.edition || v.medium || v.box || v.region || v.barcode || v.boxLanguage || v.condition),
  )
  const local =
    lookup && norm(v.title).length >= 2
      ? acc.games.filter((g) => norm(g.name).includes(norm(v.title))).slice(0, 4)
      : []
  const choose = (g: Game) => {
    change({
      title: g.name,
      wikidata: g.wikidata,
      art: g.art,
      sys: v.sys || (g.platforms.length === 1 ? g.platforms[0] : undefined),
    })
    expand(false)
  }
  function kind(next: Edition['kind']) {
    const rest =
      next !== 'physical'
        ? {
            medium: undefined,
            box: undefined,
            boxLanguage: undefined,
            condition: undefined,
            barcode: undefined,
          }
        : {}
    change({ kind: next, ...rest })
  }
  return (
    <>
      <label className="gx-field">
        {t('title')}
        <input
          data-autofocus
          autoComplete="off"
          value={v.title}
          maxLength={240}
          required
          onChange={(e) => {
            change({ title: e.target.value, wikidata: undefined, art: 0 })
            expand(true)
          }}
        />
      </label>
      {lookup && norm(v.title).length >= 2 && (
        <div className="gx-look">
          {local.map((g) => (
            <button type="button" className="quiet" key={g.id} onClick={() => choose(g)}>
              {g.name} · {g.year || t('library')}
            </button>
          ))}
          <Lookup query={v.title} system={v.sys} onPick={choose} />
          <button type="button" className="quiet" onClick={() => expand(false)}>
            <Check />
            {t('gxManual')}
          </button>
        </div>
      )}
      <div className="gx-pair">
        <PlatformPicker
          label
          value={v.sys}
          onClear={() => change({ sys: undefined })}
          onPick={(sys) => change({ sys })}
        />
        <label className="gx-field">
          {t('format')}
          <select
            value={v.kind || ''}
            onChange={(e) => kind((e.target.value as Edition['kind']) || undefined)}
          >
            <option value="">{t('gxAnyFormat')}</option>
            <option value="physical">{t('physical')}</option>
            <option value="digital">{t('digital')}</option>
          </select>
        </label>
      </div>
      <details className="gx-details" open={details} onToggle={(e) => toggle(e.currentTarget.open)}>
        <summary>
          {t('gxEditionPreferences')}
          <ChevronDown />
        </summary>
        <div className="gx-pair">
          <label className="gx-field">
            {t('edition')}
            <input
              maxLength={100}
              value={v.edition || ''}
              onChange={(e) => change({ edition: e.target.value })}
            />
          </label>
          <label className="gx-field">
            {t('gxRegion')}
            <input
              maxLength={40}
              value={v.region || ''}
              placeholder="PAL · EU"
              onChange={(e) => change({ region: e.target.value })}
            />
          </label>
          {v.kind === 'physical' && (
            <>
              {(['medium', 'box'] as const).map((field) => (
                <label key={field} className="gx-field">
                  {t(field === 'medium' ? 'gxMedium' : 'gxBox')}
                  <select value={v[field] || ''} onChange={(e) => change({ [field]: e.target.value })}>
                    <option value="">{t('gxUnspecified')}</option>
                    {(field === 'medium'
                      ? ['cartridge', 'disc', 'keyCard', 'code', 'other']
                      : ['yes', 'no', 'na']
                    ).map((k) => (
                      <option value={k} key={k}>
                        {t('item_' + k)}
                      </option>
                    ))}
                  </select>
                </label>
              ))}
              <label className="gx-field">
                {t('gxLanguage')}
                <input
                  maxLength={60}
                  value={v.boxLanguage || ''}
                  placeholder="ES"
                  onChange={(e) => change({ boxLanguage: e.target.value })}
                />
              </label>
              <label className="gx-field">
                {t('gxBarcode')}
                <input
                  inputMode="numeric"
                  pattern="[0-9]{8}|[0-9]{12,14}"
                  maxLength={14}
                  title={t('gxCodeHelp')}
                  value={v.barcode || ''}
                  onChange={(e) => change({ barcode: e.target.value.replace(/\D/g, '') })}
                />
              </label>
              {listing && (
                <label className="gx-field">
                  {t('condition')}
                  <select
                    value={v.condition || ''}
                    onChange={(e) => change({ condition: e.target.value as Edition['condition'] })}
                  >
                    <option value="">{t('gxUnspecified')}</option>
                    {['new', 'mint', 'good', 'wear'].map((k) => (
                      <option key={k} value={k}>
                        {t(k)}
                      </option>
                    ))}
                  </select>
                </label>
              )}
            </>
          )}
        </div>
      </details>
    </>
  )
}
function Currency({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  const { t } = useApp()
  return (
    <label className="gx-field">
      {t('gxCurrency')}
      <select value={value} onChange={(e) => onChange(e.target.value)}>
        {[
          ...new Set([
            'EUR',
            'USD',
            'GBP',
            'SGD',
            'JPY',
            'HKD',
            'CAD',
            'AUD',
            'CHF',
            'MYR',
            'PHP',
            'MXN',
            'BRL',
            'PLN',
            'SEK',
            value,
          ]),
        ].map((v) => (
          <option key={v}>{v}</option>
        ))}
      </select>
    </label>
  )
}
function Amount({
  label,
  value,
  onChange,
}: {
  label: string
  value: string
  onChange: (v: string) => void
}) {
  const { t } = useApp()
  return (
    <label className="gx-field">
      {label}
      <input
        type="text"
        inputMode="decimal"
        pattern="[0-9]{1,6}([.,][0-9]{1,2})?"
        title={t('gxAmountHelp')}
        maxLength={9}
        placeholder="—"
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
    </label>
  )
}
const amount = (v?: number) => (v == null ? '' : String(v / 100))
type EditorProps = { data: GiftData; update: Update; close: () => void; busy: boolean }
export function WishEditor({ initial, data, update, close, busy }: EditorProps & { initial: Wish }) {
  const { t, lang, acc } = useApp()
  const [v, set] = useState(initial),
    [price, setPrice] = useState(amount(initial.budget)),
    [remove, ask] = useState(false),
    [error, warn] = useState('')
  const change = (a: Partial<Wish>) => set((old) => ({ ...old, ...a }))
  const currency = v.currency || 'EUR'
  const boards = data.boards.filter((b) => b.items.includes(v.id))
  const owned = useMemo(() => indexOwned(acc), [acc])
  const copies = owned
    .candidates(v)
    .filter((g) => !v.wikidata || !g.wikidata || v.wikidata === g.wikidata)
    .flatMap((g) => g.copies)
  const match = owned(v)
  const active = boards
    .map((b) => b.label)
    .concat(
      v.legacy ? acc.links.filter((b) => b.scope === 'wish').map((b) => b.label || t('gxLegacy')) : [],
    )
  const duplicate = data.shelf.wishes.find(
    (w) => w.id !== v.id && !w.complete && v.title && compatible(w, v) && compatible(v, w),
  )
  async function submit(e: FormEvent) {
    e.preventDefault()
    const budget = parseAmount(price)
    if (Number.isNaN(budget)) {
      warn('gxAmountHelp')
      return
    }
    if (duplicate && !v.complete) {
      warn('gxExisting')
      return
    }
    const saved = await update({ action: 'wish', wish: { ...v, title: v.title.trim(), budget, currency } })
    if (saved) close()
  }
  return (
    <GiftModal
      heading={t(v.id ? 'gxEditWish' : 'gxAddWish')}
      close={close}
      footer={
        <>
          {v.id && (
            <button
              type="button"
              className="iconBtn gx-trash"
              aria-label={t('remove')}
              onClick={() => ask(true)}
              disabled={busy}
            >
              <Trash2 />
            </button>
          )}
          <button className="btn" onClick={close}>
            {t('cancel')}
          </button>
          <button
            form="gx-wish-form"
            type="submit"
            className="btn primary"
            disabled={busy || remove || !v.title.trim()}
          >
            {t('save')}
          </button>
        </>
      }
    >
      <form className="gx-stack" id="gx-wish-form" onSubmit={submit}>
        {!!active.length && <p className="gx-warning">{t('gxAffected', active.join(' · '))}</p>}
        {remove ? (
          <div className="gx-stack">
            <strong>{t('gxDeleteWish', v.title)}</strong>
            <div className="actions">
              <button type="button" className="btn" onClick={() => ask(false)}>
                {t('back')}
              </button>
              <button
                type="button"
                disabled={busy}
                className="btn gx-trash"
                onClick={async () => {
                  if (await update({ action: 'removeWish', id: v.id })) close()
                }}
              >
                {t('remove')}
              </button>
            </div>
          </div>
        ) : (
          <>
            {v.legacy && <p className="gx-warning">{t('gxLegacyTip')}</p>}
            <EditionForm value={v} change={change} />
            {!!copies.length && (
              <section className="gx-info gx-stack">
                <strong>{t(match === 'match' ? 'gxHaveEdition' : 'gxOwnedVersions')}</strong>
                {copies.map((c) => (
                  <small key={c.id}>{[fullEdition(c, t), c.store].filter(Boolean).join(' · ')}</small>
                ))}
              </section>
            )}
            {v.kind === 'physical' && (
              <label className="gx-check">
                <input
                  type="checkbox"
                  checked={!!v.allowUsed}
                  onChange={(e) => change({ allowUsed: e.target.checked })}
                />
                {t('gxAcceptUsed')}
              </label>
            )}
            <div className="gx-pair gx-align">
              <button
                className="btn"
                aria-pressed={!!v.priority}
                type="button"
                onClick={() => change({ priority: !v.priority, highlight: false })}
              >
                <Star fill={v.priority ? 'currentColor' : 'none'} />
                {t('gxMySpecial')}
              </button>
              <AudienceChoice value={v.audience} set={(audience) => change({ audience })} />
            </div>
            {v.audience !== 'private' && (
              <>
                {v.priority && (
                  <label className="gx-check">
                    <input
                      type="checkbox"
                      checked={!!v.highlight}
                      onChange={(e) => change({ highlight: e.target.checked })}
                    />
                    {t('gxPublicStar')}
                  </label>
                )}
                <small>{t('gxScopeHelp')}</small>
              </>
            )}
            <details className="gx-details">
              <summary>
                {t('gxMoney')}
                <ChevronDown />
              </summary>
              <div className="gx-pair">
                <Amount label={t('gxLimitPrice')} value={price} onChange={setPrice} />
                <Currency value={currency} onChange={(currency) => change({ currency })} />
                <label className="gx-field">
                  {t('gxBand')}
                  <select value={v.band || 0} onChange={(e) => change({ band: Number(e.target.value) })}>
                    <option value="0">{t('gxNoBand')}</option>
                    {[1, 2, 3, 4].map((b) => (
                      <option key={b} value={b}>
                        {bandText(b, currency, lang)}
                      </option>
                    ))}
                  </select>
                </label>
              </div>
              <small>{t('gxBudgetHelp')}</small>
            </details>
            {!!v.id && (
              <label className="gx-check">
                <input
                  type="checkbox"
                  checked={!!v.complete}
                  onChange={(e) => change({ complete: e.target.checked, audience: 'private' })}
                />
                {t('gxComplete')}
              </label>
            )}
            {error && (
              <p className="gx-warning" role="alert">
                {t(error)}
              </p>
            )}
          </>
        )}
      </form>
    </GiftModal>
  )
}

export function OfferEditor({
  initial,
  wish,
  data,
  close,
  update,
  busy,
}: EditorProps & { initial?: Offer; wish?: Wish }) {
  const { t, lang } = useApp()
  const [v, set] = useState<OfferInput>(() => {
    const fields = editionOf(initial || wish || { title: '' })
    if (!initial) return { ...fields, url: '', currency: wish?.currency || 'EUR', state: 'seen' }
    const { price, shipping, fees, url, currency, state, listing, uncertain } = initial
    return { ...fields, url, price, shipping, fees, currency, state, listing, uncertain }
  })
  const [price, a] = useState(amount(v.price)),
    [shipping, b] = useState(amount(v.shipping)),
    [fees, c] = useState(amount(v.fees)),
    [error, warn] = useState('')
  const change = (s: Partial<OfferInput>) => set((prev) => ({ ...prev, ...s }))
  const affected = data.boards.filter((b) => initial && b.links.includes(initial.id))
  async function submit(e: FormEvent) {
    e.preventDefault()
    const amounts = [price, shipping, fees].map(parseAmount)
    if (amounts.some((n) => Number.isNaN(n))) {
      warn('gxAmountHelp')
      return
    }
    const offer = { ...v, price: amounts[0], shipping: amounts[1], fees: amounts[2], url: v.url.trim() }
    if (await update({ id: initial?.id, action: 'offer', offer, target: wish?.id })) close()
    else warn('gxCheckFields')
  }
  return (
    <GiftModal
      heading={t(initial ? 'gxEditOffer' : 'gxAddOffer')}
      close={close}
      footer={
        <>
          <button className="btn" onClick={close}>
            {t('cancel')}
          </button>
          <button
            type="submit"
            form="gx-offer"
            className="btn primary"
            disabled={busy || !v.title.trim() || !v.url.trim()}
          >
            {t('save')}
          </button>
        </>
      }
    >
      <form id="gx-offer" className="gx-stack" onSubmit={submit}>
        {!!affected.length && (
          <p className="gx-warning">{t('gxAffected', affected.map((b) => b.label).join(' · '))}</p>
        )}
        <label className="gx-field">
          {t('gxURL')}
          <input
            value={v.url}
            type="url"
            placeholder="https://…"
            maxLength={2048}
            required
            pattern="https://.+"
            autoComplete="off"
            onChange={(e) => change({ url: e.target.value, listing: undefined })}
          />
        </label>
        <small>{t('gxURLTip')}</small>
        <EditionForm value={v} change={change} listing />
        <div className="gx-pair">
          <Amount label={t('gxAsking')} value={price} onChange={a} />
          <Currency value={v.currency} onChange={(currency) => change({ currency })} />
          <Amount label={t('gxShipping')} value={shipping} onChange={b} />
          <Amount label={t('gxFees')} value={fees} onChange={c} />
        </div>
        <small>
          <CircleHelp />
          {t('gxPriceTip')}
        </small>
        <div className="gx-pair">
          <label className="gx-field">
            {t('gxAvailability')}
            <select value={v.state} onChange={(e) => change({ state: e.target.value as Offer['state'] })}>
              {['seen', 'unknown', 'sold', 'removed'].map((k) => (
                <option key={k} value={k}>
                  {t('gxState' + k)}
                </option>
              ))}
            </select>
          </label>
          <label className="gx-field">
            {t('gxListingID')}
            <input
              maxLength={80}
              pattern={'[0-9A-Za-z_\\-]+'}
              value={v.listing || ''}
              onChange={(e) => change({ listing: e.target.value })}
            />
          </label>
        </div>
        <label className="gx-check">
          <input
            type="checkbox"
            checked={!!v.uncertain}
            onChange={(e) => change({ uncertain: e.target.checked })}
          />
          {t('gxNeedCheck')}
        </label>
        {initial?.seen && <small>{t('gxSeen', dayText(initial.seen, lang, true))}</small>}
        {error && (
          <p role="alert" className="gx-warning">
            {t(error)}
          </p>
        )}
      </form>
    </GiftModal>
  )
}
