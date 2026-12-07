import { ICONS, CARD_COLORS, EFFECT_NAMES, CARD_DESCRIPTIONS } from '../constants'

// Universal card template (in the style of the Machi Koro cards):
// colored frame by type, icon, name, activation numbers, price, effect.
export default function CardFace({ card, count, size = 'full', showDescription = false }) {
  const c = card
  const icon = ICONS[c.icon] || '❓'
  const color = CARD_COLORS[c.color] || 'blue'
  const isLandmark = c.type === 'landmark' || c.color === 'Landmark'
  const effectName = EFFECT_NAMES[c.effect_type] || ''
  const effectDesc = c.effect_type
    ? `${c.effect_value > 0 ? '+' : ''}${c.effect_value} ${effectName}`.trim()
    : `${c.effect_value > 0 ? '+' : ''}${c.effect_value} монет`
  const description = c.description || CARD_DESCRIPTIONS[c.id] || effectDesc

  return (
    <div className={`card-face card-${color} size-${size}`}>
      <div className="cf-top">
        <span className="cf-badge">{isLandmark ? 'Достопримечательность' : c.color}</span>
      </div>
      <div className="cf-icon"><span className="cf-icon-disc">{icon}</span></div>
      <div className="cf-name">{c.name}</div>
      {c.numbers && c.numbers.length > 0 && (
        <div className="cf-dice">🎲 {c.numbers.join(' · ')}</div>
      )}
      {size === 'full' && (
        <div className="cf-effect">
          {effectName ? effectDesc : CARD_DESCRIPTIONS[c.id] || '—'}
        </div>
      )}
      <div className="cf-bottom">
        <span className="cf-price">💰 {c.price}</span>
        {count > 1 && <span className="cf-stock">×{count}</span>}
      </div>
      {showDescription && <p className="cf-description">{description}</p>}
    </div>
  )
}