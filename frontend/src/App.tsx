import { useEffect, useState } from 'react'
import latin from './localization/sr-Latn.json'
import cyrillic from './localization/sr-Cyrl.json'

type Locale = 'sr-Latn' | 'sr-Cyrl'
type Category = 'transport' | 'education' | 'environment' | 'economy'
const categories: Category[] = ['transport', 'education', 'environment', 'economy']
const icons: Record<Category, string> = { transport: '↗', education: '▤', environment: '♧', economy: '▥' }

export default function App() {
  const [locale, setLocale] = useState<Locale>('sr-Latn')
  const [input, setInput] = useState('')
  const [query, setQuery] = useState('')
  const [category, setCategory] = useState<Category | null>(null)
  const [view, setView] = useState<'home' | 'catalog' | 'detail'>('home')
  const t = locale === 'sr-Latn' ? latin : cyrillic
  useEffect(() => { document.documentElement.lang = locale }, [locale])
  function catalog(selected: Category | null = null) {
    setCategory(selected); setQuery(''); setInput(''); setView('catalog')
    window.scrollTo(0, 0)
  }
  const visible = (!category || category === 'transport') &&
    (!query || [latin.sampleTitle, cyrillic.sampleTitle, latin.sampleDescription, cyrillic.sampleDescription].some(value => value.toLowerCase().includes(query.toLowerCase())))
  return <div className="shell">
    <header><div className="nav wrap">
      <button className="brand" onClick={() => { setView('home'); setCategory(null); setQuery(''); setInput('') }}>
        <span className="mark" aria-hidden="true">O</span><span><strong>{t.brand}</strong><small>{t.portal}</small></span>
      </button>
      <nav aria-label={t.portal}>
        <button onClick={() => { setView('home'); setCategory(null); setQuery(''); setInput('') }}>{t.home}</button>
        <button onClick={() => catalog()}>{t.catalog}</button>
        <button onClick={() => { setView('home'); setTimeout(() => document.getElementById('categories')?.scrollIntoView(), 0) }}>{t.categories}</button>
      </nav>
      <button className="language" onClick={() => setLocale(locale === 'sr-Latn' ? 'sr-Cyrl' : 'sr-Latn')} aria-label={t.language}>{locale === 'sr-Latn' ? 'Ćirilica' : 'Latinica'}</button>
    </div></header>
    <main>
      {view === 'home' && <>
        <section className="hero"><div className="wrap heroInner">
          <div className="eyebrow">{t.eyebrow}</div><h1>{t.hero}</h1><p>{t.intro}</p>
          <form className="search" onSubmit={event => { event.preventDefault(); setQuery(input.trim()); setCategory(null); setView('catalog') }}>
            <input value={input} onChange={event => setInput(event.target.value)} placeholder={t.placeholder} aria-label={t.placeholder} />
            <button type="submit">{t.search}</button>
          </form>
        </div></section>
        <section className="wrap section" id="categories"><h2>{t.browse}</h2><div className="grid">
          {categories.map(item => <button className="card" key={item} onClick={() => catalog(item)}><span className="icon" aria-hidden="true">{icons[item]}</span><strong>{t[item]}</strong><span aria-hidden="true">→</span></button>)}
        </div></section>
      </>}
      {view !== 'detail' && <section className="wrap section">
        <div className="sectionHead"><h2>{view === 'home' ? t.recent : category ? t[category] : t.all}</h2>
          {view === 'home' && <button className="link" onClick={() => catalog()}>{t.all} →</button>}
        </div>
        {view === 'catalog' && <form className="search compact" onSubmit={event => { event.preventDefault(); setQuery(input.trim()) }}>
          <input value={input} onChange={event => setInput(event.target.value)} placeholder={t.placeholder} aria-label={t.placeholder} /><button>{t.search}</button>
        </form>}
        {visible ? <button className="dataset" onClick={() => setView('detail')}><span className="badge">{t.demo}</span><strong>{t.sampleTitle}</strong><span>{t.sampleDescription}</span><b>{t.details} →</b></button> : <p>{t.empty}</p>}
      </section>}
      {view === 'detail' && <section className="wrap section"><button className="link" onClick={() => catalog()}>{t.back}</button><p className="badge">{t.demo}</p><h1>{t.sampleTitle}</h1><p>{t.sampleDescription}</p><p>{t.samplePublisher}</p></section>}
    </main>
    <footer><div className="wrap">{t.brand} · {t.footer}</div></footer>
  </div>
}
