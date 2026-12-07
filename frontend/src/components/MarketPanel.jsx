import { useState } from 'react'
import { CARD_COLORS } from '../constants'
import CardDetailModal from './CardDetailModal'
import CardFace from './CardFace'

const COLOR_ORDER = ['Blue', 'Green', 'Red', 'Purple']

export default function MarketPanel({ state, onBuyMarket, onBuyLandmark }) {
  const [hiddenColors, setHiddenColors] = useState(new Set())
  const [marketVisible, setMarketVisible] = useState(true)
  const [selectedMarket, setSelectedMarket] = useState(null)
  const [selectedLandmark, setSelectedLandmark] = useState(null)

  const canBuy = !!state.can_buy

  const items = (state.market || []).filter(item => item.count > 0)

  const groupedByColor = {}
  for (const item of items) {
    const color = item.card.color
    if (!groupedByColor[color]) groupedByColor[color] = []
    groupedByColor[color].push(item)
  }

  const toggleColor = (color) => {
    setHiddenColors(prev => {
      const next = new Set(prev)
      if (next.has(color)) next.delete(color)
      else next.add(color)
      return next
    })
  }

  const renderMarketCard = (item, color, index) => {
    const c = item.card
    return (
      <div
        key={c.id + index}
        className="market-card"
        onClick={() => setSelectedMarket({ item, color })}
      >
        <CardFace card={c} count={item.count} />
      </div>
    )
  }

  return (
    <div id="center-market">
      <h3 onClick={() => setMarketVisible(!marketVisible)} style={{ cursor: 'pointer' }}>
        Рынок {marketVisible ? '▴' : '▾'}
      </h3>
      {!marketVisible ? null : !canBuy ? (
        <div className="loading">🎲 Бросьте кубики, чтобы открыть рынок</div>
      ) : items.length === 0 && (state.available_landmarks || []).length === 0 ? (
        <div className="loading">Рынок пуст</div>
      ) : (
        <>
          <div className="market-grid">
            {COLOR_ORDER.map(colorName => {
              const colorItems = groupedByColor[colorName]
              if (!colorItems || colorItems.length === 0) return null
              const cssColor = CARD_COLORS[colorName] || 'blue'
              const isHidden = hiddenColors.has(colorName)
              return (
                <span key={colorName} style={{ display: 'contents' }}>
                  <div
                    className={`color-section-header color-${cssColor}${isHidden ? ' hidden' : ''}`}
                    onClick={() => toggleColor(colorName)}
                  >
                    <span>{colorName}</span>
                    <span className="cs-arrow">{isHidden ? '▶' : '▼'}</span>
                  </div>
                  {!isHidden && colorItems.map((item, idx) =>
                    renderMarketCard(item, cssColor, idx)
                  )}
                </span>
              )
            })}
          </div>

          {(state.available_landmarks || []).length > 0 && (
            <>
              <h3 style={{ marginTop: 16 }}>Достопримечательности</h3>
              <div className="market-grid">
                {state.available_landmarks.map((lm, i) => (
                  <div
                    key={i}
                    className="market-card landmark-card"
                    onClick={() => setSelectedLandmark({ lm, index: i })}
                  >
                    <CardFace card={lm} />
                  </div>
                ))}
              </div>
            </>
          )}
        </>
      )}

      {selectedMarket && (
        <CardDetailModal
          card={selectedMarket.item.card}
          count={selectedMarket.item.count}
          onBuy={() => {
            onBuyMarket(selectedMarket.item.card.id)
            setSelectedMarket(null)
          }}
          onClose={() => setSelectedMarket(null)}
        />
      )}
      {selectedLandmark && (
        <CardDetailModal
          card={selectedLandmark.lm}
          count={1}
          onBuy={() => {
            onBuyLandmark(selectedLandmark.index)
            setSelectedLandmark(null)
          }}
          onClose={() => setSelectedLandmark(null)}
        />
      )}
    </div>
  )
}
