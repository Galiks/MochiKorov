import { ICONS, CARD_COLORS } from '../constants'

function groupCards(cards) {
  const grouped = {}
  for (const c of cards) {
    if (!grouped[c.id]) grouped[c.id] = { card: c, count: 0 }
    grouped[c.id].count++
  }
  return Object.values(grouped)
}

export default function PlayerList({ players, state, yourID }) {
  const renderPlayerSummary = (p) => {
    const cards = p.cards || []
    const grouped = groupCards(cards)
    const landmarks = p.landmarks || []
    return (
      <div key={p.id} className={`player-card ${p.is_current ? 'active' : ''}`}>
        <div className="p-name">{p.is_current ? '▶ ' : ''}{p.name}{p.id === yourID ? ' (это вы)' : ''}</div>
        <div className="p-money">💰 {p.money} монет</div>
        <div className="p-stats">
          🏛️ {p.landmark_count}/{state?.total_landmarks || 7} · 🃏 {cards.length} карт
          {p.can_roll_two_dice ? ' · 🎲2' : ''}
          {p.can_roll_three_dice ? ' · 🎲3' : ''}
          {p.can_reroll ? ' · 🔄' : ''}
          {p.shopping_mall ? ' · 🏪' : ''}
          {p.can_use_harbor ? ' · ⚓' : ''}
        </div>
        {landmarks.filter((lm) => lm.price > 0).length > 0 && (
          <div className="p-landmarks">
            {landmarks.filter((lm) => lm.price > 0).map((lm) => (
              <span key={lm.id} className="mini-landmark" title={lm.name}>
                🏛️ {lm.name}
              </span>
            ))}
          </div>
        )}
        <div className="p-cards">
          {grouped.map((g) => {
            const c = g.card
            const color = CARD_COLORS[c.color] || 'blue'
            return (
              <span
                key={c.id}
                className={`mini-card color-${color}`}
                title={`${c.name} ×${g.count} | 🎲${(c.numbers || []).join(',')} | 💰${c.price}`}
              >
                {g.count}{ICONS[c.icon] || '?'}
              </span>
            )
          })}
        </div>
      </div>
    )
  }

  return (
    <aside className="panel-players">
      <h3>Игроки</h3>
      <div>
        {players.map(renderPlayerSummary)}
      </div>
    </aside>
  )
}
