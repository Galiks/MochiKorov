import { useState } from 'react'
import { ICONS, CARD_COLORS } from '../constants'

const TITLES = {
  move: '🚚 Переездная компания',
  demolish: '🏗️ Снос компания',
  renovate: '🔧 Реновация',
  exhibit: '🏛️ Выставочный зал',
}

// Renders a picker for cards of one player.
function CardChips({ cards, selected, onSelect, disabled }) {
  return (
    <div className="swap-picker-cards">
      {(cards || []).map((c, i) => {
        const col = CARD_COLORS[c.color] || 'blue'
        return (
          <div
            key={c.id + i}
            className={`hand-mini-card color-${col}${selected === c.id ? ' selected' : ''}`}
            onClick={() => !disabled && onSelect(c.id)}
            title={`${c.name} | 💰${c.price}`}
          >
            <div className="hmc-icon">{ICONS[c.icon] || '?'}</div>
            <div className="hmc-name">{c.name}</div>
          </div>
        )
      })}
    </div>
  )
}

export default function ActionModal({ action, state, onAction, onSkip }) {
  const players = state.players || []
  const me = players.find((p) => p.id === state.your_id)
  const [targetId, setTargetId] = useState(null)
  const [cardId, setCardId] = useState(null)

  const isMove = action === 'move'
  const target = players.find((p) => p.id === targetId)

  let myPickable = []
  if (isMove) {
    myPickable = (me?.cards || []).filter((c) => c.color !== 'Purple')
  } else if (action === 'renovate' || action === 'exhibit') {
    // All non-purple establishment types.
    myPickable = (me?.cards || []).filter((c) => c.color !== 'Purple')
  } else if (action === 'demolish') {
    myPickable = (me?.landmarks || []).filter((c) => c.id !== 'city_hall')
  }

  const targetPickable = target ? (target.cards || []).filter((c) => c.color !== 'Purple') : []
  const canSubmit = isMove ? (targetId !== null && cardId !== null) : cardId !== null

  const submit = () => {
    onAction(isMove ? { target_player: targetId, give_card_id: cardId } : { card_id: cardId })
  }

  return (
    <div className="modal-overlay" onClick={(e) => e.target === e.currentTarget && onSkip()}>
      <div className="modal-box action-modal">
        <h2>{TITLES[action] || 'Действие'}</h2>
        <p className="cdm-description">
          {isMove
            ? 'Выберите игрока и предприятие для передачи.'
            : action === 'demolish'
              ? 'Выберите достопримечательность для сноса.'
              : action === 'renovate'
                ? 'Выберите тип предприятий для закрытия на реновацию.'
                : 'Выберите предприятие для активации вместо выставочного зала.'}
        </p>

        {isMove && (
          <div className="swap-targets">
            {players.filter((p) => p.id !== state.your_id).map((p) => (
              <button
                key={p.id}
                className={`btn-dice${targetId === p.id ? ' active' : ''}`}
                onClick={() => { setTargetId(p.id); setCardId(null) }}
              >
                {p.name} ({p.cards?.length || 0} карт)
              </button>
            ))}
          </div>
        )}

        {isMove && targetId !== null && (
          <div className="swap-picker">
            <div className="swap-picker-label">Ваши карты (отдать {target?.name}):</div>
            <CardChips cards={myPickable} selected={cardId} onSelect={setCardId} />
          </div>
        )}

        {!isMove && myPickable.length > 0 && (
          <div className="swap-picker">
            <div className="swap-picker-label">Выбор:</div>
            <CardChips cards={myPickable} selected={cardId} onSelect={setCardId} />
          </div>
        )}

        <div className="cc-actions">
          <button className="btn-primary" disabled={!canSubmit} onClick={submit}>
            Подтвердить
          </button>
          <button className="btn-secondary" onClick={onSkip}>Пропустить</button>
        </div>
      </div>
    </div>
  )
}