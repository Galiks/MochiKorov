import { useState, useEffect, useCallback } from 'react'
import { api } from '../api'
import { safeGet, safeSet } from '../storage'

export default function AdminPanel({ onClose }) {
  const [sessions, setSessions] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)
  const [adminKey, setAdminKey] = useState(safeGet('mochi_admin_key') || '')

  const load = useCallback(async () => {
    try {
      setLoading(true)
      setError(null)
      const data = await api('/api/sessions')
      setSessions(data.sessions || [])
    } catch (e) {
      setError(e.message)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => { load() }, [load])

  const handleDelete = useCallback(async (id) => {
    if (!confirm(`Удалить комнату "${id}"? Все игроки будут выгнаны.`)) return
    try {
      await api(`/api/admin/sessions/${id}`, {
        method: 'DELETE',
        headers: adminKey ? { 'X-Admin-Key': adminKey } : {},
      })
      load()
    } catch (e) {
      setError(e.message)
    }
  }, [load, adminKey])

  const saveKey = () => {
    safeSet('mochi_admin_key', adminKey.trim())
  }

  return (
    <div className="modal-overlay" onClick={(e) => e.target === e.currentTarget && onClose()}>
      <div className="modal-box admin-panel">
        <h1>🛡️ Админ-панель</h1>
        <p className="cdm-description">Управление комнатами сервера. Доступно только с устройства-хоста (или по ключу админа).</p>

        <div className="admin-key-row">
          <input
            value={adminKey}
            onChange={(e) => setAdminKey(e.target.value)}
            placeholder="Ключ админа (если нужен)"
          />
          <button className="btn-small" onClick={saveKey}>Сохранить</button>
        </div>

        {error && <div className="error-banner">{error}</div>}
        {loading ? (
          <div className="loading">Загрузка комнат...</div>
        ) : sessions.length === 0 ? (
          <div className="loading">Нет активных комнат</div>
        ) : (
          <div className="admin-list">
            {sessions.map((s) => {
              const playerCount = (s.lobby_players || []).length
              const status = s.completed ? 'Завершена' : s.game_data ? 'В игре' : `Лобби (${playerCount}/${s.max_players})`
              return (
                <div key={s.id} className="admin-row">
                  <div className="admin-row-info">
                    <div className="admin-row-name">📄 {s.name}</div>
                    <div className="admin-row-meta">{s.id} · {status} · {new Date(s.created_at).toLocaleString('ru')}</div>
                  </div>
                  <button className="btn-small" style={{ color: 'var(--red)' }} onClick={() => handleDelete(s.id)}>
                    Удалить
                  </button>
                </div>
              )
            })}
          </div>
        )}

        <div className="cc-actions">
          <button className="btn-secondary" onClick={load}>🔄 Обновить</button>
          <button className="btn-primary" onClick={onClose}>Закрыть</button>
        </div>
      </div>
    </div>
  )
}