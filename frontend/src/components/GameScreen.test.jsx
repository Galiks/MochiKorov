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

  it('UI completeness: renders all panels (dice, cards, players, market, events) with full state', async () => {
    const fullState = makeState()
    fullState.phase = 'buy'
    fullState.can_buy = true
    fullState.can_roll = false
    fullState.market = [{ card: { id: 'ranch', name: 'Ранчо', icon: 'Ранчо', color: 'Blue', numbers: [2], price: 1, effect_type: 2, effect_value: 1 }, count: 6 }]
    fullState.available_landmarks = [{ id: 'train_station', name: 'ЖД ВОКЗАЛ', price: 4, color: 'Purple', type: 'landmark' }]
    fullState.players[0].cards = [
      { id: 'wheat_field', name: 'Пшеничное поле', icon: 'Пшеница', color: 'Blue', numbers: [1], price: 1, effect_type: 2, effect_value: 1 },
      { id: 'bakery', name: 'Пекарня', icon: 'Пекарня', color: 'Green', numbers: [2, 3], price: 1, effect_type: 2, effect_value: 1 },
    ]
    fullState.players[0].landmarks = [{ id: 'city_hall', name: 'Мэрия', price: 0, type: 'landmark' }]
    fullState.log = ['Новая игра создана', 'Хост бросает кубики: 4']
    api.mockResolvedValue(fullState)
    render(<GameScreen sessionId="test" onBack={vi.fn()} />)

    await waitFor(() => expect(screen.getByText('Мои карты')).toBeInTheDocument())
    // All panels present.
    expect(screen.getByText('Мои карты')).toBeInTheDocument()
    expect(screen.getByText('Игроки')).toBeInTheDocument()
    expect(screen.getByText(/Рынок/)).toBeInTheDocument()
    expect(screen.getByText(/События/)).toBeInTheDocument()
    // Market content: establishment + landmark.
    expect(screen.getByText('Ранчо')).toBeInTheDocument()
    expect(screen.getByText('ЖД ВОКЗАЛ')).toBeInTheDocument()
    // My cards: own card names.
    expect(screen.getByText('Пшеничное поле')).toBeInTheDocument()
    // Player list: opponent/player info + money.
    expect(screen.getByText(/монет/)).toBeInTheDocument()
    // Events log visible.
    expect(screen.getByText(/бросает кубики/)).toBeInTheDocument()
  })
})
