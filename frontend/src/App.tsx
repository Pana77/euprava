import { useEffect, useState } from 'react'
import { PortalLayout } from './components/PortalLayout'
import { useRoute } from './hooks/useRoute'
import { type Locale, translations } from './localization'
import { HomePage, CatalogPage } from './pages/CatalogPage'
import { DatasetPage } from './pages/DatasetPage'
import { AccountPage, type AccountSection } from './pages/AccountPage'

const accountSections: AccountSection[] = ['account', 'subscriptions', 'notifications', 'login', 'admin']

export default function App() {
  const [locale, setLocale] = useState<Locale>('sr-Latn')
  const route = useRoute()
  const t = translations[locale]
  useEffect(() => { document.documentElement.lang = locale }, [locale])
  const parts = route.pathname.split('/').filter(Boolean)
  const section = parts[0] as AccountSection
  let page
  if (!parts.length) page = <HomePage t={t} />
  else if (parts[0] === 'catalog' && parts.length === 1) {
    page = <CatalogPage key={route.search} t={t} initialQuery={route.searchParams.get('query') || ''} initialCategory={route.searchParams.get('category') || ''} />
  } else if (parts[0] === 'datasets' && parts[1] && (parts.length === 2 || (parts.length === 3 && parts[2] === 'visualization'))) {
    page = <DatasetPage key={route.pathname} id={parts[1]} t={t} visualization={parts[2] === 'visualization'} />
  } else if (accountSections.includes(section) && parts.length === 1) {
    page = <AccountPage section={section} t={t} />
  } else page = <section className="wrap section"><h1>{t.notFound}</h1><a href="#/">{t.home}</a></section>
  return <PortalLayout t={t} locale={locale} path={route.pathname}
    onLocale={() => setLocale(locale === 'sr-Latn' ? 'sr-Cyrl' : 'sr-Latn')}>{page}</PortalLayout>
}
