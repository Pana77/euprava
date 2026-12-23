import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import App from './App'

describe('Portal', () => {
  it('switches Serbian scripts', () => {
    render(<App />)
    fireEvent.click(screen.getByRole('button', { name: 'Promeni pismo' }))
    expect(screen.getByText('Отворени подаци на једном месту')).toBeTruthy()
  })
  it('filters demo data and opens details', () => {
    render(<App />)
    fireEvent.click(screen.getByRole('button', { name: 'Saobraćaj' }))
    fireEvent.click(screen.getByRole('button', { name: /Mesečna statistika saobraćaja/ }))
    expect(screen.getByRole('button', { name: 'Nazad na katalog' })).toBeTruthy()
  })
})
