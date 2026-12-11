import type { Backend } from './backend'
import { webBackend } from './web'
import { wailsBackend } from './wails'

// createBackend selects the Wails bindings when running inside the desktop
// webview, otherwise the HTTP API. This is the only place that decides which
// transport the UI uses.
export function createBackend(): Backend {
  if (typeof window !== 'undefined' && window.go?.main?.App) {
    return wailsBackend
  }
  return webBackend
}

export * from './backend'
export * from './types'
