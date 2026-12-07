import { useState, useEffect, useRef, useCallback } from 'react'
import { api } from '../api'
import { safeGet, safeRemove } from '../storage'
import DicePanel from './DicePanel'
import MarketPanel from './MarketPanel'
import PlayerList from './PlayerList'
import LogPanel from './LogPanel'
import MyCards from './MyCards'
import WinnerOverlay from './WinnerOverlay'
import LobbyScreen from './LobbyScreen'
import SwapModal from './SwapModal'
import ActionModal from './ActionModal'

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
  const [notice, setNotice] = useState(null)
  const [loading, setLoading] = useState(false)
  const [swapDismissed, setSwapDismissed] = useState(false)
  const [actionDismissed, setActionDismissed] = useState(false)
  const gameStateRef = useRef(gameState)
  const errorTimerRef = useRef(null)
  const wsRef = useRef(null)
  const wsRetryRef = useRef(0)
  const wsRetryTimerRef = useRef(null)
  const logIdRef = useRef(0)
  const lastLogBatchRef = useRef({ key: '', time: 0 })
  const titleTimerRef = useRef(null)
  const sessionEndedRef = useRef(false)
  const noticeTimerRef = useRef(null)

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

  useEffect(() => {
    if (gameState && !gameState.swap_pending) {
      setSwapDismissed(false)
    }
  }, [gameState])

  useEffect(() => {
    if (gameState && !(gameState.move_pending || gameState.demolish_pending || gameState.renovate_pending || gameState.exhibit_pending)) {
      setActionDismissed(false)
    }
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

  // NOTE: declared before connectWs because connectWs depends on it
  // (referencing a const declared later throws a TDZ ReferenceError).
  const handleSessionEnded = useCallback((reason) => {
    if (sessionEndedRef.current) return
    sessionEndedRef.current = true
    safeRemove(`mochi_token_${sessionId}`)
    if (wsRef.current) {
      wsRef.current.onclose = null
      wsRef.current.close()
    }
    if (wsRetryTimerRef.current) clearTimeout(wsRetryTimerRef.current)
    setNotice(reason === 'session_not_found' ? 'Комната больше не существует' : 'Хост закрыл комнату')
    if (noticeTimerRef.current) clearTimeout(noticeTimerRef.current)
    noticeTimerRef.current = setTimeout(() => onBack(), 1500)
  }, [sessionId, onBack])

  const connectWs = useCallback(() => {
    const token = safeGet(`mochi_token_${sessionId}`)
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
        if (data.type === 'session_ended') {
          handleSessionEnded(data.reason)
          return
        }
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
      if (sessionEndedRef.current) return
      const delay = Math.min(1000 * Math.pow(2, wsRetryRef.current), 30000)
      wsRetryRef.current += 1
      if (wsRetryTimerRef.current) clearTimeout(wsRetryTimerRef.current)
      wsRetryTimerRef.current = setTimeout(connectWs, delay)
    }

    ws.onerror = (e) => {
      console.error('ws error', e)
    }
  }, [sessionId, applyServerState, handleSessionEnded])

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

  const handleCloseRoom = useCallback(async () => {
    if (!confirm('Закрыть комнату для всех игроков?')) return
    try {
      await api(`/api/sessions/${sessionId}`, { method: 'DELETE' })
    } catch (e) {
      alert(e.message)
    }
  }, [sessionId])

  const handleRoll = useCallback(async (diceCount, useHarbor) => {
    setLoading(true)
    try {
      let data = await api(`/api/game/${sessionId}/roll`, {
        method: 'POST',
        body: JSON.stringify({ dice_count: diceCount, use_harbor: !!useHarbor }),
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

  const handleSwap = useCallback(async (targetPlayer, giveCardID, takeCardID) => {
    setLoading(true)
    try {
      const data = await api(`/api/game/${sessionId}/swap`, {
        method: 'POST',
        body: JSON.stringify({ target_player: targetPlayer, give_card_id: giveCardID, take_card_id: takeCardID }),
      })
      await updateState({ data })
    } catch (e) {
      setError(e.message)
    } finally {
      setLoading(false)
    }
  }, [sessionId, updateState])

  const handleCardAction = useCallback(async (action, params) => {
    setLoading(true)
    try {
      const data = await api(`/api/game/${sessionId}/action`, {
        method: 'POST',
        body: JSON.stringify({ action, ...params }),
      })
      await updateState({ data })
    } catch (e) {
      setError(e.message)
    } finally {
      setLoading(false)
    }
  }, [sessionId, updateState])

  const handleInvest = useCallback(async () => {
    await handleCardAction('invest', {})
  }, [handleCardAction])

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
    return (
      <>
        {notice && <div className="notice-banner">{notice}</div>}
        <LobbyScreen
          sessionId={sessionId}
          onGameStart={handleGameStart}
          onSessionEnded={handleSessionEnded}
          onBack={onBack}
        />
      </>
    )
  }

  return (
    <div className="game-screen">
      {notice && <div className="notice-banner">{notice}</div>}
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
          {gameState && gameState.your_id === 0 && (
            <button
              className="btn-small"
              onClick={handleCloseRoom}
              title="Закрыть комнату для всех"
              style={{ color: 'var(--red)' }}
            >
              ✕ Закрыть комнату
            </button>
          )}
          <button className="btn-small" onClick={handleBack}>← К сессиям</button>
        </div>
      </header>

      {gameState ? (
        <div className="game-layout">
          <DicePanel
            state={gameState}
            isMyTurn={gameState.current_player?.id === gameState.your_id}
            onRoll={handleRoll}
            onReroll={handleReroll}
            onContinue={handleContinue}
            onSkip={handleSkip}
          />

          <MyCards
            cards={gameState.players?.find(p => p.id === gameState.your_id)?.cards || []}
            landmarks={gameState.players?.find(p => p.id === gameState.your_id)?.landmarks || []}
          />

          <PlayerList
            players={gameState.players}
            state={gameState}
            yourID={gameState.your_id}
          />

          <MarketPanel
            state={gameState}
            onBuyMarket={handleBuyMarket}
            onBuyLandmark={handleBuyLandmark}
          />

          <LogPanel log={eventLog} />
        </div>
      ) : null}

      {gameState?.winner && (
        <WinnerOverlay winner={gameState.winner} onClose={onBack} />
      )}

      {gameState && gameState.swap_pending && isMyTurnNow(gameState) && gameState.phase === 'buy' && !swapDismissed && (
        <SwapModal
          state={gameState}
          onSwap={handleSwap}
          onSkip={() => setSwapDismissed(true)}
        />
      )}

      {gameState && pendingAction(gameState) && isMyTurnNow(gameState) && gameState.phase === 'buy' && !actionDismissed && (
        <ActionModal
          action={pendingAction(gameState)}
          state={gameState}
          onAction={(params) => handleCardAction(pendingAction(gameState), params)}
          onSkip={() => setActionDismissed(true)}
        />
      )}

      {gameState && gameState.can_invest && isMyTurnNow(gameState) && gameState.phase === 'buy' && (
        <div className="invest-bar">
          <button className="btn-secondary" onClick={handleInvest}>
            📈 Инвестировать 1 (вложено: {gameState.invested_coins})
          </button>
        </div>
      )}
    </div>
  )
}

function isMyTurnNow(state) {
  return state.current_player?.id === state.your_id
}

function pendingAction(state) {
  if (state.move_pending) return 'move'
  if (state.demolish_pending) return 'demolish'
  if (state.renovate_pending) return 'renovate'
  if (state.exhibit_pending) return 'exhibit'
  return null
}
