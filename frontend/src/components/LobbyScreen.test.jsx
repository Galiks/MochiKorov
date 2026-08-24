import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'

vi.mock('../api', () => ({ api: vi.fn() }))
vi.mock('../storage', () => ({ safeGet: vi.fn(() => ''), safeSet: vi.fn() }))
vi.mock('./ShareSession', () => ({ default: () => <div>share</div> }))
vi.mock('./CardSetupModal', () => ({ default: () => <div>cardsetup</div> }))
vi.mock('./HostContext', () => ({ useHost: () => ({ isHost: false }) }))

import { api } from '../api'
import LobbyScreen from './LobbyScreen'

function makeLobby(yourIndex = 0) {
  return {
    max_players: 3,
    players: [
      { name: 'Хост', is_bot: false },
      { name: 'Второй', is_bot: false },
      { name: 'Бот 1', is_bot: true },
    ],
    your_index: yourIndex,
  }
}

beforeEach(() => {
  vi.clearAllMocks()
  api.mockImplementation((path) => {
    if (path.includes('/lobby')) return Promise.resolve(makeLobby())
    return Promise.resolve({})
  })
})

describe('LobbyScreen', () => {
  it('creator sees start/cards/share and can leave the room', async () => {
    const user = userEvent.setup()
    const onBack = vi.fn()
    render(<LobbyScreen sessionId="test" onGameStart={vi.fn()} onSessionEnded={vi.fn()} onBack={onBack} />)

    await waitFor(() => expect(screen.getByText(/Начать игру/)).toBeInTheDocument())
    expect(screen.getByText(/Карты/)).toBeInTheDocument()
    expect(screen.getByText(/Поделиться/)).toBeInTheDocument()
    expect(screen.getByText(/К сессиям/)).toBeInTheDocument()

    await user.click(screen.getByText(/К сессиям/))
    expect(onBack).toHaveBeenCalledTimes(1)
  })

  it('non-creator cannot start the game but can leave the room', async () => {
    api.mockImplementation((path) => {
      if (path.includes('/lobby')) return Promise.resolve(makeLobby(1))
      return Promise.resolve({})
    })
    const onBack = vi.fn()
    render(<LobbyScreen sessionId="test" onGameStart={vi.fn()} onSessionEnded={vi.fn()} onBack={onBack} />)

    await waitFor(() => expect(screen.getByText(/К сессиям/)).toBeInTheDocument())
    expect(screen.queryByText(/Начать игру/)).not.toBeInTheDocument()
    expect(screen.queryByText(/Карты/)).not.toBeInTheDocument()
  })
})