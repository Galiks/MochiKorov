import { useState, useEffect, useCallback } from 'react'
import { api } from '../api'
import { safeGet, safeSet } from '../storage'
import ShareSession from './ShareSession'
import CardSetupModal from './CardSetupModal'
import { useHost } from './HostContext'

export default function LobbyScreen({ sessionId, onGameStart, onSessionEnded, onBack }) {
  const [lobby, setLobby] = useState(null)
  const [joinName, setJoinName] = useState('')
  const [starting, setStarting] = useState(false)
  const [autoFill, setAutoFill] = useState(true)
  const [error, setError] = useState(null)
  const [showShare, setShowShare] = useState(false)
  const [showCardSetup, setShowCardSetup] = useState(false)
  const [disabledCards, setDisabledCards] = useState([])
  const { isHost } = useHost()

  const token = safeGet(`mochi_token_${sessionId}`)
  const hasJoined = !!token

  const loadLobby = useCallback(async () => {
    try {
      const data = await api(`/api/sessions/${sessionId}/lobby`)
      setLobby(data)
    } catch (e) {
      if (e.message.includes('not found')) {
        onSessionEnded('session_not_found')
        return
      }
      setError(e.message)
    }
  }, [sessionId, onSessionEnded])

  useEffect(() => {
    loadLobby()
    const interval = setInterval(loadLobby, 2000)
    return () => clearInterval(interval)
  }, [loadLobby])

  const handleJoin = useCallback(async () => {
    const name = joinName.trim()
    if (!name) return
    try {
      const data = await api(`/api/sessions/${sessionId}/lobby/join`, {
        method: 'POST',
        body: JSON.stringify({ name }),
      })
      safeSet(`mochi_token_${sessionId}`, data.token)
      setJoinName('')
      await loadLobby()
    } catch (e) {
      alert(e.message)
    }
  }, [joinName, sessionId, loadLobby])

  const handleRemovePlayer = useCallback(async (p) => {
    try {
      if (p.is_bot) {
        await api(`/api/sessions/${sessionId}/lobby/remove-bot`, {
          method: 'POST',
          body: JSON.stringify({ idx: p.idx }),
        })
      } else {
        await api(`/api/sessions/${sessionId}/lobby/leave/${p.idx}`, { method: 'DELETE' })
      }
      await loadLobby()
    } catch (e) {
      alert(e.message)
    }
  }, [sessionId, loadLobby])

  const handleAddBot = useCallback(async () => {
    try {
      await api(`/api/sessions/${sessionId}/lobby/add-bot`, { method: 'POST' })
      await loadLobby()
    } catch (e) {
      alert(e.message)
    }
  }, [sessionId, loadLobby])

  const handleStart = useCallback(async () => {
    setStarting(true)
    try {
      const data = await api(`/api/game/${sessionId}/start`, {
        method: 'POST',
        body: JSON.stringify({ auto_fill_bots: autoFill, disabled_cards: disabledCards }),
      })
      onGameStart(data)
    } catch (e) {
      alert(e.message)
      setStarting(false)
    }
  }, [sessionId, onGameStart, autoFill, disabledCards])

  const handleCloseRoom = useCallback(async () => {
    if (!confirm('Закрыть комнату для всех игроков?')) return
    try {
      await api(`/api/sessions/${sessionId}`, { method: 'DELETE' })
    } catch (e) {
      alert(e.message)
    }
  }, [sessionId])

  if (!lobby) {
    return (
      <div className="session-screen">
        <div className="session-container">
          <h1>МАЧИ КОРО</h1>
          <div className="loading">Загрузка комнаты...</div>
        </div>
      </div>
    )
  }

  const players = (lobby.players || []).map((p, i) => ({ ...p, idx: i }))
  const playerCount = players.length
  const maxPlayers = lobby.max_players
  const isFull = playerCount >= maxPlayers
  const botCount = players.filter((p) => p.is_bot).length
  const humanCount = playerCount - botCount
  const isCreator = lobby.your_index === 0
  const willAdd = autoFill && playerCount < maxPlayers ? maxPlayers - playerCount : 0

  return (
    <div className="session-screen">
      <div className="session-container lobby-container">
        <h1>МАЧИ КОРО</h1>
        <p className="subtitle">Комната: {sessionId}</p>

        <div className="lobby-info">
          Игроки: <strong>{playerCount} / {maxPlayers}</strong>
          {botCount > 0 && (
            <span> (из них ботов: <strong>{botCount}</strong>)</span>
          )}
        </div>

        <div className="lobby-players">
          {players.map((p) => (
            <div key={p.idx} className="lobby-player-row">
              <span className="lpp-icon">
                {p.idx === 0 ? '👑' : (p.is_bot ? '🤖' : '👤')}
              </span>
              <span className="lpp-name">{p.name}</span>
              {p.idx === 0 && <span className="lpp-badge">Создатель</span>}
              {p.is_bot && <span className="lpp-badge" style={{ background: 'var(--purple)' }}>Бот</span>}
              {lobby.your_index === p.idx && <span className="lpp-badge" style={{ background: 'var(--green)' }}>Это вы</span>}
              {isCreator && p.idx > 0 && (
                <button
                  className="btn-small"
                  onClick={() => handleRemovePlayer(p)}
                  title={p.is_bot ? 'Удалить бота' : 'Удалить игрока'}
                  style={{ marginLeft: 'auto', color: 'var(--red)' }}
                >
                  ✕
                </button>
              )}
            </div>
          ))}
        </div>

        {isCreator && !isFull && (
          <button className="btn-secondary lobby-add-bot" onClick={handleAddBot}>
            🤖 Добавить бота
          </button>
        )}

        {!hasJoined && !isFull && (
          <div className="lobby-join">
            <input
              value={joinName}
              onChange={(e) => setJoinName(e.target.value)}
              onKeyDown={(e) => e.key === 'Enter' && handleJoin()}
              placeholder="Ваше имя"
            />
            <button className="btn-primary" onClick={handleJoin}>Войти</button>
          </div>
        )}
        {!hasJoined && isFull && (
          <div className="lobby-full">Комната заполнена</div>
        )}
        {hasJoined && (
          <div className="lobby-full" style={{ color: 'var(--text)' }}>Ожидание начала игры...</div>
        )}

        {isCreator && (
          <label className="lobby-autofill">
            <input
              type="checkbox"
              checked={autoFill}
              onChange={(e) => setAutoFill(e.target.checked)}
            />
            Авто-добор ботов до максимума
          </label>
        )}

        {willAdd > 0 && (
          <div className="lobby-bots-info">
            При старте будет добавлено <strong>{willAdd}</strong> {willAdd === 1 ? 'бот' : 'бота(ов)'} до максимума
          </div>
        )}

        {error && <div className="error-banner">{error}</div>}

        <div className="lobby-actions">
          {isCreator && (
            <button
              className="btn-primary"
              onClick={handleStart}
              disabled={starting}
            >
              {starting ? '🎲 Запуск...' : '🎮 Начать игру'}
            </button>
          )}
          {isCreator && (
            <button className="btn-secondary" onClick={() => setShowCardSetup(true)}>
              🃏 Карты
            </button>
          )}
          <button className="btn-secondary" onClick={() => setShowShare(true)}>
            📤 Поделиться
          </button>
          {onBack && (
            <button className="btn-secondary" onClick={onBack}>
              ← К сессиям
            </button>
          )}
          {isCreator && (
            <button
              className="btn-secondary"
              onClick={handleCloseRoom}
              style={{ color: 'var(--red)' }}
            >
              ✕ Закрыть комнату
            </button>
          )}
        </div>
        {isHost && (
          <div className="lobby-host-badge">🖥️ Вы — хост. Другие игроки подключаются по ссылке.</div>
        )}
      </div>

      {showShare && <ShareSession sessionId={sessionId} onClose={() => setShowShare(false)} />}
      {showCardSetup && (
        <CardSetupModal
          initialDisabled={disabledCards}
          onApply={setDisabledCards}
          onClose={() => setShowCardSetup(false)}
        />
      )}
    </div>
  )
}
