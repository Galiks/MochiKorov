import { describe, it, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import ActionModal from '../components/ActionModal'

const state = {
  your_id: 0,
  players: [
    { id: 0, name: 'Хост', cards: [{ id: 'forest', name: 'Лес', color: 'Blue', icon: 'Лес', price: 3 }], landmarks: [{ id: 'train_station', name: 'ЖД ВОКЗАЛ', price: 4 }] },
    { id: 1, name: 'Бот', cards: [{ id: 'bakery', name: 'Пекарня', color: 'Green', icon: 'Пекарня', price: 1 }] },
  ],
}

describe('ActionModal', () => {
  it('move: submits target player and card to give', async () => {
    const user = userEvent.setup()
    const onAction = vi.fn()
    render(<ActionModal action="move" state={state} onAction={onAction} onSkip={vi.fn()} />)
    await user.click(screen.getByText(/Бот/))
    await user.click(screen.getByText('Лес'))
    await user.click(screen.getByText(/Подтвердить/))
    expect(onAction).toHaveBeenCalledWith({ target_player: 1, give_card_id: 'forest' })
  })

  it('demolish: submits the selected landmark', async () => {
    const user = userEvent.setup()
    const onAction = vi.fn()
    render(<ActionModal action="demolish" state={state} onAction={onAction} onSkip={vi.fn()} />)
    await user.click(screen.getByText('ЖД ВОКЗАЛ'))
    await user.click(screen.getByText(/Подтвердить/))
    expect(onAction).toHaveBeenCalledWith({ card_id: 'train_station' })
  })

  it('"Пропустить" skips without acting', async () => {
    const user = userEvent.setup()
    const onSkip = vi.fn()
    render(<ActionModal action="renovate" state={state} onAction={vi.fn()} onSkip={onSkip} />)
    await user.click(screen.getByText(/Пропустить/))
    expect(onSkip).toHaveBeenCalledTimes(1)
  })
})