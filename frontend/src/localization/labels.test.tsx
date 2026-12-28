import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { RecordChart } from '../RecordChart'
import { translations } from './index'
import { recordLabel, roleLabel, statusLabel } from './labels'

afterEach(cleanup)

describe('Display labels', () => {
  it('translates record labels in both scripts without changing data keys', () => {
    const rows = [{ period: '2026-01', value: 12 }]
    const { rerender } = render(<RecordChart rows={rows} t={translations['sr-Latn']} />)
    expect(screen.getByRole('option', { name: 'Vrednost' }).getAttribute('value')).toBe('value')
    rerender(<RecordChart rows={rows} t={translations['sr-Cyrl']} />)
    expect(screen.getByRole('option', { name: 'Вредност' })).toBeTruthy()
    expect(recordLabel('period', translations['sr-Cyrl'])).toBe('Период')
  })

  it('translates known roles and statuses and preserves publisher-defined keys', () => {
    const t = translations['sr-Latn']
    expect(roleLabel('data_publisher', t)).toBe('Izdavač podataka')
    expect(statusLabel('published', t)).toBe('Objavljeno')
    expect(recordLabel('custom_measurement', t)).toBe('custom_measurement')
  })

  it('shows month labels in charts and translates the column', () => {
    const t = translations['sr-Cyrl']
    expect(recordLabel('month', t)).toBe('Месец')
    render(<RecordChart rows={[{ month: '2026-01', value: 12 }]} t={t} />)
    expect(screen.getByText('2026-01')).toBeTruthy()
  })
})
