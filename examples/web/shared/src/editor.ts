import {
  isGroup,
  takesList,
  takesValue,
  type FieldSpec,
  type Filter,
  type Op,
  type Schema,
  type Value,
} from '@adamshannag/urlq'

export interface EditCond {
  kind: 'cond'
  id: number
  field: string
  op: Op
  /** One entry per value, as typed. List operators may hold several. */
  values: string[]
}

export interface EditGroup {
  kind: 'group'
  id: number
  or: boolean
  items: EditNode[]
}

export type EditNode = EditCond | EditGroup

let nextId = 1
const id = () => nextId++

export const opLabels: Record<Op, string> = {
  eq: 'is',
  ne: 'is not',
  gt: '>',
  gte: '≥',
  lt: '<',
  lte: '≤',
  in: 'is any of',
  nin: 'is none of',
  like: 'like',
  nlike: 'not like',
  ilike: 'like (any case)',
  nilike: 'not like (any case)',
  contains: 'contains',
  icontains: 'contains (any case)',
  prefix: 'starts with',
  suffix: 'ends with',
  null: 'is empty',
  notnull: 'is set',
}

export function newCond(field: FieldSpec): EditCond {
  const op = field.ops.includes('icontains') ? 'icontains' : field.defaultOp
  return { kind: 'cond', id: id(), field: field.name, op, values: [field.type === 'bool' ? 'true' : ''] }
}

export function newGroup(or = false, items: EditNode[] = []): EditGroup {
  return { kind: 'group', id: id(), or, items }
}

/** Builds the editor tree for a filter. The root is always an AND group. */
export function toEditor(filter: Filter | undefined, schema: Schema): EditGroup {
  if (!filter) return newGroup()
  const node = edit(filter, schema)
  return node.kind === 'group' && !node.or ? node : newGroup(false, [node])
}

function edit(f: Filter, schema: Schema): EditNode {
  if (isGroup(f)) return newGroup(f.or, f.nodes.map((n) => edit(n, schema)))
  const spec = schema.fields.find((s) => s.name === f.field)
  const op = f.op ?? spec?.defaultOp ?? 'eq'
  return { kind: 'cond', id: id(), field: f.field, op, values: f.values.map((v) => text(v, spec)) }
}

function text(v: Value, spec: FieldSpec | undefined): string {
  if (v instanceof Date) return spec?.type === 'time' ? v.toISOString().slice(0, 10) : v.toISOString()
  return String(v)
}

/**
 * Turns the editor tree into a filter, leaving out conditions that are not
 * complete yet, so half-typed rows never reach the server.
 */
export function fromEditor(root: EditGroup, schema: Schema): Filter | undefined {
  const fields = new Map(schema.fields.map((f) => [f.name, f]))
  const walk = (n: EditNode): Filter | undefined => {
    if (n.kind === 'group') {
      const nodes = n.items.map(walk).filter((x) => x !== undefined)
      return nodes.length < 2 ? nodes[0] : { or: n.or, nodes }
    }
    const spec = fields.get(n.field)
    if (!spec) return undefined
    if (!takesValue(n.op)) return { field: n.field, op: n.op, values: [] }
    const raw = n.values.map((v) => v.trim()).filter(Boolean)
    const values = (takesList(n.op) ? raw : raw.slice(0, 1)).map((v) => typed(v, spec))
    if (values.length === 0 || values.some((v) => v === undefined)) return undefined
    return { field: n.field, op: n.op, values: values as Value[] }
  }
  return walk(root)
}

function typed(s: string, spec: FieldSpec): Value | undefined {
  switch (spec.type) {
    case 'int':
    case 'float': {
      const n = Number(s)
      return Number.isFinite(n) && (spec.type === 'float' || Number.isInteger(n)) ? n : undefined
    }
    case 'bool':
      return s === 'true'
    default:
      return s
  }
}

/** Returns a copy of the tree with the node of the given id replaced, or removed when fn returns undefined. */
export function updateNode(root: EditGroup, nodeId: number, fn: (n: EditNode) => EditNode | undefined): EditGroup {
  const walk = (n: EditNode): EditNode | undefined => {
    if (n.id === nodeId) return fn(n)
    if (n.kind === 'cond') return n
    return { ...n, items: n.items.map(walk).filter((x) => x !== undefined) }
  }
  return (walk(root) as EditGroup | undefined) ?? newGroup()
}

/** Counts the conditions in the tree, complete or not. */
export function countConds(n: EditNode): number {
  return n.kind === 'cond' ? 1 : n.items.reduce((sum, c) => sum + countConds(c), 0)
}
