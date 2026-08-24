import { describe, it, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import DicePanel from '../components/DicePanel'

function makeState(overrides = {}) {
  return {
    phase: 'roll',
    can_roll: false,
    can_reroll: false,
    can_buy: false,
    current_player: { name: 'Хост', money: 3, can_roll_two_dice: false },
    dice: null,
    ...overrides,
  }
}

describe('DicePanel', () => {
  it('BUG 13: does NOT show the "Пропустить ход" button when it is not my turn', () => {
    render(
      <DicePanel
        state={makeState({ phase: 'buy', can_buy: true })}
        isMyTurn={false}
        onRoll={vi.fn()}
        onReroll={vi.fn()}
        onContinue={vi.fn()}
        onSkip={vi.fn()}
      />
    )
    expect(screen.queryByText(/Пропустить ход/i)).not.toBeInTheDocument()
  })

  it('BUG 13: shows the "Пропустить ход" button only when it is my turn and I can buy', () => {
    render(
      <DicePanel
        state={makeState({ phase: 'buy', can_buy: true })}
        isMyTurn={true}
        onRoll={vi.fn()}
        onReroll={vi.fn()}
        onContinue={vi.fn()}
        onSkip={vi.fn()}
      />
    )
    expect(screen.getByText(/Пропустить ход/i)).toBeInTheDocument()
  })

  it('BUG 17: shows the "Оставить" button when a reroll is available', () => {
    render(
      <DicePanel
        state={makeState({ phase: 'income', can_reroll: true, dice: { numbers: [3], sum: 3 } })}
        isMyTurn={true}
        onRoll={vi.fn()}
        onReroll={vi.fn()}
        onContinue={vi.fn()}
        onSkip={vi.fn()}
      />
    )
    expect(screen.getByText(/Оставить/i)).toBeInTheDocument()
    expect(screen.getByText(/Перебросить/i)).toBeInTheDocument()
  })

  it('BUG 17: does NOT show "Оставить" when reroll is not available', () => {
    render(
      <DicePanel
        state={makeState({ phase: 'buy', can_buy: true })}
        isMyTurn={true}
        onRoll={vi.fn()}
        onReroll={vi.fn()}
        onContinue={vi.fn()}
        onSkip={vi.fn()}
      />
    )
    expect(screen.queryByText(/Оставить/i)).not.toBeInTheDocument()
  })

  it('BUG 12: shows the two-dice switch only for a player with ЖД ВОКЗАЛ (can_roll_two_dice)', () => {
    render(
      <DicePanel
        state={makeState({
          phase: 'roll',
          can_roll: true,
          current_player: { name: 'Хост', money: 3, can_roll_two_dice: true },
        })}
        isMyTurn={true}
        onRoll={vi.fn()}
        onReroll={vi.fn()}
        onContinue={vi.fn()}
        onSkip={vi.fn()}
      />
    )
    expect(screen.getByText(/2 кубика/i)).toBeInTheDocument()
  })

  it('BUG 12: hides the two-dice switch for a player without ЖД ВОКЗАЛ', () => {
    render(
      <DicePanel
        state={makeState({ phase: 'roll', can_roll: true })}
        isMyTurn={true}
        onRoll={vi.fn()}
        onReroll={vi.fn()}
        onContinue={vi.fn()}
        onSkip={vi.fn()}
      />
    )
    expect(screen.queryByText(/2 кубика/i)).not.toBeInTheDocument()
  })
})
