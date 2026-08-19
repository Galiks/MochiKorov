import { ICONS, CARD_COLORS, EFFECT_NAMES, CARD_DESCRIPTIONS } from '../constants'

export default function CardDetailModal({ card, count, onBuy, onClose }) {
  const c = card
  const icon = ICONS[c.icon] || '❓'
  const color = CARD_COLORS[c.color] || 'blue'
  const effectName = EFFECT_NAMES[c.effect_type] || ''
  const effectDesc = c.effect_type
    ? `+${c.effect_value} ${effectName}`
    : `+${c.effect_value} монет`
  const description = CARD_DESCRIPTIONS[c.id] || effectDesc

  return (
    <div className="modal-overlay" onClick={(e) => e.target === e.currentTarget && onClose()}>
      <div className="modal-box card-detail-modal">
        <div className={`cdm-card color-${color}`}>
          <span className="mc-badge">{c.color}</span>
          <div className="cdm-icon">{icon}</div>
          <div className="cdm-name">{c.name}</div>
          {c.numbers && (
            <div className="cdm-dice">🎲 {c.numbers.join(', ')}</div>
          )}
          <div className="cdm-price">💰 {c.price} монет</div>
          {effectName && (
            <div className="cdm-effect">{effectDesc}</div>
          )}
          {count > 1 && (
            <div className="cdm-count">В наличии: ×{count}</div>
          )}
        </div>

        <p className="cdm-description">{description}</p>

        <div className="cc-actions">
          <button className="btn-primary" onClick={onBuy}>Купить</button>
          <button className="btn-secondary" onClick={onClose}>Отмена</button>
        </div>
      </div>
    </div>
  )
}
