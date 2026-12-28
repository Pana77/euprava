import type { Dataset } from '../api/catalog'
import type { Text } from '../localization'

export function datasetPublisher(dataset: Dataset, t: Text) {
  return dataset.demo && dataset.publisher === 'Demonstration Public Institute'
    ? t.samplePublisher : dataset.publisher
}

export function datasetTitle(dataset: Dataset, t: Text) {
  const titles = [t.sampleTitle, t.schoolTitle, t.airTitle, t.economyTitle]
  return dataset.demo && dataset.id.startsWith('30000000-0000-4000-8000-')
    ? titles[Number(dataset.id.slice(-1)) - 1] || dataset.title : dataset.title
}
export function datasetDescription(dataset: Dataset, t: Text) {
  const descriptions = [t.sampleDescription, t.schoolDescription, t.airDescription, t.economyDescription]
  return dataset.demo && dataset.id.startsWith('30000000-0000-4000-8000-')
    ? descriptions[Number(dataset.id.slice(-1)) - 1] || dataset.description : dataset.description
}
export function DatasetCard({ dataset, t }: { dataset: Dataset; t: Text }) {
  return <a className="dataset" href={'#/datasets/' + encodeURIComponent(dataset.id)}>
    {dataset.demo && <span className="badge">{t.demo}</span>}
    <strong>{datasetTitle(dataset, t)}</strong><span>{datasetDescription(dataset, t)}</span>
    <b>{t.details} →</b>
  </a>
}
