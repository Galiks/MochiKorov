import React from 'react'
import ReactDOM from 'react-dom/client'
import App from './App'
import ErrorBoundary from './components/ErrorBoundary'
import './App.css'

function renderFatal(message) {
  const root = document.getElementById('root')
  if (!root) return
  root.innerHTML =
    '<div style="max-width:600px;margin:40px auto;padding:24px;background:#2d1b1b;border:2px solid #e74c3c;border-radius:8px;color:#eee;font-family:system-ui,sans-serif;">' +
    '<h2 style="color:#e74c3c;margin:0 0 12px;">Ошибка приложения</h2>' +
    '<pre style="white-space:pre-wrap;word-break:break-word;font-size:12px;margin:0;">' +
    String(message).replace(/[&<>]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;' }[c])) +
    '</pre>' +
    '<button onclick="location.reload()" style="margin-top:16px;padding:8px 16px;cursor:pointer;">Перезагрузить</button>' +
    '</div>'
}

window.addEventListener('error', (e) => {
  renderFatal(e.message || 'Неизвестная ошибка')
})
window.addEventListener('unhandledrejection', (e) => {
  renderFatal((e.reason && (e.reason.message || e.reason)) || 'Необработанное обещание')
})

ReactDOM.createRoot(document.getElementById('root')).render(
  <React.StrictMode>
    <ErrorBoundary>
      <App />
    </ErrorBoundary>
  </React.StrictMode>,
)
