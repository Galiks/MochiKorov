import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'

vi.mock('../api', () => ({ api: vi.fn() }))
import { api } from '../api'

import CardSetupModal from './CardSetupModal'

const cards = [
  { id: 'wheat_field', name: 'Пшеничное поле', color: 'Blue', icon: 'Пшеница', price: 1, numbers: [1] },
  { id: 'vineyard', name: 'Виноградник', color: 'Blue', icon: 'Пшеница', price: 3, numbers: [7] },
  { id: 'winery', name: 'Винный завод', color: 'Green', icon: 'Фабрика', price: 3, numbers: [9] },
  { id: 'ranch', name: 'Ранчо', color: 'Blue', icon: 'Ранчо', price: 1, numbers: [2] },
]
const landmarks = [
  { id: 'city_hall', name: 'Мэрия', color: 'Достопримечательности', icon: 'Крупное предприятие', price: 0, numbers: [] },
]

beforeEach(() => {
  vi.clearAllMocks()
  api.mockImplementation((path) => {
    if (path === '/api/establishments') return Promise.resolve({ cards })
    if (path === '/api/landmarks') return Promise.resolve({ cards: landmarks })
    return Promise.resolve({})
  })
})

describe('CardSetupModal', () => {
  it('disabling the Vineyard also disables the Winery (dependent card)', async () => {
    const user = userEvent.setup()
    const onApply = vi.fn()
    render(<CardSetupModal initialDisabled={[]} onApply={onApply} onClose={vi.fn()} />)

    // Wait for cards to load.
    const vineyard = await screen.findByText('Виноградник')
    // Find its checkbox: the closest label containing the card.
    const vineyardLabel = vineyard.closest('label')
    expect(vineyardLabel).toBeTruthy()
    await user.click(vineyardLabel.querySelector('input'))

    await user.click(screen.getByText(/Применить/))
    expect(onApply).toHaveBeenCalledTimes(1)
    const disabled = onApply.mock.calls[0][0]
    expect(disabled).toContain('vineyard')
    expect(disabled).toContain('winery')
  })

  it('protected starting cards cannot be disabled', async () => {
    const user = userEvent.setup()
    render(<CardSetupModal initialDisabled={[]} onApply={vi.fn()} onClose={vi.fn()} />)

    const wheat = await screen.findByText('Пшеничное поле')
    const wheatLabel = wheat.closest('label')
    const input = wheatLabel.querySelector('input')
    expect(input.disabled).toBe(true)
  })
})