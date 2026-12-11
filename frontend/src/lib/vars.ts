// extractVariables returns the unique variable names referenced by {{name}}
// placeholders in text, in order of first appearance. The name is the trimmed
// content between the braces (mirroring the backend's substitution rules).
export function extractVariables(text: string): string[] {
  const out: string[] = []
  const seen = new Set<string>()
  const re = /\{\{([^{}]*)\}\}/g
  let m: RegExpExecArray | null
  while ((m = re.exec(text)) !== null) {
    const name = m[1].trim()
    if (name !== '' && !seen.has(name)) {
      seen.add(name)
      out.push(name)
    }
  }
  return out
}

// substitute replaces {{name}} placeholders with their variable values. An
// unknown variable is left as-is so it remains visible in the output.
export function substitute(text: string, vars: Record<string, string>): string {
  if (!text.includes('{{')) return text
  return text.replace(/\{\{([^{}]*)\}\}/g, (match, raw: string) => {
    const name = raw.trim()
    if (name === '') return match
    return name in vars ? vars[name] : match
  })
}
