import { useState } from 'react'
import { ICONS, CARD_COLORS, EFFECT_NAMES } from '../constants'

const COLOR_ORDER = ['Blue', 'Green', 'Red', 'Purple']

function groupCardsByColor(cards) {
  const byColor = {}
  for (const c of cards) {
    if (!byColor[c.color]) byColor[c.color] = {}
    if (!byColor[c.color][c.id]) byColor[c.color][c.id] = { card: c, count: 0 }
    byColor[c.color][c.id].count++
  }
  return byColor
}

export default function MyCards({ cards, landmarks }) {
  const [collapsedColors, setCollapsedColors] = useState(new Set())

  const toggleColor = (color) => {
    setCollapsedColors(prev => {
      const next = new Set(prev)
      if (next.has(color)) next.delete(color)
      else next.add(color)
      return next
    })
  }

  return (
    <aside className="panel-cards">
      <h3>Мои карты</h3>
      <div className="player-hand">
        {(() => {
          const byColor = groupCardsByColor(cards || [])
          return COLOR_ORDER.map(colorName => {
            const colorGroups = byColor[colorName]
            if (!colorGroups || Object.keys(colorGroups).length === 0) return null
            const col = CARD_COLORS[colorName] || 'blue'
            const isCollapsed = collapsedColors.has(colorName)
            return (
              <div key={colorName}>
                <div
                  className={`color-group-header${isCollapsed ? ' collapsed' : ''}`}
                  onClick={() => toggleColor(colorName)}
                >
                  <span className={`mini-color ${col}`}></span>
                  <span>{colorName}</span>
                  <span className="cg-arrow">{isCollapsed ? '▶' : '▼'}</span>
                </div>
                {!isCollapsed && (
                  <div className="hand-cards-grid">
                    {Object.values(colorGroups).map((g) => {
                      const c = g.card
                      const tip = `${c.name} | 🎲${(c.numbers || []).join(',')} | 💰${c.price} | ${EFFECT_NAMES[c.effect_type] || 'доход'} +${c.effect_value}`
                      return (
                        <div
                          key={c.id}
                          className={`hand-mini-card color-${col}`}
                          title={tip}
                        >
                          <div className="hmc-icon">{ICONS[c.icon] || '?'}</div>
                          <div className="hmc-name">{c.name}</div>
                          <div className="hmc-count">×{g.count}</div>
                        </div>
                      )
                    })}
                  </div>
                )}
              </div>
            )
          })
        })()}
        {(landmarks || []).map((lm) =>
          lm.price > 0 ? (
            <div key={lm.id} className="hand-card purchased">
              🏛️ {lm.name} ✔
            </div>
          ) : null
        )}
      </div>
    </aside>
  )
}
