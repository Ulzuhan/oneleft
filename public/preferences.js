;(() => {
  const q = new URLSearchParams(location.search)
  const hosted = location.origin === 'https://oneleft.kaicorplabs.com'
  const select = (key, options, fallback) => {
    const accepted = v => options.includes(v) ? v : undefined
    const explicit = accepted(q.get(key)) || (key === 'theme' && accepted(q.get('kc_theme')))
    if (explicit) return explicit
    try {
      if (hosted) {
        const prefix = 'kc_ui_' + key + '='
        const values = document.cookie.split(/;\s*/).filter(pair => pair.startsWith(prefix))
        const saved = values.length === 1 && accepted(values[0].slice(prefix.length))
        if (saved) return saved
      }
      const own = localStorage.getItem('kc-library-' + (key === 'lang' ? 'locale' : key))
      if (accepted(own)) return own
    } catch {}
    return accepted(fallback) || options[0]
  }
  const d = document.documentElement
  d.lang = select('lang', ['en', 'es', 'fr', 'de'], navigator.language.split('-')[0])
  const theme = select('theme', ['dark', 'light', 'system'], 'dark')
  d.dataset.mode = theme
  d.dataset.theme = theme === 'system' ? (matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark') : theme
  d.style.colorScheme = d.dataset.theme
})()
