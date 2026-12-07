import { useState } from 'react'

export default function LogPanel({ log }) {
  const [logsVisible, setLogsVisible] = useState(true)

  return (
    <aside className="panel-logs">
      <h3 onClick={() => setLogsVisible(!logsVisible)} style={{ cursor: 'pointer' }}>
        События {logsVisible ? '▴' : '▾'}
      </h3>
      {logsVisible && (
        <div>
          {log.length === 0 ? (
            <div className="loading">Ожидание действий...</div>
          ) : (
            [...log].reverse().map(entry => (
              <div key={entry.id} className="log-entry">
                <span className="log-time">{entry.time}</span> {entry.text}
              </div>
            ))
          )}
        </div>
      )}
    </aside>
  )
}
