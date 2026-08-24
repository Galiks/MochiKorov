import { useEffect, useState } from 'react'
import { api } from '../api'
import { CARD_COLORS, PROTECTED_CARDS, expandDisabled } from '../constants'
import CardFace from './CardFace'

const COLOR_ORDER = ['Blue', 'Green', 'Red', 'Purple']

export default function CardSetupModal({ onClose, initialDisabled, onApply }) {
  const [establishments, setEstablishments] = useState([])
  const [landmarks, setLandmarks] = useState([])
  const [disabled, setDisabled] = useState(new Set(initialDisabled || []))
  const [lastNotice, setLastNotice] = useState(null)

  useEffect(() => {
    let cancelled = false
    Promise.all([api('/api/establishments'), api('/api/landmarks')])
      .then(([est, lm]) => {
        if (cancelled) return
        setEstablishments(est.cards || [])
        setLandmarks(lm.cards || [])
      })
      .catch((e) => console.error('load cards', e))
    return () => { cancelled = true }
  }, [])

  const toggleCard = (id) => {
    if (PROTECTED_CARDS[id]) return
    setDisabled((prev) => {
      const next = new Set(prev)
      if (next.has(id)) {
        next.delete(id)
      } else {
        next.add(id)
        // Disable dependents of the card being switched off.
        const expanded = expandDisabled([...next])
        const newlyOff = expanded.filter((x) => !prev.has(x) && x !== id)
        if (newlyOff.length > 0) {
          setLastNotice(`Выключены зависимые карты: ${newlyOff.join(', ')}`)
        }
        expanded.forEach((x) => next.add(x))
      }
      return next
    })
  }

  const renderGroup = (colorName, cards) => {
    const col = CARD_COLORS[colorName] || 'blue'
    const group = cards.filter((c) => c.color === colorName)
    if (group.length === 0) return null
    return (
      <div key={colorName} className={`cardset-group cardset-${col}`}>
        <div className="cardset-group-title">{colorName}</div>
        <div className="cardset-grid">
          {group.map((c) => {
            const off = disabled.has(c.id)
            const protectedCard = PROTECTED_CARDS[c.id]
            return (
              <label
                key={c.id}
                className={`cardset-item${off ? ' off' : ''}${protectedCard ? ' protected' : ''}`}
                title={protectedCard ? 'Стартовая карта — нельзя выключить' : undefined}
              >
                <input
                  type="checkbox"
                  checked={!off}
                  disabled={protectedCard}
                  onChange={() => toggleCard(c.id)}
                />
                <CardFace card={c} size="mini" />
              </label>
            )
          })}
        </div>
      </div>
    )
  }

  const apply = () => {
    onApply(expandDisabled([...disabled]))
    onClose()
  }

  return (
    <div className="modal-overlay" onClick={(e) => e.target === e.currentTarget && onClose()}>
      <div className="modal-box cardset-modal">
        <h1>🃏 Настройка карт</h1>
        <p className="cdm-description">
          Выключите карты, которые не хотите видеть в игре. При выключении карты автоматически
          выключаются карты, которые от неё зависят (например, Виноградник → Винный завод).
        </p>
        {lastNotice && <div className="notice-banner">{lastNotice}</div>}

        <div className="cardset-body">
          {COLOR_ORDER.map((color) => renderGroup(color, establishments))}
          {renderGroup('Достопримечательности', landmarks.map((lm) => ({ ...lm, color: 'Достопримечательности' })))}
        </div>

        <div className="cc-actions">
          <button className="btn-primary" onClick={apply}>Применить</button>
          <button className="btn-secondary" onClick={onClose}>Отмена</button>
        </div>
      </div>
    </div>
  )
}