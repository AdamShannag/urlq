import { encode, parse, type FieldSpec, type Schema } from '@adamshannag/urlq'

export interface Column {
  field: string
  label: string
  align?: 'end'
  width?: string
}

export const columns: Column[] = [
  { field: 'id', label: 'ID', align: 'end' },
  { field: 'title', label: 'Title', width: 'min-w-72' },
  { field: 'status', label: 'Status' },
  { field: 'author.name', label: 'Author' },
  { field: 'author.country', label: 'Country' },
  { field: 'city', label: 'City' },
  { field: 'views', label: 'Views', align: 'end' },
  { field: 'score', label: 'Score', align: 'end' },
  { field: 'title_length', label: 'Length', align: 'end' },
  { field: 'published', label: 'Published' },
  { field: 'created', label: 'Created' },
  { field: 'deleted', label: 'Deleted' },
  { field: 'author.email', label: 'Email' },
]

export interface Preset {
  name: string
  about: string
  search: string
}

export const presets: Preset[] = [
  {
    name: 'Popular Go',
    about: 'Go, published, over 10k views',
    search: 'title[icontains]=go&status=published&views[gt]=10000&sort=-views',
  },
  {
    name: 'Nordic authors',
    about: 'Four countries, four columns',
    search: 'author.country=no,se,dk,fi&sort=-created&fields=title,author.name,author.country,city',
  },
  {
    name: 'Loved comments',
    about: 'A comment with over 450 likes',
    search: 'comments.likes[gt]=450&sort=-score',
  },
  {
    name: 'Either or',
    about: 'Two groups joined by or',
    search: '(title[icontains]=rust&score[gte]=4.9)|(city=Oslo&views[gte]=90000)&sort=-score,-views',
  },
  {
    name: 'Escaping',
    about: 'Literal %, _, |, & and å',
    search: 'title[contains]=100%25|title[contains]=snake_case|title[contains]=pipes+%7C|title[contains]=Q%26A|title[contains]=p%C3%A5+norsk',
  },
  {
    name: 'Soft-deleted',
    about: 'Deleted, sorted by an expression',
    search: 'deleted[notnull]&title_length[gte]=35&sort=-title_length',
  },
]

/** The views in the sidebar: every post, then the presets, each with its canonical search. */
export function savedViews(schema: Schema | undefined): Preset[] {
  const canonical = (search: string) => (schema ? encode(parse(search, schema), schema) : search)
  return [{ name: 'All posts', about: 'Newest first, every column', search: '' }, ...presets.map((p) => ({ ...p, search: canonical(p.search) }))]
}

const number = new Intl.NumberFormat('en')
const date = new Intl.DateTimeFormat('en', { dateStyle: 'medium' })

export function formatCell(value: unknown, field: string): string {
  if (value === null || value === undefined) return '—'
  if (field === 'created' || field === 'deleted') return date.format(new Date(value as string))
  if (field === 'score') return (value as number).toFixed(2)
  if (field === 'id') return String(value)
  if (typeof value === 'number') return number.format(value)
  if (typeof value === 'boolean') return value ? 'Yes' : 'No'
  return String(value)
}

export function formatCount(n: number): string {
  return number.format(n)
}

export function inputType(spec: FieldSpec): 'text' | 'number' | 'date' {
  switch (spec.type) {
    case 'int':
    case 'float':
      return 'number'
    case 'time':
      return 'date'
  }
  return 'text'
}

export type TokenKind = 'keyword' | 'string' | 'number' | 'param' | 'ident' | 'text'

const keywords = new Set(
  'SELECT FROM WHERE AND OR NOT IN IS NULL AS ON INNER JOIN LEFT ORDER BY ASC DESC LIMIT OFFSET LIKE ESCAPE EXISTS COUNT LOWER'.split(' '),
)

/** Splits SQL into tokens for highlighting. It only needs to look right. */
export function highlight(sql: string): { text: string; kind: TokenKind }[] {
  const out: { text: string; kind: TokenKind }[] = []
  const re = /('(?:[^']|'')*')|("(?:[^"])*")|(\$\d+|\?)|(\b\d+(?:\.\d+)?\b)|([A-Za-z_][A-Za-z_]*)|(\s+|.)/g
  for (const m of sql.matchAll(re)) {
    const [t, str, ident, param, num, word] = m
    const kind: TokenKind = str
      ? 'string'
      : ident
        ? 'ident'
        : param
          ? 'param'
          : num
            ? 'number'
            : word && keywords.has(word.toUpperCase())
              ? 'keyword'
              : 'text'
    const last = out.at(-1)
    if (last && last.kind === kind && kind === 'text') last.text += t
    else out.push({ text: t, kind })
  }
  return out
}

/**
 * Tidies SQL for display. bob and jet format their own; goqu writes one line,
 * which gets a break before each top-level clause, skipping subqueries.
 */
export function pretty(sql: string): string {
  const s = sql.trim().replace(/;$/, '')
  if (s.includes('\n')) return s
  const clause = /^ (FROM|INNER JOIN|WHERE|ORDER BY|LIMIT|OFFSET) /
  let out = ''
  let depth = 0
  let quote = ''
  for (let i = 0; i < s.length; i++) {
    const c = s[i]!
    if (quote) {
      if (c === quote) quote = ''
    } else if (c === "'" || c === '"') quote = c
    else if (c === '(') depth++
    else if (c === ')') depth--
    else if (c === ' ' && depth === 0 && clause.test(s.slice(i))) {
      out += '\n'
      continue
    }
    out += c
  }
  return out
}

export type QueryTokenKind = 'field' | 'reserved' | 'op' | 'value' | 'punct'

const reservedKeys = new Set(['sort', 'fields', 'limit', 'offset', 'cursor'])

/** Splits a query string into tokens for syntax colouring. It never fails: the parser reports errors. */
export function lexQuery(src: string): { text: string; kind: QueryTokenKind }[] {
  const out: { text: string; kind: QueryTokenKind }[] = []
  const push = (text: string, kind: QueryTokenKind) => text && out.push({ text, kind })
  const until = (from: number, stops: string) => {
    let j = from
    while (j < src.length && !stops.includes(src[j]!)) j++
    return j
  }
  let i = 0
  let inKey = true
  while (i < src.length) {
    const c = src[i]!
    if (c === '(' || c === ')' || c === '&') {
      push(c, 'punct')
      inKey = true
      i++
    } else if (c === '|') {
      push(c, 'punct')
      const end = until(i + 1, '&|)')
      inKey = src.slice(i + 1, end).includes('=')
      i++
    } else if (inKey) {
      const end = until(i, '[=&|)')
      const key = src.slice(i, end)
      push(key, reservedKeys.has(key) ? 'reserved' : 'field')
      i = end
      if (src[i] === '[') {
        const close = until(i, ']=&|')
        const stop = src[close] === ']' ? close + 1 : close
        push(src.slice(i, stop), 'op')
        i = stop
      }
      if (src[i] === '=') {
        push('=', 'punct')
        i++
        inKey = false
      }
    } else {
      const end = until(i, '&|)')
      src
        .slice(i, end)
        .split(/(,)/)
        .forEach((part) => push(part, part === ',' ? 'punct' : 'value'))
      i = end
    }
  }
  return out
}
