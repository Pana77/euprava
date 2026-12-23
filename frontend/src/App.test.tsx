import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App'

const dataset = {
  id: '30000000-0000-4000-8000-000000000001', title: 'Monthly transport statistics',
  description: 'Demo records', publisher: 'Institute', categories: ['transport'],
  versionId: '40000000-0000-4000-8000-000000000001', publishedAt: '2026-12-01', updatedAt: '2026-12-01', demo: true
}
function response(url: string) {
  const data = url.includes('/statistics') ? { recordCount: 1, numericColumns: [] } :
    url.includes('/versions') ? { items: [{ id: dataset.versionId, number: 1, publishedAt: '2026-12-01' }] } :
    url.includes('/records') ? { items: [{ period: '2026-01', value: 12 }], total: 1, page: 1, limit: 20 } :
    url.includes('/datasets/' + dataset.id) ? dataset : { items: [dataset], total: 1, page: 1, limit: 12 }
  return { ok: true, json: async () => data }
}
beforeEach(() => {
  window.history.replaceState(null, '', '/')
  vi.stubGlobal('fetch', vi.fn(async (url: string) => response(url)))
  vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
})
afterEach(() => { cleanup(); vi.unstubAllGlobals(); vi.restoreAllMocks() })

describe('Portal', () => {
  it('switches Serbian scripts', () => {
    render(<App />)
    fireEvent.click(screen.getByRole('button', { name: 'Promeni pismo' }))
    expect(screen.getByText('Отворени подаци на једном месту')).toBeTruthy()
    expect(document.documentElement.lang).toBe('sr-Cyrl')
  })
  it('navigates to a category, details and visualization', async () => {
    render(<App />)
    fireEvent.click(screen.getByRole('link', { name: 'Saobraćaj' }))
    fireEvent.click(await screen.findByRole('link', { name: /Mesečna statistika saobraćaja/ }))
    await screen.findByRole('cell', { name: '2026-01' })
    expect(screen.getByRole('link', { name: 'Preuzmi CSV' }).getAttribute('href')).toContain('format=csv')
    fireEvent.click(screen.getByRole('link', { name: 'Grafikon vrednosti' }))
    await screen.findByRole('combobox', { name: 'Kolona' })
  })
  it('sends search and filters to the API', async () => {
    render(<App />)
    fireEvent.change(screen.getByPlaceholderText('Pretražite skupove podataka'), { target: { value: 'transport' } })
    fireEvent.submit(screen.getByPlaceholderText('Pretražite skupove podataka').closest('form')!)
    await screen.findByRole('heading', { name: 'Katalog' })
    await waitFor(() => expect(fetch).toHaveBeenCalledWith(expect.stringContaining('query=transport'), expect.anything()))
    fireEvent.change(screen.getByRole('combobox', { name: 'Kategorije' }), { target: { value: 'education' } })
    await waitFor(() => expect(fetch).toHaveBeenCalledWith(expect.stringContaining('category=education'), expect.anything()))
  })
  it('shows a retry action after an API failure', async () => {
    vi.mocked(fetch).mockRejectedValueOnce(new Error('offline'))
    render(<App />)
    const retry = await screen.findByRole('button', { name: 'Pokušaj ponovo' })
    fireEvent.click(retry)
    await screen.findByRole('link', { name: /Mesečna statistika saobraćaja/ })
  })
  it('keeps protected sections unavailable until authentication is configured', async () => {
    window.history.replaceState(null, '', '/#/account')
    render(<App />)
    expect(screen.getByRole('heading', { name: 'Korisnički nalog' })).toBeTruthy()
    fireEvent.click(screen.getByRole('link', { name: 'Obaveštenja' }))
    await screen.findByRole('heading', { name: 'Obaveštenja' })
    fireEvent.click(screen.getByRole('link', { name: 'Prijava' }))
    expect(await screen.findByRole('button', { name: 'Prijava' })).toHaveProperty('disabled', true)
  })
})
