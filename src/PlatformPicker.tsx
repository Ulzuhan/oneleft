import { useEffect, useId, useRef, useState, useMemo } from 'react'
import { Check, ChevronDown, Gamepad2, Search, X } from 'lucide-react'
import { useApp } from './context'
import { findPlatforms, hardware, isSystem, platformTotals, systems, type System } from './library'

type PickerProps = {
  value?: string
  onPick: (id: System) => void
  onClear?: () => void
  allowed?: System[]
  preferred?: System[]
  disabled?: boolean
  autoOpen?: boolean
  label?: boolean
}

export function PlatformPicker({
  value,
  onPick,
  onClear,
  allowed,
  preferred,
  disabled,
  autoOpen = false,
  label = false,
}: PickerProps) {
  const { t, acc, num } = useApp()
  const title = t('platform')
  const selected = isSystem(value ?? null) ? hardware(value as System) : undefined
  const [opened, show] = useState(autoOpen)
  const [query, search] = useState('')
  const [cursor, move] = useState(0)
  const ref = useRef<HTMLDialogElement>(null),
    field = useRef<HTMLInputElement>(null)
  const id = useId()
  const totals = useMemo(() => platformTotals(acc), [acc])
  const available = findPlatforms(query).filter((x) => !allowed || allowed.includes(x.id))
  if (!query.trim()) {
    const order = (code: System) => (preferred?.includes(code) ? 0 : totals.has(code) ? 1 : 2)
    available.sort((a, b) => order(a.id) - order(b.id))
  }
  const options: (System | 'all')[] = available.map((s) => s.id)
  if (onClear && !query.trim()) options.unshift('all')
  const pos = cursor < options.length ? cursor : 0
  useEffect(() => {
    if (!opened) return
    const modal = ref.current!
    const lock = document.body.style.overflow
    modal.showModal()
    document.body.style.overflow = 'hidden'
    field.current?.focus()
    return () => {
      modal.close()
      document.body.style.overflow = lock
    }
  }, [opened])
  useEffect(() => {
    if (opened) document.getElementById(id + '-' + pos)?.scrollIntoView({ block: 'nearest' })
  }, [id, pos, opened, query])
  function choose(v?: System | 'all') {
    if (!v) return
    show(false)
    if (v === 'all') onClear?.()
    else onPick(v)
  }
  function start() {
    search('')
    move(0)
    show(true)
  }
  return (
    <div className={label ? 'field platform-field' : 'platform-field'}>
      {label && <span>{title}</span>}
      <button
        className="platform-picker"
        type="button"
        aria-haspopup="dialog"
        aria-expanded={opened}
        disabled={disabled}
        aria-label={title + ' · ' + (selected?.name ?? t('allPlatforms'))}
        onClick={start}
      >
        {selected ? <i style={{ background: selected.a }} /> : <Gamepad2 />}
        <span>{selected?.name ?? (onClear ? t('allPlatforms') : title)}</span>
        <ChevronDown />
      </button>
      {opened && (
        <dialog
          className="dialog platform-dialog"
          aria-labelledby={id + '-header'}
          ref={ref}
          onCancel={(e) => {
            e.preventDefault()
            show(false)
          }}
          onClick={(e) => {
            if (e.target === ref.current) show(false)
          }}
        >
          <div className="dialog-shell">
            <div className="dialog-top">
              <h2 id={id + '-header'}>{title}</h2>
              <button
                type="button"
                className="iconBtn last"
                aria-label={t('close')}
                onClick={() => show(false)}
              >
                <X />
              </button>
            </div>
            <div className="platform-find">
              <label className="search">
                <Search />
                <input
                  ref={field}
                  type="search"
                  role="combobox"
                  aria-expanded="true"
                  aria-autocomplete="list"
                  aria-label={t('searchPlatforms')}
                  aria-controls={id}
                  aria-activedescendant={options.length ? id + '-' + pos : undefined}
                  value={query}
                  autoComplete="off"
                  placeholder={t('platformHint')}
                  onChange={(e) => {
                    search(e.target.value)
                    move(0)
                  }}
                  onKeyDown={(e) => {
                    if (e.nativeEvent.isComposing) return
                    if (e.key === 'Enter') {
                      e.preventDefault()
                      choose(options[pos])
                    }
                    if ((e.key === 'ArrowDown' || e.key === 'ArrowUp') && options.length) {
                      e.preventDefault()
                      move((pos + (e.key === 'ArrowUp' ? -1 : 1) + options.length) % options.length)
                    }
                  }}
                />
              </label>
              <small role="status" className="muted">
                {t('platformCount', num(available.length), num(allowed?.length ?? systems.length))}
              </small>
            </div>
            {!options.length && <p className="platform-empty">{t('noResults')}</p>}
            <div className="platform-options" id={id} role="listbox" aria-label={title}>
              {options.map((code, i) => {
                const s = code === 'all' ? undefined : hardware(code)
                const current = (value || 'all') === code
                const count = code === 'all' ? 0 : totals.get(code) || 0
                return (
                  <div
                    key={code}
                    role="option"
                    id={id + '-' + i}
                    aria-selected={current}
                    className={i === pos ? 'pointed' : ''}
                    onMouseDown={(e) => e.preventDefault()}
                    onClick={() => choose(code)}
                  >
                    {s ? <i style={{ background: s.a }} /> : <Gamepad2 />}
                    <span className="grow">
                      {s?.name ?? t('allPlatforms')}
                      {s && (
                        <small>
                          {s.family}
                          {s.name !== s.short ? ' · ' + s.short : ''}
                        </small>
                      )}
                    </span>
                    {count > 0 ? (
                      <span className="number">{num(count)}</span>
                    ) : (
                      preferred?.includes(code as System) && <small>{t('suggestedPlatform')}</small>
                    )}
                    {current && <Check />}
                  </div>
                )
              })}
            </div>
          </div>
        </dialog>
      )}
    </div>
  )
}
