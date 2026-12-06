import {
  defaultKeys,
  negated,
  takesList,
  takesValue,
  type Cond,
  type FieldSpec,
  type Filter,
  type Keys,
  type Op,
  type Query,
  type Schema,
  type Sort,
  type Value,
} from './types.ts'

/** Why a query string could not be read. Pos is the offset in the raw string. */
export class UrlqError extends Error {
  override name = 'UrlqError'
  readonly pos: number
  readonly field: string

  constructor(message: string, pos: number, field = '') {
    super(message)
    this.pos = pos
    this.field = field
  }
}

const ops: ReadonlySet<string> = new Set<Op>([
  'eq', 'ne', 'gt', 'gte', 'lt', 'lte', 'in', 'nin', 'like', 'nlike', 'ilike', 'nilike',
  'contains', 'icontains', 'prefix', 'suffix', 'null', 'notnull',
])

/**
 * Reads a query string, still escaped, into a {@link Query}: the inverse of
 * encode. Pass location.search with or without its "?".
 *
 * Without a schema only the structure is read: operators the key leaves out
 * stay unset and values stay strings. With one, the result matches what the
 * server builds: default operators are filled in, lists become in or groups,
 * and values get their field's type. Validation stays the server's job.
 */
export function parse(raw: string, schema?: Schema): Query {
  return new Parser(raw.startsWith('?') ? raw.slice(1) : raw, schema).parse()
}

interface Key {
  field: string
  op: Op | undefined
}

const keyEnd = new Set('[=&|()')
const pairEnd = new Set('&')
const valueEnd = new Set('&|')
const groupValueEnd = new Set('&|)')
const termEnd = new Set('&|()')
const trues = new Set(['1', 't', 'T', 'true', 'TRUE', 'True'])
const falses = new Set(['0', 'f', 'F', 'false', 'FALSE', 'False'])

class Parser {
  private pos = 0
  private depth = 0
  private readonly keys: Keys
  private readonly fields: Map<string, FieldSpec>
  private readonly query: Query = {}
  private readonly seen = new Set<string>()
  private readonly src: string

  constructor(src: string, schema: Schema | undefined) {
    this.src = src
    this.keys = schema?.keys ?? defaultKeys
    this.fields = new Map(schema?.fields.map((f) => [f.name, f]))
  }

  parse(): Query {
    const filters: Filter[] = []
    for (;;) {
      while (this.peek() === '&') this.pos++
      if (this.eof()) break
      const n = this.clause()
      if (n) filters.push(n)
      if (!this.eof() && this.peek() !== '&') throw new UrlqError(`unexpected '${this.peek()}'`, this.pos)
    }
    const filter = filters.length < 2 ? filters[0] : { or: false, nodes: filters }
    if (filter) this.query.filter = filter
    return this.query
  }

  private clause(): Filter | undefined {
    if (this.peek() === '(') return this.choice()
    const start = this.pos
    const name = unescape(this.scan(keyEnd), start)
    if (this.reserved(name)) return undefined
    this.pos = start
    return this.choice()
  }

  private choice(): Filter {
    let [first, key] = this.term(undefined)
    if (this.peek() !== '|') return first
    const nodes = [first]
    while (this.eat('|')) {
      let n: Filter
      ;[n, key] = this.term(key)
      nodes.push(n)
    }
    return { or: true, nodes }
  }

  private term(prev: Key | undefined): [Filter, Key | undefined] {
    if (this.peek() === '(') return [this.group(), undefined]
    if (prev && this.bareValue()) return [this.values(prev, this.pos), prev]
    return this.cond()
  }

  private group(): Filter {
    const open = this.pos++
    this.depth++
    const nodes: Filter[] = []
    do nodes.push(this.choice())
    while (this.eat('&'))
    if (!this.eat(')')) throw new UrlqError("unclosed '('", open)
    this.depth--
    return nodes.length === 1 ? nodes[0]! : { or: false, nodes }
  }

  private cond(): [Filter, Key] {
    const start = this.pos
    const rawKey = this.scan(keyEnd)
    if (!rawKey) throw new UrlqError('expected a field name', start)
    const field = unescape(rawKey, start)
    if (this.isReserved(field)) throw new UrlqError('reserved key inside a filter expression', start, field)

    const key: Key = { field, op: this.fields.get(field)?.defaultOp }
    if (this.eat('[')) {
      const end = this.src.indexOf(']', this.pos)
      if (end < 0) throw new UrlqError("unclosed '['", this.pos - 1, field)
      const name = this.src.slice(this.pos, end)
      if (!ops.has(name)) throw new UrlqError(`unknown operator "${name}"`, this.pos, field)
      key.op = name as Op
      this.pos = end + 1
    }

    if (!this.eat('=') && (!key.op || takesValue(key.op))) {
      throw new UrlqError("expected '='", this.pos, field)
    }
    return [this.values(key, this.pos), key]
  }

  private values(key: Key, start: number): Filter {
    const raw = this.scan(this.depth > 0 ? groupValueEnd : valueEnd)
    let { field, op } = key
    if (op && !takesValue(op)) {
      if (raw) throw new UrlqError(`${op} takes no value`, start, field)
      return { field, op, values: [] }
    }

    const vals: Value[] = []
    let pos = start
    for (const piece of raw.split(',')) {
      vals.push(this.value(field, unescape(piece, pos)))
      pos += piece.length + 1
    }
    if (vals.length === 1 || !op) return cond(field, op, vals)

    if (op === 'eq') op = 'in'
    else if (op === 'ne') op = 'nin'
    if (takesList(op)) return cond(field, op, vals)
    const conds = vals.map((v) => cond(field, op, [v]))
    return { or: !negated(op), nodes: conds }
  }

  private value(field: string, s: string): Value {
    switch (this.fields.get(field)?.type) {
      case 'int':
      case 'float': {
        const n = Number(s)
        return s.trim() !== '' && Number.isFinite(n) ? n : s
      }
      case 'bool':
        return trues.has(s) ? true : falses.has(s) ? false : s
      case 'time': {
        const d = new Date(s)
        return Number.isNaN(d.getTime()) ? s : d
      }
    }
    return s
  }

  private reserved(name: string): boolean {
    if (!this.isReserved(name)) return false
    if (this.seen.has(name)) throw new UrlqError('given more than once', this.pos - name.length, name)
    this.seen.add(name)
    if (!this.eat('=')) throw new UrlqError("expected '='", this.pos, name)
    const at = this.pos
    const raw = this.scan(pairEnd)
    if (!raw) return true
    const pieces = raw.split(',')

    switch (name) {
      case this.keys.sort:
        this.query.sort = pieces.map((piece): Sort => {
          const signed = piece.startsWith('-') || piece.startsWith('+')
          return { field: unescape(signed ? piece.slice(1) : piece, at, name), desc: piece.startsWith('-') }
        })
        break
      case this.keys.fields:
        this.query.fields = pieces.map((piece) => unescape(piece, at, name))
        break
      case this.keys.cursor:
        this.query.cursor = unescape(raw, at, name)
        break
      default: {
        const n = Number(raw)
        if (!Number.isInteger(n) || n < 0) {
          throw new UrlqError(`"${raw}" is not a non-negative integer`, at, name)
        }
        if (name === this.keys.limit) this.query.limit = n
        else this.query.offset = n
      }
    }
    return true
  }

  private isReserved(name: string): boolean {
    const k = this.keys
    return name === k.sort || name === k.limit || name === k.offset || name === k.fields || (!!k.cursor && name === k.cursor)
  }

  private bareValue(): boolean {
    for (let i = this.pos; i < this.src.length; i++) {
      const c = this.src[i]!
      if (c === '=' || c === '[') return false
      if (termEnd.has(c)) return i > this.pos
    }
    return this.pos < this.src.length
  }

  private scan(stop: ReadonlySet<string>): string {
    const start = this.pos
    while (this.pos < this.src.length && !stop.has(this.src[this.pos]!)) this.pos++
    return this.src.slice(start, this.pos)
  }

  private eof(): boolean {
    return this.pos >= this.src.length
  }

  private peek(): string {
    return this.src[this.pos] ?? ''
  }

  private eat(c: string): boolean {
    if (this.peek() !== c) return false
    this.pos++
    return true
  }
}

function cond(field: string, op: Op | undefined, values: Value[]): Cond {
  return op ? { field, op, values } : { field, values }
}

function unescape(s: string, pos: number, field = ''): string {
  if (!/[%+]/.test(s)) return s
  try {
    return decodeURIComponent(s.replaceAll('+', ' '))
  } catch {
    throw new UrlqError('bad escape', pos, field)
  }
}
