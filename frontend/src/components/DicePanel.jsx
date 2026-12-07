import { useState } from 'react'

const pipPositions = {
  1: [[1, 1]],
  2: [[0, 2], [2, 0]],
  3: [[0, 2], [1, 1], [2, 0]],
  4: [[0, 0], [0, 2], [2, 0], [2, 2]],
  5: [[0, 0], [0, 2], [1, 1], [2, 0], [2, 2]],
  6: [[0, 0], [0, 2], [1, 0], [1, 2], [2, 0], [2, 2]],
}

function DieFace({ value, selected, clickable, onClick }) {
  const pips = pipPositions[value] || []
  return (
    <div
      className={`die${selected ? ' selected' : ''}${clickable ? ' clickable' : ''}`}
      onClick={onClick}
    >
      <div className="die-face">
        {pips.map((pos, i) => (
          <div
            key={i}
            className="die-pip"
            style={{ '--px': pos[0], '--py': pos[1] }}
          />
        ))}
      </div>
    </div>
  )
}

export default function DicePanel({ state, isMyTurn, onRoll, onReroll, onContinue, onSkip }) {
  const [diceCount, setDiceCount] = useState(1)
  const [useHarbor, setUseHarbor] = useState(false)
  const [selectedDice, setSelectedDice] = useState([])

  const toggleDie = (idx) => {
    setSelectedDice((prev) =>
      prev.includes(idx) ? prev.filter((i) => i !== idx) : [...prev, idx]
    )
  }

  const handleRoll = () => {
    onRoll(diceCount, useHarbor)
    setUseHarbor(false)
  }

  const handleReroll = () => {
    onReroll(selectedDice)
    setSelectedDice([])
  }

  const handleContinue = () => {
    onContinue(Boolean(state.can_use_harbor && useHarbor))
  }

  const p = state.current_player
  const canThreeDice = p?.can_roll_three_dice
  const maxDice = canThreeDice ? 3 : (p?.can_roll_two_dice ? 2 : 1)
  const effectiveDiceCount = (state.can_roll && state.phase === 'roll') ? diceCount : (state.dice?.numbers?.length || 1)
  const isRerollPhase = state.can_reroll && state.phase === 'income'

  const renovatedName = state.renovated_type
    ? ({ bakery: 'Пекарня', convenience_store: 'Магазин', ranch: 'Ранчо', forest: 'Лес', wheat_field: 'Пшеничное поле' })[state.renovated_type] || state.renovated_type
    : null

  return (
    <div className="current-player-info">
      <h2 id="current-name">🎲 Ход: {p?.name} (💰 {p?.money})</h2>
      {renovatedName && (
        <div className="renovation-notice">🔧 Закрыто на реновацию: {renovatedName}</div>
      )}

      <div className="dice-area">
        <div className="dice-display">
          {isMyTurn && state.phase === 'roll' && !state.dice?.numbers?.length ? (
            <div className="loading">Нажмите "Бросить кубики"</div>
          ) : state.dice?.numbers?.length > 0 ? (
            <>
              {state.dice.numbers.map((n, i) => {
                const isSel = selectedDice.includes(i)
                return (
                  <DieFace
                    key={i}
                    value={n}
                    selected={isSel}
                    clickable={isRerollPhase}
                    onClick={() => isRerollPhase && toggleDie(i)}
                  />
                )
              })}
              <div className="die-sum">
                {state.dice.numbers.length > 1 ? '= ' : 'сумма: '}{state.dice.sum}
              </div>
            </>
          ) : null}
        </div>

        <div className="actions">
          {isMyTurn && state.can_roll && (
            <button className="btn-primary" onClick={handleRoll}>🎲 Бросить кубики</button>
          )}
          {isMyTurn && state.can_reroll && (
            <button className="btn-secondary" onClick={handleReroll}>🔄 Перебросить</button>
          )}
          {isMyTurn && state.phase === 'income' && (
            <button className="btn-primary" onClick={handleContinue}>▶ Получить доход</button>
          )}
          {isMyTurn && state.can_buy && (
            <button className="btn-secondary" onClick={onSkip}>⏭ Пропустить ход</button>
          )}
        </div>

        {isMyTurn && (state.can_roll || state.can_use_harbor) && (
          <div className="dice-switch">
            {state.can_use_harbor && (
              <button
                className={`btn-dice${useHarbor ? ' active' : ''}`}
                onClick={() => setUseHarbor(value => !value)}
                title="При сумме 10 или больше можно добавить 2"
              >
                ⚓ +2
              </button>
            )}
            {state.can_roll && maxDice > 1 && Array.from({ length: maxDice }, (_, i) => i + 1).map((n) => (
              <button
                key={n}
                className={`btn-dice${diceCount === n ? ' active' : ''}`}
                onClick={() => setDiceCount(n)}
              >
                {n} {n === 1 ? 'кубик' : n < 5 ? 'кубика' : 'кубиков'}
              </button>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}
