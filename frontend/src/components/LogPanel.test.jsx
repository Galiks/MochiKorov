import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import LogPanel from '../components/LogPanel'

describe('LogPanel', () => {
  it('BUG 14: shows events by default', () => {
    render(<LogPanel log={[{ id: 1, text: 'Хост получает 1 монету', time: '12:00' }]} />)
    expect(screen.getByText(/Хост получает 1 монету/)).toBeInTheDocument()
  })

  it('BUG 14: collapses and expands the events panel on header click', async () => {
    const user = userEvent.setup()
    render(<LogPanel log={[{ id: 1, text: 'Хост получает 1 монету', time: '12:00' }]} />)

    await user.click(screen.getByText(/События/))
    expect(screen.queryByText(/Хост получает 1 монету/)).not.toBeInTheDocument()

    await user.click(screen.getByText(/События/))
    expect(screen.getByText(/Хост получает 1 монету/)).toBeInTheDocument()
  })
})
