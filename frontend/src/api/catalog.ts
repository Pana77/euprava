export interface Dataset {
  id: string
  title: string
  description: string
  publisher: string
  categories: string[]
  versionId: string
  publishedAt: string
  updatedAt: string
  demo: boolean
}
export interface Page<T> { items: T[]; total: number; page: number; limit: number }
export interface Statistics { recordCount: number; numericColumns: { field: string; min: number; max: number; average: number }[] }
export interface Version { id: string; number: number; publishedAt: string }

const base = '/api/v1'
async function get<T>(path: string, signal?: AbortSignal): Promise<T> {
  const response = await fetch(base + path, { signal })
  if (!response.ok) throw new Error('API request failed')
  return response.json() as Promise<T>
}
export function listDatasets(params: URLSearchParams, signal?: AbortSignal) {
  return get<Page<Dataset>>('/datasets?' + params.toString(), signal)
}
export function getDataset(id: string, signal?: AbortSignal) {
  return get<Dataset>('/datasets/' + encodeURIComponent(id), signal)
}
export function getRecords(id: string, page: number, signal?: AbortSignal, query = '') {
  const params = new URLSearchParams({ page: String(page), limit: '20', query })
  return get<Page<Record<string, unknown>>>('/datasets/' + encodeURIComponent(id) + '/records?' + params, signal)
}
export function getStatistics(id: string, signal?: AbortSignal) {
  return get<Statistics>('/datasets/' + encodeURIComponent(id) + '/statistics', signal)
}
export function getVersions(id: string, signal?: AbortSignal) {
  return get<{ items: Version[] }>('/datasets/' + encodeURIComponent(id) + '/versions', signal)
}
export function downloadUrl(id: string, format: 'csv' | 'json', query = '') {
  return base + '/datasets/' + encodeURIComponent(id) + '/download?' + new URLSearchParams({ format, query })
}
