import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import MyCards from '../components/MyCards'

const wheat = {
  id: 'wheat_field',
  name: 'Пшеничное поле',
  icon: 'Пшеница',
  color: 'Blue',
  numbers: [1],
  price: 1,
  effect_type: 2,
  effect_value: 1,
}

describe('MyCards', () => {
  it('BUG 7: does NOT render a per-card count even when the player has duplicates', () => {
    // Two identical cards -> group exists, but no "×2" counter is shown.
    render(<MyCards cards={[wheat, wheat]} landmarks={[]} />)
    expect(screen.getByText('Пшеничное поле')).toBeInTheDocument()
    expect(screen.queryByText(/×2/)).not.toBeInTheDocument()
    expect(screen.queryByText(/×/)).not.toBeInTheDocument()
  })

  it('BUG 7: color group header does not display a count', () => {
    render(<MyCards cards={[wheat, wheat, wheat]} landmarks={[]} />)
    // The Blue group header is present but shows no card-count element.
    const header = document.querySelector('.color-group-header')
    expect(header).toBeTruthy()
    expect(header.querySelector('.cg-count')).toBeNull()
    expect(header.textContent).not.toMatch(/\d/)
    // No "×3" stock counter anywhere in the hand.
    expect(screen.queryByText(/×3/)).not.toBeInTheDocument()
  })

  it('BUG 24.5: clicking a card opens an info modal WITHOUT the "Купить" button', async () => {
    const user = userEvent.setup()
    render(<MyCards cards={[wheat]} landmarks={[]} />)
    await user.click(screen.getByText('Пшеничное поле'))
    // Info modal opens with a "Закрыть" button and no buy button.
    expect(screen.getByText(/Закрыть/i)).toBeInTheDocument()
    expect(screen.queryByText(/Купить/i)).not.toBeInTheDocument()
    // Closing works.
    await user.click(screen.getByText(/Закрыть/i))
    expect(screen.queryByText(/Закрыть/i)).not.toBeInTheDocument()
  })
})
