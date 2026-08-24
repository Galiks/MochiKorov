import { describe, it, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import SwapModal from '../components/SwapModal'

const state = {
  your_id: 0,
  players: [
    { id: 0, name: 'Хост', cards: [{ id: 'bakery', name: 'Пекарня', color: 'Green', icon: 'Пекарня', price: 1 }] },
    { id: 1, name: 'Бот', cards: [{ id: 'forest', name: 'Лес', color: 'Blue', icon: 'Лес', price: 3 }] },
  ],
}

describe('SwapModal', () => {
  it('BUG 24.1: shows target player and allows a swap', async () => {
    const user = userEvent.setup()
    const onSwap = vi.fn()
    render(<SwapModal state={state} onSwap={onSwap} onSkip={vi.fn()} />)

    expect(screen.getByText(/Деловой центр/i)).toBeInTheDocument()
    await user.click(screen.getByText(/Бот/))
    await user.click(screen.getByText('Пекарня'))
    await user.click(screen.getByText('Лес'))
    await user.click(screen.getByText(/Обменять/))
    expect(onSwap).toHaveBeenCalledWith(1, 'bakery', 'forest')
  })

  it('BUG 24.1: "Пропустить" closes without swapping', async () => {
    const user = userEvent.setup()
    const onSkip = vi.fn()
    render(<SwapModal state={state} onSwap={vi.fn()} onSkip={onSkip} />)
    await user.click(screen.getByText(/Пропустить/))
    expect(onSkip).toHaveBeenCalledTimes(1)
  })
})