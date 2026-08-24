import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'

vi.mock('../api', () => ({ api: vi.fn() }))
vi.mock('../storage', () => ({ safeGet: vi.fn(() => ''), safeSet: vi.fn() }))
import { api } from '../api'

import AdminPanel from './AdminPanel'

const sessions = {
  sessions: [
    { id: 'room1', name: 'Комната 1', max_players: 4, lobby_players: [{ name: 'Хост' }, { name: 'Бот' }], game_data: null, completed: false, created_at: '2026-08-24T10:00:00Z' },
    { id: 'room2', name: 'Комната 2', max_players: 2, lobby_players: [{ name: 'A' }], game_data: { turn: 3 }, completed: false, created_at: '2026-08-24T11:00:00Z' },
  ],
}

beforeEach(() => {
  vi.clearAllMocks()
  api.mockImplementation((path) => {
    if (path === '/api/sessions') return Promise.resolve(sessions)
    return Promise.resolve({ message: 'deleted' })
  })
})

describe('AdminPanel', () => {
  it('lists all sessions with delete buttons', async () => {
    render(<AdminPanel onClose={vi.fn()} />)
    await waitFor(() => expect(screen.getByText(/Комната 1/)).toBeInTheDocument())
    expect(screen.getByText(/Комната 2/)).toBeInTheDocument()
    expect(screen.getAllByText(/Удалить/).length).toBeGreaterThanOrEqual(2)
  })

  it('deletes a room via the admin endpoint', async () => {
    const user = userEvent.setup()
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    render(<AdminPanel onClose={vi.fn()} />)
    await waitFor(() => expect(screen.getByText(/Комната 1/)).toBeInTheDocument())
    await user.click(screen.getAllByText(/Удалить/)[0])
    expect(api).toHaveBeenCalledWith('/api/admin/sessions/room1', expect.objectContaining({ method: 'DELETE' }))
  })
})