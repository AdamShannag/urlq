import { defaultKeys, isGroup, takesValue, type Cond, type Filter, type Query, type Schema, type Value } from './types.ts'

/**
 * Writes q as a query string, byte for byte the way the Go Schema.Encode
 * does. With a schema, renamed reserved keys are respected and eq on a field
 * whose default is eq is written without brackets. A condition without an op
 * is always written without brackets, leaving the server's default.
 *
 *   fetch(`/api/posts?${encode({ filter: where('views', 'gte', 100), limit: 20 })}`)
 */
export function encode(q: Query, schema?: Schema): string {
  const keys = schema?.keys ?? defaultKeys
  const defaults = new Map(schema?.fields.map((f) => [f.name, f.defaultOp]))
  const parts: string[] = []

  const filter = q.filter && normalize(q.filter)
  if (filter) parts.push(node(filter, true, defaults))
  if (q.sort?.length) {
    parts.push(`${keys.sort}=${q.sort.map((s) => (s.desc ? '-' : '') + escape(s.field)).join(',')}`)
  }
  if (q.fields?.length) parts.push(`${keys.fields}=${q.fields.map(escape).join(',')}`)
  if (q.limit) parts.push(`${keys.limit}=${q.limit}`)
  if (q.offset) parts.push(`${keys.offset}=${q.offset}`)
  if (q.cursor && keys.cursor) parts.push(`${keys.cursor}=${escape(q.cursor)}`)
  return parts.join('&')
}

function normalize(f: Filter): Filter | undefined {
  if (!isGroup(f)) return f
  const nodes = f.nodes.map(normalize).filter((n) => n !== undefined)
  if (nodes.length < 2) return nodes[0]
  return { or: f.or, nodes }
}

function node(f: Filter, top: boolean, defaults: Map<string, string>): string {
  if (!isGroup(f)) return cond(f, defaults)
  const inner = f.nodes.map((n) => node(n, top && !f.or, defaults)).join(f.or ? '|' : '&')
  return !f.or && !top ? `(${inner})` : inner
}

function cond(c: Cond, defaults: Map<string, string>): string {
  let s = escape(c.field)
  if (c.op && !(c.op === 'eq' && defaults.get(c.field) === 'eq')) s += `[${c.op}]`
  if (c.op && !takesValue(c.op)) return s
  return `${s}=${c.values.map((v) => escape(format(v))).join(',')}`
}

/** Writes a value as the Go server does: dates as RFC 3339 in UTC. */
export function format(v: Value): string {
  return v instanceof Date ? v.toISOString().replace(/\.?0+Z$/, 'Z') : String(v)
}

const utf8 = new TextEncoder()
const hex = '0123456789ABCDEF'
const safeBytes = new Uint8Array(256)
for (const c of "-._~:@/!$'*;") safeBytes[c.charCodeAt(0)] = 1
for (let c = 0; c < 256; c++) {
  const ch = String.fromCharCode(c)
  if ((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9')) safeBytes[c] = 1
}

/**
 * Escapes a key or value so the characters urlq reads as structure, such as
 * & | ( ) , [ ] =, arrive as data.
 */
export function escape(s: string): string {
  let out = ''
  for (const b of utf8.encode(s)) {
    if (safeBytes[b]) out += String.fromCharCode(b)
    else if (b === 0x20) out += '+'
    else out += '%' + hex[b >> 4] + hex[b & 15]
  }
  return out
}
