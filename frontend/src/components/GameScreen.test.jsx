import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'

// Mock the API and storage modules used by GameScreen.
vi.mock('../api', () => ({ api: vi.fn() }))
vi.mock('../storage', () => ({
  safeGet: vi.fn(() => 'creator-token'),
  safeRemove: vi.fn(),
  safeSet: vi.fn(),
}))

import { api } from '../api'
import GameScreen from './GameScreen'

const player = {
  id: 0,
  name: 'Хост',
  money: 3,
  cards: [],
  landmarks: [],
  is_current: true,
  is_human: true,
  landmark_count: 0,
  can_roll_two_dice: false,
  can_reroll: false,
  shopping_mall: false,
}

function makeState() {
  return {
    session_id: 'test',
    turn: 0,
    phase: 'roll',
    current_player: player,
    players: [player],
    market: [],
    available_landmarks: [],
    log: ['Новая игра создана'],
    can_roll: true,
    can_reroll: false,
    can_buy: false,
    game_over: false,
    total_landmarks: 5,
    players_count: 1,
    your_id: 0,
    extra_turn: false,
  }
}

class FakeWS {
  static instances = []
  constructor() {
    this.readyState = 0
    FakeWS.instances.push(this)
    // Auto-open on next tick so onclose/onmessage wiring settles.
    setTimeout(() => {
      if (this.onopen) this.onopen()
    }, 0)
  }
  send() {}
  close() {
    this.readyState = 3
    if (this.onclose) this.onclose()
  }
}

beforeEach(() => {
  vi.clearAllMocks()
  FakeWS.instances = []
  globalThis.WebSocket = FakeWS
})

describe('GameScreen', () => {
  it('BUG 5: fetches the game state on mount (stays in the room, not the menu)', async () => {
    api.mockResolvedValue(makeState())
    render(<GameScreen sessionId="test" onBack={vi.fn()} />)
    await waitFor(() => expect(api).toHaveBeenCalledWith('/api/game/test/state'))
    // The game layout (not the session-selection menu) is shown.
    await waitFor(() => expect(screen.getByText('МАЧИ КОРО')).toBeInTheDocument())
    expect(screen.getByText(/Ход:/)).toBeInTheDocument()
  })

  it('BUG 6: renders windows in order Dice -> My cards -> Players -> Market', async () => {
    api.mockResolvedValue(makeState())
    render(<GameScreen sessionId="test" onBack={vi.fn()} />)
    await waitFor(() => expect(screen.getByText('Мои карты')).toBeInTheDocument())

    const containers = document.querySelectorAll('.game-layout > *')
    const order = Array.from(containers).map((el) => el.className || el.id)
    // Dice panel (current-player-info), then MyCards (panel-cards),
    // then Players (panel-players), then Market (#center-market).
    const diceIdx = order.findIndex((c) => c.includes('current-player-info'))
    const myCardsIdx = order.findIndex((c) => c.includes('panel-cards'))
    const playersIdx = order.findIndex((c) => c.includes('panel-players'))
    const marketIdx = order.findIndex((c) => c.includes('center-market'))

    expect(diceIdx).toBeGreaterThanOrEqual(0)
    expect(myCardsIdx).toBeGreaterThan(diceIdx)
    expect(playersIdx).toBeGreaterThan(myCardsIdx)
    expect(marketIdx).toBeGreaterThan(playersIdx)
  })
})
