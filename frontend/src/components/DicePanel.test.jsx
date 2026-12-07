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

  it('BUG 17: shows the income/continue button when a reroll is available', () => {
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
    expect(screen.getByText(/Получить доход/i)).toBeInTheDocument()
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

  it('BUG 24.3: does NOT show "Бросить кубики" for an inactive player even when can_roll is true', () => {
    render(
      <DicePanel
        state={makeState({ phase: 'roll', can_roll: true })}
        isMyTurn={false}
        onRoll={vi.fn()}
        onReroll={vi.fn()}
        onContinue={vi.fn()}
        onSkip={vi.fn()}
      />
    )
    expect(screen.queryByText(/Бросить кубики/i)).not.toBeInTheDocument()
  })

  it('BUG 24.3: shows "Бросить кубики" button only for the active player', () => {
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
    expect(screen.getByRole('button', { name: /Бросить кубики/i })).toBeInTheDocument()
  })
})

describe('DicePanel Harbor/Airport (24.1)', () => {
  it('shows a 3-dice option only for a player with the Airport landmark', () => {
    render(
      <DicePanel
        state={makeState({
          phase: 'roll',
          can_roll: true,
          current_player: { name: 'Хост', money: 3, can_roll_two_dice: true, can_roll_three_dice: true },
        })}
        isMyTurn={true}
        onRoll={vi.fn()}
        onReroll={vi.fn()}
        onContinue={vi.fn()}
        onSkip={vi.fn()}
      />
    )
    expect(screen.getByRole('button', { name: /3 кубика/i })).toBeInTheDocument()
  })

  it('does NOT show a 3-dice option without the Airport', () => {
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
    expect(screen.queryByRole('button', { name: /3 кубика/i })).not.toBeInTheDocument()
  })

  it('shows the "Бухта +2" toggle only when the harbor boost is available', () => {
    render(
      <DicePanel
        state={makeState({
          phase: 'income',
          can_roll: false,
          can_use_harbor: true,
          dice: { numbers: [5, 5], sum: 10 },
        })}
        isMyTurn={true}
        onRoll={vi.fn()}
        onReroll={vi.fn()}
        onContinue={vi.fn()}
        onSkip={vi.fn()}
      />
    )
    expect(screen.getByRole('button', { name: /⚓ \+2/i })).toBeInTheDocument()
  })

  it('does NOT show the "Бухта +2" toggle when the harbor boost is unavailable', () => {
    render(
      <DicePanel
        state={makeState({
          phase: 'income',
          can_roll: false,
          can_use_harbor: false,
          dice: { numbers: [4], sum: 4 },
        })}
        isMyTurn={true}
        onRoll={vi.fn()}
        onReroll={vi.fn()}
        onContinue={vi.fn()}
        onSkip={vi.fn()}
      />
    )
    expect(screen.queryByRole('button', { name: /⚓ \+2/i })).not.toBeInTheDocument()
  })

  it('passes use_harbor=true to onRoll when the harbor toggle is active', async () => {
    const user = userEvent.setup()
    const onRoll = vi.fn()
    render(
      <DicePanel
        state={makeState({
          phase: 'roll',
          can_roll: true,
          can_use_harbor: true,
          dice: { numbers: [5, 5], sum: 10 },
        })}
        isMyTurn={true}
        onRoll={onRoll}
        onReroll={vi.fn()}
        onContinue={vi.fn()}
        onSkip={vi.fn()}
      />
    )
    await user.click(screen.getByRole('button', { name: /⚓ \+2/i }))
    await user.click(screen.getByRole('button', { name: /Бросить кубики/i }))
    expect(onRoll).toHaveBeenCalledWith(1, true)
  })
})

describe('DicePanel income phase (UI completeness)', () => {
  it('shows the "Получить доход" button in the income phase when no reroll is available', () => {
    render(
      <DicePanel
        state={makeState({ phase: 'income', can_reroll: false, dice: { numbers: [4], sum: 4 } })}
        isMyTurn={true}
        onRoll={vi.fn()}
        onReroll={vi.fn()}
        onContinue={vi.fn()}
        onSkip={vi.fn()}
      />
    )
    expect(screen.getByRole('button', { name: /Получить доход/i })).toBeInTheDocument()
  })
})
