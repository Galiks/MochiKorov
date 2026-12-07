import { useState, useEffect, useRef, useCallback } from 'react'
import { api } from '../api'
import DicePanel from './DicePanel'
import MarketPanel from './MarketPanel'
import PlayerList from './PlayerList'
import LogPanel from './LogPanel'
import WinnerOverlay from './WinnerOverlay'
import LobbyScreen from './LobbyScreen'

const BASE_TITLE = 'МАЧИ КОРО'
const MY_TURN_TITLE = '🎲 Твой ход! — МАЧИ КОРО'

function promptIncomeChoices(state) {
  const choices = {}
  const activeCards = state?.current_player?.cards || []
  if (activeCards.some(card => card.id === 'tv_station') && state?.dice?.sum === 6) {
    const opponents = (state.players || []).filter(player => player.id !== state.your_id)
    const selected = window.prompt(
      `Телестанция: ID игрока для кражи (пусто — самый богатый):\n${opponents.map(player => `${player.id}: ${player.name} (${player.money})`).join('\n')}`,
      ''
    )
    if (selected !== null && selected.trim() !== '') choices.tv_target_id = Number(selected)
  }
  if (activeCards.some(card => card.id === 'business_center') && state?.dice?.sum === 6) {
    const opponents = (state.players || []).filter(player => player.id !== state.your_id)
    const eligible = (cards) => (cards || []).filter(card => card.type !== 'landmark' && card.color !== 'Purple')
    const target = window.prompt(
      `Деловой центр: ID игрока для обмена (пусто — отказаться):\n${opponents.map(player => `${player.id}: ${player.name}`).join('\n')}`,
      ''
    )
    if (target !== null && target.trim() !== '') {
      const targetPlayer = opponents.find(player => player.id === Number(target))
      const targetCards = eligible(targetPlayer?.cards)
      const ownCards = eligible(activeCards)
      const take = window.prompt(
        `Карта игрока ${targetPlayer?.name || target} (ID: название):\n${targetCards.map(card => `${card.id}: ${card.name}`).join('\n')}`,
        ''
      )
      const give = window.prompt(
        `Ваша карта (ID: название):\n${ownCards.map(card => `${card.id}: ${card.name}`).join('\n')}`,
        ''
      )
      if (take && give) {
        choices.business_target_id = Number(target)
        choices.business_take_card_id = take.trim()
        choices.business_give_card_id = give.trim()
      }
    }
  }
  return choices
}

export default function GameScreen({ sessionId, onBack }) {
  const [gameState, setGameState] = useState(null)
  const [gameStarted, setGameStarted] = useState(false)
  const [eventLog, setEventLog] = useState([])
  const [error, setError] = useState(null)
  const [loading, setLoading] = useState(false)
  const gameStateRef = useRef(gameState)
  const errorTimerRef = useRef(null)
  const wsRef = useRef(null)
  const wsRetryRef = useRef(0)
  const wsRetryTimerRef = useRef(null)
  const logIdRef = useRef(0)
  const lastLogBatchRef = useRef({ key: '', time: 0 })
  const titleTimerRef = useRef(null)

  useEffect(() => {
    if (error) {
      if (errorTimerRef.current) clearTimeout(errorTimerRef.current)
      errorTimerRef.current = setTimeout(() => setError(null), 5000)
    }
    return () => {
      if (errorTimerRef.current) clearTimeout(errorTimerRef.current)
    }
  }, [error])

  useEffect(() => {
    gameStateRef.current = gameState
  }, [gameState])

  const appendLogs = useCallback((lines) => {
    if (!lines || lines.length === 0) return
    const key = lines.join('\u0000')
    const now = Date.now()
    if (key === lastLogBatchRef.current.key && now - lastLogBatchRef.current.time < 1000) {
      return
    }
    lastLogBatchRef.current = { key, time: now }
    setEventLog(prev => [...prev, ...lines.map(msg => ({
      id: ++logIdRef.current,
      text: msg,
      time: new Date().toLocaleTimeString('ru'),
    }))])
  }, [])

  const applyServerState = useCallback((data) => {
    setGameState(data)
    setGameStarted(true)
    appendLogs(data.log)
  }, [appendLogs])

  const refreshGame = useCallback(async () => {
    try {
      const data = await api(`/api/game/${sessionId}/state`)
      applyServerState(data)
    } catch (e) {
      if (e.message.includes('no game data') || e.message.includes('not found')) {
        setGameStarted(false)
        return
      }
      console.error(e)
    }
  }, [sessionId, applyServerState])

  useEffect(() => {
    refreshGame()
  }, [refreshGame])

  useEffect(() => {
    if (gameStarted) return
    const interval = setInterval(refreshGame, 2000)
    return () => clearInterval(interval)
  }, [gameStarted, refreshGame])

  const connectWs = useCallback(() => {
    const token = localStorage.getItem(`mochi_token_${sessionId}`)
    if (!token) return

    const proto = window.location.protocol === 'https:' ? 'wss' : 'ws'
    const url = `${proto}://${window.location.host}/api/game/${sessionId}/ws?token=${encodeURIComponent(token)}`
    const ws = new WebSocket(url)
    wsRef.current = ws

    ws.onopen = () => {
      wsRetryRef.current = 0
    }

    ws.onmessage = (e) => {
      try {
        const data = JSON.parse(e.data)
        if (data.error) {
          setError(data.error)
          return
        }
        applyServerState(data)
      } catch (err) {
        console.error('ws message', err)
      }
    }

    ws.onclose = () => {
      wsRef.current = null
      const delay = Math.min(1000 * Math.pow(2, wsRetryRef.current), 30000)
      wsRetryRef.current += 1
      if (wsRetryTimerRef.current) clearTimeout(wsRetryTimerRef.current)
      wsRetryTimerRef.current = setTimeout(connectWs, delay)
    }

    ws.onerror = (e) => {
      console.error('ws error', e)
    }
  }, [sessionId, applyServerState])

  useEffect(() => {
    connectWs()
    return () => {
      if (wsRef.current) wsRef.current.close()
      if (wsRetryTimerRef.current) clearTimeout(wsRetryTimerRef.current)
    }
  }, [connectWs])

  const updateState = useCallback(async ({ data, appendLog } = {}) => {
    if (data) {
      applyServerState(data)
    }
  }, [applyServerState])

  const endTurnAndAI = useCallback(async (buyState) => {
    if (buyState.game_over) {
      await updateState({ data: buyState })
      return
    }

    try {
      const data = await api(`/api/game/${sessionId}/end-turn`, { method: 'POST' })
      await updateState({ data })
    } catch (e) {
      setError(e.message)
    }
  }, [sessionId, updateState])

  const handleBack = useCallback(async () => {
    await api(`/api/sessions/${sessionId}/game`, {
      method: 'PUT',
      body: JSON.stringify(gameStateRef.current),
    }).catch(() => {})
    onBack()
  }, [sessionId, onBack])

  const handleRoll = useCallback(async (diceCount) => {
    setLoading(true)
    try {
      let data = await api(`/api/game/${sessionId}/roll`, {
        method: 'POST',
        body: JSON.stringify({ dice_count: diceCount }),
      })
      await updateState({ data })
    } catch (e) {
      setError(e.message)
    } finally {
      setLoading(false)
    }
  }, [sessionId, updateState])

  const handleReroll = useCallback(async (selectedDice) => {
    setLoading(true)
    try {
      const data = await api(`/api/game/${sessionId}/reroll`, {
        method: 'POST',
        body: JSON.stringify({
          indices: selectedDice.length > 0 ? selectedDice : null,
        }),
      })
      await updateState({ data })
    } catch (e) {
      setError(e.message)
    } finally {
      setLoading(false)
    }
  }, [sessionId, updateState])

  const handleContinue = useCallback(async (useHarbor = false) => {
    setLoading(true)
    try {
      const data = await api(`/api/game/${sessionId}/collect`, {
        method: 'POST',
        body: JSON.stringify({
          ...promptIncomeChoices(gameStateRef.current),
          use_harbor: useHarbor,
        }),
      })
      await updateState({ data })
    } catch (e) {
      setError(e.message)
    } finally {
      setLoading(false)
    }
  }, [sessionId, updateState])

  const handleBuyMarket = useCallback(async (cardId) => {
    setLoading(true)
    try {
      const data = await api(`/api/game/${sessionId}/buy`, {
        method: 'POST',
        body: JSON.stringify({ type: 'market', card_id: cardId }),
      })
      await endTurnAndAI(data)
    } catch (e) {
      setError(e.message)
    } finally {
      setLoading(false)
    }
  }, [sessionId, endTurnAndAI])

  const handleBuyLandmark = useCallback(async (index) => {
    setLoading(true)
    try {
      const data = await api(`/api/game/${sessionId}/buy`, {
        method: 'POST',
        body: JSON.stringify({ type: 'landmark', index }),
      })
      await endTurnAndAI(data)
    } catch (e) {
      setError(e.message)
    } finally {
      setLoading(false)
    }
  }, [sessionId, endTurnAndAI])

  const handleSkip = useCallback(async () => {
    setLoading(true)
    try {
      const data = await api(`/api/game/${sessionId}/buy`, {
        method: 'POST',
        body: JSON.stringify({ type: 'skip' }),
      })
      await endTurnAndAI(data)
    } catch (e) {
      setError(e.message)
    } finally {
      setLoading(false)
    }
  }, [sessionId, endTurnAndAI])

  const handleGameStart = useCallback((data) => {
    setGameState(data)
    setGameStarted(true)
  }, [])

  useEffect(() => {
    if (!gameState) return
    const isMyTurn = gameState.current_player?.id === gameState.your_id
    const canAct = gameState.can_roll || gameState.can_buy || gameState.can_reroll
    const myTurnNow = isMyTurn && canAct && !gameState.game_over

    if (myTurnNow) {
      document.title = MY_TURN_TITLE
      if (document.hidden && !titleTimerRef.current) {
        let on = true
        titleTimerRef.current = setInterval(() => {
          document.title = on ? '🔔 ХОДИ!' : MY_TURN_TITLE
          on = !on
        }, 1000)
      }
    } else {
      document.title = BASE_TITLE
      if (titleTimerRef.current) {
        clearInterval(titleTimerRef.current)
        titleTimerRef.current = null
      }
    }

    return () => {
      if (titleTimerRef.current) {
        clearInterval(titleTimerRef.current)
        titleTimerRef.current = null
      }
    }
  }, [gameState])

  useEffect(() => {
    const onVis = () => {
      if (!document.hidden && titleTimerRef.current) {
        clearInterval(titleTimerRef.current)
        titleTimerRef.current = null
        document.title = MY_TURN_TITLE
      }
    }
    document.addEventListener('visibilitychange', onVis)
    return () => {
      document.removeEventListener('visibilitychange', onVis)
      document.title = BASE_TITLE
    }
  }, [])

  if (!gameStarted) {
    return <LobbyScreen sessionId={sessionId} onGameStart={handleGameStart} />
  }

  return (
    <div className="game-screen">
      {error && <div className="error-banner">{error}</div>}
      {loading && <div className="loading-overlay"><div className="spinner" /></div>}
      <header>
        <div className="header-left">
          <span className="game-title">МАЧИ КОРО</span>
          <span className="session-badge">{sessionId}</span>
        </div>
        <div className="header-right">
          {gameState && (
            <span className="turn-display">Ход {gameState.turn + 1}</span>
          )}
          <button className="btn-small" onClick={handleBack}>← К сессиям</button>
        </div>
      </header>

      {gameState ? (
        <div className="game-layout">
          <PlayerList
            players={gameState.players}
            state={gameState}
            yourID={gameState.your_id}
          />

          <main className="panel-center">
            <MarketPanel
              state={gameState}
              onBuyMarket={handleBuyMarket}
              onBuyLandmark={handleBuyLandmark}
            />
            <DicePanel
              state={gameState}
              onRoll={handleRoll}
              onReroll={handleReroll}
              onContinue={handleContinue}
              onSkip={handleSkip}
            />
          </main>

          <LogPanel log={eventLog} />
        </div>
      ) : null}

      {gameState?.winner && (
        <WinnerOverlay winner={gameState.winner} onClose={onBack} />
      )}
    </div>
  )
}
