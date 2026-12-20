import { useApp } from './context'

// Share the same geometry with the tab icon, including the empty fourth slot.
export function OneLeftMark({ label }: { label?: string }) {
  return (
    <svg
      viewBox="0 0 40 40"
      className="oneleft"
      aria-hidden={label ? undefined : true}
      role={label ? 'img' : undefined}
      aria-label={label}
      focusable="false"
    >
      <use href="/favicon.svg#tiles" />
      <use className="spark" href="/favicon.svg#spark" />
    </svg>
  )
}

export function Brand({ signed = false }: { signed?: boolean }) {
  const { t } = useApp()
  return (
    <span className="brand">
      <OneLeftMark />
      <strong>
        One<span>Left</span>
      </strong>
      {signed && <span className="brand-by">{t('byLabs')}</span>}
    </span>
  )
}
