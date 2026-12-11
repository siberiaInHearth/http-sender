import type { Body, QueryParam } from '../api'
import type { Tab } from '../composables/useWorkspace'
import { buildFullUrl } from './url'
import { substitute } from './vars'

// shellQuote wraps a value in single quotes for a POSIX shell, escaping any
// embedded single quotes the same way POSIX sh does.
function shellQuote(s: string): string {
  return `'${s.replace(/'/g, `'\\''`)}'`
}

// buildCurl renders a request as a copy-pasteable cURL command with all
// enabled headers and the resolved variable values.
export function buildCurl(tab: Tab, vars: Record<string, string>): string {
  const parts: string[] = ['curl']

  const method = (tab.method || 'GET').toUpperCase()
  if (method !== 'GET') {
    parts.push('-X', method)
  }

  const base = substitute(tab.baseUrl, vars)
  const params: QueryParam[] = tab.params.map((p) => ({
    key: substitute(p.key, vars),
    value: substitute(p.value, vars),
    enabled: p.enabled,
  }))
  parts.push(shellQuote(buildFullUrl(base, params)))

  for (const h of tab.headers) {
    if (h.enabled && h.key.trim() !== '') {
      parts.push(
        '-H',
        shellQuote(`${substitute(h.key, vars)}: ${substitute(h.value, vars)}`),
      )
    }
  }

  addBodyParts(parts, tab.body, vars)
  return parts.join(' ')
}

function addBodyParts(parts: string[], body: Body, vars: Record<string, string>): void {
  if (body.type === 'raw' && body.raw !== '') {
    if (body.content_type !== '') {
      parts.push('-H', shellQuote(`Content-Type: ${substitute(body.content_type, vars)}`))
    }
    parts.push('--data-raw', shellQuote(substitute(body.raw, vars)))
    return
  }

  if (body.type === 'urlencoded') {
    const fields = body.form.filter((f) => f.enabled && f.key.trim() !== '')
    if (fields.length === 0) return
    parts.push('-H', shellQuote('Content-Type: application/x-www-form-urlencoded'))
    for (const f of fields) {
      parts.push(
        '--data-urlencode',
        shellQuote(`${substitute(f.key, vars)}=${substitute(f.value, vars)}`),
      )
    }
    return
  }

  if (body.type === 'form') {
    for (const f of body.form) {
      if (f.enabled && f.key.trim() !== '') {
        parts.push('-F', shellQuote(`${substitute(f.key, vars)}=${substitute(f.value, vars)}`))
      }
    }
  }
}
