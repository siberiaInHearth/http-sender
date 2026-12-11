import type { QueryParam } from '../api'

// splitUrl separates a full URL into its query-less base and its decoded query
// parameters. Repeated keys are preserved in order.
export function splitUrl(url: string): { base: string; params: QueryParam[] } {
  const idx = url.indexOf('?')
  if (idx === -1) {
    return { base: url, params: [] }
  }
  const base = url.slice(0, idx)
  const query = url.slice(idx + 1)
  const params: QueryParam[] = []
  try {
    const sp = new URLSearchParams(query)
    sp.forEach((value, key) => {
      params.push({ key, value, enabled: true })
    })
  } catch {
    // malformed query string: ignore rather than crash
  }
  return { base, params }
}

// buildFullUrl reconstructs a full URL from a query-less base and decoded
// parameters, encoding exactly once. Disabled parameters and empty keys are
// omitted.
export function buildFullUrl(base: string, params: QueryParam[]): string {
  const sp = new URLSearchParams()
  for (const p of params) {
    if (p.enabled && p.key !== '') {
      sp.append(p.key, p.value)
    }
  }
  const q = sp.toString()
  if (!q) return base
  return `${base}?${q}`
}

export function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
}

export function formatDuration(ms: number): string {
  if (ms < 1000) return `${ms} ms`
  return `${(ms / 1000).toFixed(2)} s`
}
