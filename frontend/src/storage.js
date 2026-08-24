export function safeGet(key) {
  try {
    return window.localStorage.getItem(key)
  } catch (e) {
    return null
  }
}

export function safeSet(key, value) {
  try {
    window.localStorage.setItem(key, value)
  } catch (e) {
    /* ignore storage errors (private mode, full storage, blocked) */
  }
}

export function safeRemove(key) {
  try {
    window.localStorage.removeItem(key)
  } catch (e) {
    /* ignore */
  }
}
