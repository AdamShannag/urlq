/** A comparison operator, named as it is in query strings: age[gte]=18. */
export type Op =
  | 'eq'
  | 'ne'
  | 'gt'
  | 'gte'
  | 'lt'
  | 'lte'
  | 'in'
  | 'nin'
  | 'like'
  | 'nlike'
  | 'ilike'
  | 'nilike'
  | 'contains'
  | 'icontains'
  | 'prefix'
  | 'suffix'
  | 'null'
  | 'notnull'

/** A value as written into a query string. Dates are sent as RFC 3339. */
export type Value = string | number | bigint | boolean | Date

/**
 * A single comparison. Without an op the server applies the field's default
 * operator, and the key is written without brackets: status=draft.
 */
export interface Cond {
  field: string
  op?: Op | undefined
  values: Value[]
}

/** Nodes joined with AND, or with OR when `or` is set. */
export interface Group {
  or: boolean
  nodes: Filter[]
}

export type Filter = Cond | Group

export interface Sort {
  field: string
  desc?: boolean | undefined
}

/** Everything a query string carries. */
export interface Query {
  filter?: Filter | undefined
  sort?: Sort[] | undefined
  fields?: string[] | undefined
  limit?: number | undefined
  offset?: number | undefined
  /** An opaque cursor from the server, for keyset pagination. */
  cursor?: string | undefined
}

/** The reserved keys, renamed on the server with urlq.WithKeys. */
export interface Keys {
  sort: string
  limit: string
  offset: string
  fields: string
  /** Set when the server enables cursors with urlq.WithCursor. */
  cursor?: string
}

export type FieldType = 'string' | 'int' | 'float' | 'bool' | 'time'

export interface FieldSpec {
  name: string
  type: FieldType
  ops: Op[]
  defaultOp: Op
  sortable: boolean
  selectable: boolean
  values?: string[]
}

/** A schema as the Go server writes it with json.Marshal(schema). */
export interface Schema {
  keys: Keys
  limit?: number
  maxLimit?: number
  maxOffset?: number
  fields: FieldSpec[]
}

export const defaultKeys: Keys = { sort: 'sort', limit: 'limit', offset: 'offset', fields: 'fields' }

export function isGroup(f: Filter): f is Group {
  return 'nodes' in f
}

/** Operators that bind every value at once, like IN (a, b). */
export function takesList(op: Op): boolean {
  return op === 'in' || op === 'nin'
}

/** Operators that match the rows the positive form does not. */
export function negated(op: Op): boolean {
  return op === 'ne' || op === 'nin' || op === 'nlike' || op === 'nilike' || op === 'notnull'
}

/** Operators written without a value, as in deleted[null]. */
export function takesValue(op: Op): boolean {
  return op !== 'null' && op !== 'notnull'
}
