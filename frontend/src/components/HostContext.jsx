import { createContext, useContext, useEffect, useState, useCallback } from 'react'
import { api } from '../api'

const HostContext = createContext({ hostInfo: null, isHost: false, loading: true })

const LOCAL_HOSTNAMES = ['localhost', '127.0.0.1', '0.0.0.0', '::1', '[::1]']

export function HostProvider({ children }) {
  const [hostInfo, setHostInfo] = useState(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let cancelled = false
    api('/api/host-info')
      .then((info) => { if (!cancelled) setHostInfo(info) })
      .catch((e) => console.error('host-info', e))
      .finally(() => { if (!cancelled) setLoading(false) })
    return () => { cancelled = true }
  }, [])

  const isHost = useCallback(() => {
    if (!hostInfo) return false
    const port = String(hostInfo.port || '')
    const hostname = window.location.hostname
    const isLocalName = LOCAL_HOSTNAMES.includes(hostname)
    const samePort = window.location.port === port || (!window.location.port && port === '80')
    return isLocalName && samePort
  }, [hostInfo])

  return (
    <HostContext.Provider value={{ hostInfo, isHost: isHost(), loading }}>
      {children}
    </HostContext.Provider>
  )
}

export function useHost() {
  return useContext(HostContext)
}