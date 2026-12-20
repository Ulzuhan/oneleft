import type { Share } from './library'
import type { Lang, Theme } from './context'
import { api } from './api'
export const linkTo = (s: Pick<Share, 'id'>, lang: Lang, theme: Theme) => {
  const url = new URL('/', location.href)
  url.searchParams.set('lang', lang)
  url.searchParams.set('theme', theme)
  url.searchParams.set('share', s.id)
  return url.toString()
}
export const revokeShare = (s: Share) =>
  api('/api/v1/shares/' + encodeURIComponent(s.id), undefined, 'DELETE')
