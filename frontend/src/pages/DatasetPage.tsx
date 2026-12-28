import { SubscriptionButton } from '../components/SubscriptionButton'
import { useCallback, useState } from 'react'
import { type Dataset, type Page, type Statistics, getDataset, getRecords, getStatistics, getVersions, downloadUrl } from '../api/catalog'
import { datasetDescription, datasetTitle, datasetPublisher } from '../components/DatasetCard'
import { ResourceState } from '../components/ResourceState'
import { useResource } from '../hooks/useResource'
import { RecordChart } from '../RecordChart'
import type { Text } from '../localization'
import { recordLabel } from '../localization/labels'

function Records({ dataset, t, visualization }: { dataset: Dataset; t: Text; visualization: boolean }) {
  const [page, setPage] = useState(1)
  const [input, setInput] = useState('')
  const [query, setQuery] = useState('')
  const load = useCallback((signal: AbortSignal) => getRecords(dataset.id, page, signal, query), [dataset.id, page, query])
  const { data, error, retry } = useResource<Page<Record<string, unknown>>>(load)
  const columns = data ? [...new Set(data.items.flatMap(row => Object.keys(row)))] : []
  return <section>
    <h2>{visualization ? t.chart : t.preview}</h2>
    <form className="search compact" onSubmit={event => { event.preventDefault(); setQuery(input.trim()); setPage(1) }}>
      <input value={input} onChange={event => setInput(event.target.value)} aria-label={t.recordSearch} placeholder={t.recordSearch} />
      <button>{t.search}</button>
    </form>
    {!data ? <ResourceState error={error} retry={retry} t={t} /> : !data.items.length ? <p>{t.empty}</p> : <>
      {visualization ? <RecordChart rows={data.items} t={t} /> :
        <div className="tableScroll"><table><thead><tr>{columns.map(column => <th scope="col" key={column}>{recordLabel(column, t)}</th>)}</tr></thead>
          <tbody>{data.items.map((row, index) => <tr key={index}>{columns.map(column =>
            <td key={column}>{typeof row[column] === 'object' ? JSON.stringify(row[column]) : String(row[column] ?? '')}</td>)}</tr>)}</tbody>
        </table></div>}
      <div className="actions"><button disabled={page === 1} onClick={() => setPage(page - 1)}>{t.previous}</button>
        <span>{page}</span><button disabled={page * data.limit >= data.total} onClick={() => setPage(page + 1)}>{t.next}</button></div>
    </>}
    <div className="actions"><a href={downloadUrl(dataset.id, 'csv', query)}>{t.download} CSV</a>
      <a href={downloadUrl(dataset.id, 'json', query)}>{t.download} JSON</a></div>
  </section>
}

function DatasetInfo({ dataset, t }: { dataset: Dataset; t: Text }) {
  const loadStats = useCallback((signal: AbortSignal) => getStatistics(dataset.id, signal), [dataset.id])
  const loadVersions = useCallback((signal: AbortSignal) => getVersions(dataset.id, signal), [dataset.id])
  const stats = useResource<Statistics>(loadStats)
  const versions = useResource(loadVersions)
  return <>
    {!stats.data ? <ResourceState error={stats.error} retry={stats.retry} t={t} /> : <p>{t.recordCount}: {stats.data.recordCount}</p>}
    <h2>{t.versions}</h2>
    {!versions.data ? <ResourceState error={versions.error} retry={versions.retry} t={t} /> :
      <ul>{versions.data.items.map(version => <li key={version.id}>{t.version} {version.number} · {version.publishedAt.slice(0, 10)}</li>)}</ul>}
  </>
}

export function DatasetPage({ id, t, visualization }: { id: string; t: Text; visualization: boolean }) {
  const load = useCallback((signal: AbortSignal) => getDataset(id, signal), [id])
  const { data: dataset, error, retry } = useResource(load)
  return <section className="wrap section detail">
    <a className="link" href="#/catalog">{t.back}</a>
    {!dataset ? <ResourceState error={error} retry={retry} t={t} /> : <>
      {dataset.demo && <p className="badge">{t.demo}</p>}
      <h1>{datasetTitle(dataset, t)}</h1><p>{datasetDescription(dataset, t)}</p>
      <p>{t.publisher}: {datasetPublisher(dataset, t)}</p><SubscriptionButton id={id} t={t} />
      <nav className="actions" aria-label={t.details}>
        <a href={'#/datasets/' + encodeURIComponent(id)}>{t.details}</a>
        <a href={'#/datasets/' + encodeURIComponent(id) + '/visualization'}>{t.chart}</a>
      </nav>
      {!visualization && <DatasetInfo dataset={dataset} t={t} />}
      <Records dataset={dataset} t={t} visualization={visualization} />
    </>}
  </section>
}
