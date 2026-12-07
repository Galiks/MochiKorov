import { describe, it, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import MarketPanel from '../components/MarketPanel'

const marketCard = {
  id: 'wheat_field',
  name: 'Пшеничное поле',
  icon: 'Пшеница',
  color: 'Blue',
  numbers: [1],
  price: 1,
  effect_type: 2,
  effect_value: 1,
}

function makeState(overrides = {}) {
  return {
    can_buy: true,
    market: [{ card: marketCard, count: 6 }],
    available_landmarks: [],
    ...overrides,
  }
}

describe('MarketPanel', () => {
  it('BUG 4: collapses and expands the market on header click', async () => {
    const user = userEvent.setup()
    render(
      <MarketPanel
        state={makeState()}
        onBuyMarket={vi.fn()}
        onBuyLandmark={vi.fn()}
      />
    )
    // Market content visible initially.
    expect(screen.getByText('Пшеничное поле')).toBeInTheDocument()

    // Click the header to hide.
    await user.click(screen.getByText(/Рынок/i))
    expect(screen.queryByText('Пшеничное поле')).not.toBeInTheDocument()

    // Click again to show.
    await user.click(screen.getByText(/Рынок/i))
    expect(screen.getByText('Пшеничное поле')).toBeInTheDocument()
  })

  it('BUG 10: clicking a market card opens the detail modal instead of buying', async () => {
    const user = userEvent.setup()
    const onBuy = vi.fn()
    render(
      <MarketPanel
        state={makeState()}
        onBuyMarket={onBuy}
        onBuyLandmark={vi.fn()}
      />
    )
    await user.click(screen.getByText('Пшеничное поле'))
    // The modal with "Купить" and "Отмена" appears; buying was NOT triggered.
    expect(screen.getByText(/Купить/i)).toBeInTheDocument()
    expect(screen.getByText(/Отмена/i)).toBeInTheDocument()
    expect(onBuy).not.toHaveBeenCalled()
  })

  it('BUG 10: pressing "Купить" in the modal triggers the purchase once', async () => {
    const user = userEvent.setup()
    const onBuy = vi.fn()
    render(
      <MarketPanel
        state={makeState()}
        onBuyMarket={onBuy}
        onBuyLandmark={vi.fn()}
      />
    )
    await user.click(screen.getByText('Пшеничное поле'))
    await user.click(screen.getByText(/Купить/i))
    expect(onBuy).toHaveBeenCalledTimes(1)
  })

  it('BUG 24.4: the modal closes after pressing "Купить"', async () => {
    const user = userEvent.setup()
    render(
      <MarketPanel
        state={makeState()}
        onBuyMarket={vi.fn()}
        onBuyLandmark={vi.fn()}
      />
    )
    await user.click(screen.getByText('Пшеничное поле'))
    expect(screen.getByText(/Купить/i)).toBeInTheDocument()
    await user.click(screen.getByText(/Купить/i))
    // Modal should be closed after the purchase.
    expect(screen.queryByText(/Купить/i)).not.toBeInTheDocument()
  })

  it('BUG 10: pressing "Отмена" closes the modal without buying', async () => {
    const user = userEvent.setup()
    const onBuy = vi.fn()
    render(
      <MarketPanel
        state={makeState()}
        onBuyMarket={onBuy}
        onBuyLandmark={vi.fn()}
      />
    )
    await user.click(screen.getByText('Пшеничное поле'))
    await user.click(screen.getByText(/Отмена/i))
    expect(screen.queryByText(/Купить/i)).not.toBeInTheDocument()
    expect(onBuy).not.toHaveBeenCalled()
  })
})
