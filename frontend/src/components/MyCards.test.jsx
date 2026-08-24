import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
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
    // The Blue header is present but shows no card-count.
    expect(screen.getByText('Blue')).toBeInTheDocument()
    expect(screen.queryByText(/3/)).not.toBeInTheDocument()
  })
})
