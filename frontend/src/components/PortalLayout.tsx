import type { Text } from '../localization'
import type { ReactNode } from 'react'

export function PortalLayout({ t, locale, onLocale, path, children }: {
  t: Text; locale: string; onLocale: () => void; path: string; children: ReactNode
}) {
  const links = [['/', t.home], ['/catalog', t.catalog], ['/account', t.account]] as const
  return <div className="shell">
    <a className="skipLink" href="#main-content" onClick={event => {
      event.preventDefault(); document.getElementById('main-content')?.focus()
    }}>{t.skip}</a>
    <header><div className="nav wrap">
      <a className="brand" href="#/"><span className="mark" aria-hidden="true">O</span>
        <span><strong>{t.brand}</strong><small>{t.portal}</small></span></a>
      <nav aria-label={t.portal}>{links.map(([url, label]) =>
        <a key={url} href={'#' + url} aria-current={path === url ? 'page' : undefined}>{label}</a>)}</nav>
      <button className="language" onClick={onLocale} aria-label={t.language}>{locale === 'sr-Latn' ? t.scriptCyrillic : t.scriptLatin}</button>
    </div></header>
    <main id="main-content" tabIndex={-1}>{children}</main>
    <footer><div className="wrap footerContent"><span>{t.brand} · {t.footer}</span><a href="#/catalog">{t.catalog}</a></div></footer>
  </div>
}
