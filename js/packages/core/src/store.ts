import { encode } from './encode.ts'
import { parse, UrlqError } from './parse.ts'
import type { Query, Schema } from './types.ts'

/** Where a store keeps its query string: the address bar, a router, or memory. */
export interface Location {
  /** Returns the current query string, without "?". */
  read(): string
  write(search: string, replace: boolean): void
  subscribe(listener: () => void): () => void
}

/**
 * Keeps the query string in the address bar through the History API, which
 * works next to most client routers since only the search part changes.
 */
export function browserLocation(): Location {
  const listeners = new Set<() => void>()
  const notify = () => listeners.forEach((l) => l())
  return {
    read: () => window.location.search.slice(1),
    write(search, replace) {
      const { pathname, hash } = window.location
      const url = pathname + (search ? `?${search}` : '') + hash
      if (replace) history.replaceState(history.state, '', url)
      else history.pushState(history.state, '', url)
      notify()
    },
    subscribe(listener) {
      if (listeners.size === 0) window.addEventListener('popstate', notify)
      listeners.add(listener)
      return () => {
        listeners.delete(listener)
        if (listeners.size === 0) window.removeEventListener('popstate', notify)
      }
    },
  }
}

/** Keeps the query string in memory, for tests and server rendering. */
export function memoryLocation(initial = ''): Location {
  let search = initial
  const listeners = new Set<() => void>()
  return {
    read: () => search,
    write(next) {
      search = next
      listeners.forEach((l) => l())
    },
    subscribe(listener) {
      listeners.add(listener)
      return () => listeners.delete(listener)
    },
  }
}

/** The state of a store at one moment. It is replaced, never mutated. */
export interface Snapshot {
  search: string
  query: Query
  /** Set when the query string cannot be read; query is then empty. */
  error?: UrlqError
}

export interface StoreOptions {
  location?: Location
  schema?: Schema
}

export interface SetOptions {
  /** Replaces the history entry instead of adding one. */
  replace?: boolean
}

/**
 * A query kept in sync with a {@link Location}. The framework packages wrap
 * it in their own reactivity; use it directly anywhere else.
 */
export class QueryStore {
  private readonly location: Location
  private schema: Schema | undefined
  private current: Snapshot | undefined
  private readonly listeners = new Set<() => void>()

  constructor(options: StoreOptions = {}) {
    this.location = options.location ?? browserLocation()
    this.schema = options.schema
  }

  /** Returns the current state, the same object until the query string changes. */
  snapshot(): Snapshot {
    const search = this.location.read()
    if (this.current?.search !== search) this.current = read(search, this.schema)
    return this.current
  }

  get query(): Query {
    return this.snapshot().query
  }

  get search(): string {
    return this.snapshot().search
  }

  /** Sets the schema once it has been fetched, so values get their types. */
  setSchema(schema: Schema | undefined): void {
    this.schema = schema
    this.current = undefined
    this.listeners.forEach((l) => l())
  }

  set(next: Query | ((q: Query) => Query), options: SetOptions = {}): void {
    const q = typeof next === 'function' ? next(this.query) : next
    const search = encode(q, this.schema)
    if (search !== this.location.read()) this.location.write(search, options.replace ?? false)
  }

  /**
   * Merges changes into the query. A change to the filter, sort or page size
   * goes back to the first page unless the change sets an offset or cursor.
   */
  update(changes: Partial<Query>, options?: SetOptions): void {
    this.set((q) => {
      const reset = 'filter' in changes || 'sort' in changes || 'limit' in changes
      return { ...q, ...(reset && { offset: undefined, cursor: undefined }), ...changes }
    }, options)
  }

  subscribe(listener: () => void): () => void {
    this.listeners.add(listener)
    const off = this.location.subscribe(listener)
    return () => {
      this.listeners.delete(listener)
      off()
    }
  }
}

let shared: QueryStore | undefined

/**
 * Returns the store the framework packages use when given none: one per page,
 * kept in the address bar.
 */
export function defaultStore(): QueryStore {
  return (shared ??= new QueryStore())
}

function read(search: string, schema: Schema | undefined): Snapshot {
  try {
    return { search, query: parse(search, schema) }
  } catch (err) {
    if (err instanceof UrlqError) return { search, query: {}, error: err }
    throw err
  }
}
