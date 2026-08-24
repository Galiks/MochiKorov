import { useState } from 'react'
import { ICONS, CARD_COLORS } from '../constants'

function CardPicker({ label, cards, selected, onSelect, myCards }) {
  const col = CARD_COLORS[cards[0]?.color] || 'blue'
  return (
    <div className="swap-picker">
      <div className="swap-picker-label">{label}</div>
      <div className="swap-picker-cards">
        {cards.map((c, i) => (
          <div
            key={c.id + i}
            className={`hand-mini-card color-${col}${selected === c.id ? ' selected' : ''}${myCards ? '' : ''}`}
            onClick={() => onSelect(c.id)}
            title={`${c.name} | 💰${c.price}`}
          >
            <div className="hmc-icon">{ICONS[c.icon] || '?'}</div>
            <div className="hmc-name">{c.name}</div>
          </div>
        ))}
      </div>
    </div>
  )
}

export default function SwapModal({ state, onSwap, onSkip }) {
  const players = state.players || []
  const me = players.find((p) => p.id === state.your_id)
  const [targetId, setTargetId] = useState(null)
  const [giveId, setGiveId] = useState(null)
  const [takeId, setTakeId] = useState(null)

  const target = players.find((p) => p.id === targetId)
  const mySwapable = (me?.cards || []).filter((c) => c.color !== 'Purple')
  const targetSwapable = (target?.cards || []).filter((c) => c.color !== 'Purple')

  const canSwap = targetId !== null && giveId !== null && takeId !== null

  return (
    <div className="modal-overlay" onClick={(e) => e.target === e.currentTarget && onSkip()}>
      <div className="modal-box swap-modal">
        <h2>🔄 Деловой центр — обмен</h2>
        <p className="cdm-description">
          Выберите игрока, карту, которую отдаёте, и карту, которую забираете.
        </p>

        <div className="swap-targets">
          {players.filter((p) => p.id !== state.your_id).map((p) => (
            <button
              key={p.id}
              className={`btn-dice${targetId === p.id ? ' active' : ''}`}
              onClick={() => { setTargetId(p.id); setTakeId(null) }}
            >
              {p.name} ({p.cards?.length || 0} карт)
            </button>
          ))}
        </div>

        {mySwapable.length > 0 && (
          <CardPicker label="Ваши карты (отдать):" cards={mySwapable} selected={giveId} onSelect={setGiveId} />
        )}
        {targetSwapable.length > 0 && (
          <CardPicker label={`Карты ${target?.name} (забрать):`} cards={targetSwapable} selected={takeId} onSelect={setTakeId} />
        )}

        <div className="cc-actions">
          <button
            className="btn-primary"
            disabled={!canSwap}
            onClick={() => canSwap && onSwap(targetId, giveId, takeId)}
          >
            Обменять
          </button>
          <button className="btn-secondary" onClick={onSkip}>Пропустить</button>
        </div>
      </div>
    </div>
  )
}