import { Component } from 'react'

export default class ErrorBoundary extends Component {
  constructor(props) {
    super(props)
    this.state = { error: null }
  }

  static getDerivedStateFromError(error) {
    return { error }
  }

  componentDidCatch(error, info) {
    console.error('React render error:', error, info)
  }

  render() {
    if (this.state.error) {
      return (
        <div className="fatal-error">
          <h1>Произошла ошибка</h1>
          <pre>{String(this.state.error && this.state.error.message || this.state.error)}</pre>
          <pre className="fatal-error-stack">{String(this.state.error && this.state.error.stack || '')}</pre>
          <button className="btn-primary" onClick={() => window.location.reload()}>
            Перезагрузить
          </button>
        </div>
      )
    }
    return this.props.children
  }
}
