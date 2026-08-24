import { useState, useCallback } from 'react'
import SessionScreen from './components/SessionScreen'
import GameScreen from './components/GameScreen'
import { HostProvider } from './components/HostContext'

function getInitialSession() {
  const params = new URLSearchParams(window.location.search)
  const s = params.get('session')
  return s && /^[a-zA-Z0-9_-]+$/.test(s) ? s : null
}

export default function App() {
  const [sessionId, setSessionId] = useState(getInitialSession)

  const handleJoinSession = useCallback((id) => {
    setSessionId(id)
    const url = new URL(window.location)
    url.searchParams.set('session', id)
    window.history.replaceState({}, '', url.toString())
  }, [])

  const handleBack = useCallback(() => {
    setSessionId(null)
    const url = new URL(window.location)
    url.searchParams.delete('session')
    window.history.replaceState({}, '', url.toString())
  }, [])

  return (
    <HostProvider>
      {!sessionId ? (
        <SessionScreen onJoinSession={handleJoinSession} />
      ) : (
        <GameScreen sessionId={sessionId} onBack={handleBack} />
      )}
    </HostProvider>
  )
}