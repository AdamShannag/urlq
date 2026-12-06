import {
  and,
  isGroup,
  takesValue,
  where,
  type Cond,
  type Filter,
  type Op,
  type Query,
  type QueryStore,
  type Snapshot,
  type Value,
} from '@adamshannag/urlq'

export type SortingState = { id: string; desc: boolean }[]
export type ColumnFiltersState = { id: string; value: unknown }[]
export type PaginationState = { pageIndex: number; pageSize: number }
export type VisibilityState = Record<string, boolean>

/**
 * The parts of a TanStack Table state that a query string holds. The shapes
 * are the table's own, in v8 and v9.
 */
export interface TableState {
  sorting: SortingState
  columnFilters: ColumnFiltersState
  pagination: PaginationState
  columnVisibility: VisibilityState
}

/**
 * The value of a column filter. A plain value uses the field's default
 * operator, an array means in, and an object picks the operator.
 *
 *   { id: 'status', value: 'draft' }
 *   { id: 'status', value: ['draft', 'published'] }
 *   { id: 'views', value: { op: 'gte', value: 100 } }
 */
export type FilterValue = Value | Value[] | { op: Op; value?: Value | Value[] }

export interface Options {
  /** Every column the table can show, needed to turn hidden columns into fields. */
  columns?: string[]
  /** The server's default page size, left out of the query string. */
  pageSize?: number
}

/**
 * Builds a query from table state. Conditions in `rest` that have no column
 * filter, such as a search box, are kept and ANDed with the column filters.
 */
export function toQuery(state: Partial<TableState>, options: Options = {}, rest?: Filter): Query {
  const q: Query = {}
  const filter = and(rest, ...(state.columnFilters ?? []).map((f) => toCond(f.id, f.value)))
  if (filter) q.filter = filter
  if (state.sorting?.length) q.sort = state.sorting.map((s) => ({ field: s.id, desc: s.desc }))
  if (state.pagination) {
    const { pageIndex, pageSize } = state.pagination
    if (pageSize !== options.pageSize) q.limit = pageSize
    q.offset = pageIndex * pageSize
  }
  const hidden = state.columnVisibility ?? {}
  if (options.columns && options.columns.some((c) => hidden[c] === false)) {
    q.fields = options.columns.filter((c) => hidden[c] !== false)
  }
  return q
}

/**
 * Reads table state from a query. Top-level conditions become column
 * filters, one per field; anything else, such as an OR across fields, is
 * returned as `rest`.
 */
export function fromQuery(q: Query, options: Options = {}): TableState & { rest?: Filter } {
  const top = !q.filter ? [] : isGroup(q.filter) && !q.filter.or ? q.filter.nodes : [q.filter]
  const seen = new Set<string>()
  const columnFilters: ColumnFiltersState = []
  const rest: Filter[] = []
  for (const n of top) {
    if (isGroup(n) || seen.has(n.field)) rest.push(n)
    else {
      seen.add(n.field)
      columnFilters.push({ id: n.field, value: fromCond(n) })
    }
  }

  const pageSize = q.limit || options.pageSize || 20
  const fields = q.fields && new Set(q.fields)
  const state: TableState & { rest?: Filter } = {
    sorting: (q.sort ?? []).map((s) => ({ id: s.field, desc: !!s.desc })),
    columnFilters,
    pagination: { pageIndex: Math.floor((q.offset ?? 0) / pageSize), pageSize },
    columnVisibility: Object.fromEntries((fields ? options.columns ?? [] : []).map((c) => [c, fields!.has(c)])),
  }
  const r = and(...rest)
  if (r) state.rest = r
  return state
}

function toCond(field: string, value: unknown): Cond | undefined {
  if (value === undefined || value === null || value === '') return undefined
  if (Array.isArray(value)) return value.length ? where(field, 'in', value as Value[]) : undefined
  if (typeof value === 'object' && !(value instanceof Date)) {
    const { op, value: v } = value as { op: Op; value?: Value | Value[] }
    if (takesValue(op) && (v === undefined || v === '' || (Array.isArray(v) && !v.length))) return undefined
    return where(field, op, v)
  }
  return { field, values: [value as Value] }
}

function fromCond(c: Cond): FilterValue {
  const value = c.values.length === 1 ? c.values[0]! : c.values
  if (!c.op) return value
  if (c.op === 'in') return c.values
  if (!takesValue(c.op)) return { op: c.op }
  return { op: c.op, value }
}

type Updater<T> = T | ((old: T) => T)

/** The table options {@link bindTable} returns, to spread into useTable or createTable. */
export interface BoundTable {
  state: TableState
  onSortingChange: (u: Updater<SortingState>) => void
  onColumnFiltersChange: (u: Updater<ColumnFiltersState>) => void
  onPaginationChange: (u: Updater<PaginationState>) => void
  onColumnVisibilityChange: (u: Updater<VisibilityState>) => void
  manualSorting: true
  manualFiltering: true
  manualPagination: true
}

/**
 * Connects a table to a store, so the address bar holds its sorting,
 * filters, page and visible columns, and the back button undoes them:
 *
 *   const table = useTable({ ...bindTable(store, { columns }), columns, data })
 *
 * Changing the filters or sorting goes back to the first page. Filters the
 * table cannot show are kept, and other changes leave the filter as it is.
 */
export function bindTable(store: QueryStore, options: Options = {}): BoundTable {
  const cache = new WeakMap<Snapshot, TableState & { rest?: Filter }>()
  const current = () => {
    const snap = store.snapshot()
    let state = cache.get(snap)
    if (!state) cache.set(snap, (state = fromQuery(snap.query, options)))
    return state
  }
  const change =
    <K extends keyof TableState>(key: K, firstPage: boolean) =>
    (u: Updater<TableState[K]>) => {
      const { rest, ...state } = current()
      const next = { ...state, [key]: typeof u === 'function' ? u(state[key]) : u }
      if (firstPage) next.pagination = { ...next.pagination, pageIndex: 0 }
      const q = toQuery(next, options, rest)
      if (key !== 'columnFilters') q.filter = store.query.filter
      if (!options.columns) q.fields = store.query.fields
      if (key === 'columnVisibility') q.cursor = store.query.cursor
      store.set(q, { replace: key === 'columnVisibility' })
    }

  return {
    state: {
      get sorting() {
        return current().sorting
      },
      get columnFilters() {
        return current().columnFilters
      },
      get pagination() {
        return current().pagination
      },
      get columnVisibility() {
        return current().columnVisibility
      },
    },
    onSortingChange: change('sorting', true),
    onColumnFiltersChange: change('columnFilters', true),
    onPaginationChange: change('pagination', false),
    onColumnVisibilityChange: change('columnVisibility', false),
    manualSorting: true,
    manualFiltering: true,
    manualPagination: true,
  }
}
