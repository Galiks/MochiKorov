import { useState } from 'react'
import QRCode from 'react-qr-code'
import { useHost } from './HostContext'

export default function ShareSession({ sessionId, onClose }) {
  const { hostInfo } = useHost()
  const [copied, setCopied] = useState(false)

  const urls = (hostInfo?.urls || []).filter(Boolean)
  const shareUrl = urls.length > 0
    ? `${urls[0]}?session=${encodeURIComponent(sessionId)}`
    : null

  const handleCopy = async () => {
    if (!shareUrl) return
    try {
      await navigator.clipboard.writeText(shareUrl)
      setCopied(true)
      setTimeout(() => setCopied(false), 1500)
    } catch (e) {
      console.error('copy', e)
    }
  }

  return (
    <div className="modal-overlay" onClick={(e) => e.target === e.currentTarget && onClose()}>
      <div className="modal-box share-modal">
        <h1>📤 Пригласить игроков</h1>
        <p className="share-hint">
          Откройте ссылку на другом устройстве (тот же WiFi) и войдите в комнату <strong>{sessionId}</strong>
        </p>

        {shareUrl ? (
          <>
            <div className="share-qr">
              <QRCode value={shareUrl} size={170} />
            </div>
            <div className="share-url">{shareUrl}</div>
            <div className="share-actions">
              <button className="btn-primary" onClick={handleCopy}>
                {copied ? '✓ Скопировано' : '📋 Копировать'}
              </button>
              <button className="btn-secondary" onClick={onClose}>Закрыть</button>
            </div>
          </>
        ) : (
          <p className="share-hint">Не удалось определить адрес хоста.</p>
        )}

        {urls.length > 1 && (
          <div className="share-alt">
            <span>Альтернативные адреса:</span>
            {urls.map((u) => (
              <div key={u} className="share-alt-url">{u}</div>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}