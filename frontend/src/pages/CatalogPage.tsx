import { useCallback, useState } from 'react'
import { listDatasets } from '../api/catalog'
import { DatasetCard } from '../components/DatasetCard'
import { ResourceState } from '../components/ResourceState'
import { useResource } from '../hooks/useResource'
import { navigate } from '../hooks/useRoute'
import type { Text } from '../localization'

const categories = ['transport', 'education', 'environment', 'economy'] as const
type Category = typeof categories[number]

export function SearchForm({ t, initial = '', onSearch }: { t: Text; initial?: string; onSearch: (query: string) => void }) {
  const [input, setInput] = useState(initial)
  return <form className="search" onSubmit={event => { event.preventDefault(); onSearch(input.trim()) }}>
    <input value={input} onChange={event => setInput(event.target.value)} placeholder={t.placeholder} aria-label={t.placeholder} />
    <button type="submit">{t.search}</button>
  </form>
}

export function HomePage({ t }: { t: Text }) {
  const load = useCallback((signal: AbortSignal) => listDatasets(new URLSearchParams({ limit: '6', sort: 'updated' }), signal), [])
  const { data, error, retry } = useResource(load)
  return <>
    <section className="hero"><div className="wrap heroInner">
      <div className="eyebrow">{t.eyebrow}</div><h1>{t.hero}</h1><p>{t.intro}</p>
      <SearchForm t={t} onSearch={query => navigate('/catalog?' + new URLSearchParams({ query }))} />
    </div></section>
    <section className="wrap section"><h2>{t.browse}</h2><div className="grid">
      {categories.map((category, index) => <a className="card" key={category} href={'#/catalog?category=' + category}>
        <span className="icon" aria-hidden="true">{['↗', '▤', '♧', '▥'][index]}</span><strong>{t[category]}</strong><span aria-hidden="true">→</span>
      </a>)}
    </div></section>
    <section className="wrap section"><div className="sectionHead"><h2>{t.recent}</h2><a className="link" href="#/catalog">{t.all} →</a></div>
      {!data ? <ResourceState error={error} retry={retry} t={t} /> : data.items.length
        ? <div className="results">{data.items.map(dataset => <DatasetCard key={dataset.id} dataset={dataset} t={t} />)}</div>
        : <p>{t.empty}</p>}
    </section>
  </>
}

export function CatalogPage({ t, initialQuery, initialCategory }: { t: Text; initialQuery: string; initialCategory: string }) {
  const [query, setQuery] = useState(initialQuery)
  const [category, setCategory] = useState(initialCategory)
  const [publisherInput, setPublisherInput] = useState('')
  const [publisher, setPublisher] = useState('')
  const [sort, setSort] = useState('updated')
  const [format, setFormat] = useState('')
  const [dates, setDates] = useState({ publishedFrom: '', publishedTo: '', updatedFrom: '', updatedTo: '' })
  const [page, setPage] = useState(1)
  const load = useCallback((signal: AbortSignal) => {
    const params = new URLSearchParams({ page: String(page), limit: '12', sort })
    for (const [key, value] of Object.entries({ query, category, publisher, format, ...dates })) {
      if (value) params.set(key, value)
    }
    return listDatasets(params, signal)
  }, [page, sort, query, category, publisher, format, dates])
  const { data, error, retry } = useResource(load)
  const categoryLabel = (value: Category) => t[value]
  return <section className="wrap section catalogPage"><h1>{t.catalog}</h1>
    <SearchForm t={t} initial={initialQuery} onSearch={value => { setQuery(value); setPage(1) }} />
    <form className="filters" onSubmit={event => { event.preventDefault(); setPublisher(publisherInput.trim()); setPage(1) }}>
      <label>{t.categories}<select value={category} onChange={e => { setCategory(e.target.value); setPage(1) }}>
        <option value="">{t.all}</option>{categories.map(c => <option key={c} value={c}>{categoryLabel(c)}</option>)}
      </select></label>
      <label>{t.publisherFilter}<input value={publisherInput} onChange={e => setPublisherInput(e.target.value)} /></label>
      <label>{t.sort}<select value={sort} onChange={e => { setSort(e.target.value); setPage(1) }}>
        <option value="updated">{t.updated}</option><option value="published">{t.published}</option><option value="title">{t.title}</option>
      </select></label>
      <label>{t.format}<select value={format} onChange={e => { setFormat(e.target.value); setPage(1) }}>
        <option value="">{t.all}</option><option value="csv">CSV</option><option value="json">JSON</option>
      </select></label>
      {(['publishedFrom', 'publishedTo', 'updatedFrom', 'updatedTo'] as const).map(key =>
        <label key={key}>{t[key]}<input type="date" value={dates[key]} onChange={e => {
          setDates(previous => ({ ...previous, [key]: e.target.value })); setPage(1)
        }} /></label>)}
      <button type="submit">{t.apply}</button>
    </form>
    {!data ? <ResourceState error={error} retry={retry} t={t} /> : data.items.length
      ? <><div className="results">{data.items.map(dataset => <DatasetCard key={dataset.id} dataset={dataset} t={t} />)}</div>
        <div className="actions"><button disabled={page === 1} onClick={() => setPage(page - 1)}>{t.previous}</button>
          <span>{page}</span><button disabled={page * data.limit >= data.total} onClick={() => setPage(page + 1)}>{t.next}</button></div></>
      : <p>{t.empty}</p>}
  </section>
}
