import type { Schema } from '@adamshannag/urlq'

export const adapters = ['goqu', 'bob', 'jet'] as const
export type Adapter = (typeof adapters)[number]

export interface Statement {
  sql: string
  args: unknown[]
}

export type ServerNode =
  | { field: string; op: string; values: unknown[] }
  | { or: boolean; nodes: ServerNode[] }

export interface PostsResponse {
  adapter: Adapter
  rows: Record<string, unknown>[]
  total: number
  page: Statement
  count: Statement
  filter: ServerNode | null
  canonical: string
  next?: string | undefined
  prev?: string | undefined
  ms: number
}

/** A request the server rejected. Pos points into the query string for urlq errors. */
export class ApiError extends Error {
  override name = 'ApiError'
  readonly kind: string
  readonly pos: number
  readonly field: string | undefined

  constructor(body: { kind: string; message: string; pos: number; field?: string }) {
    super(body.message)
    this.kind = body.kind
    this.pos = body.pos
    this.field = body.field
  }
}

const engine = import.meta.env.VITE_URLQ_ENGINE

/** True in the static build, where the Go code runs as WebAssembly and the data in PGlite. */
export const inBrowser = !!engine

export async function fetchSchema(signal?: AbortSignal): Promise<Schema> {
  if (engine) return (await import('./browser.ts')).schema(engine, signal)
  const res = await fetch('/api/schema', { signal: signal ?? null })
  if (!res.ok) throw new Error(`schema: ${res.status}`)
  return res.json()
}

export async function fetchPosts(adapter: Adapter, search: string, signal?: AbortSignal): Promise<PostsResponse> {
  if (engine) return (await import('./browser.ts')).posts(engine, adapter, search, signal)
  const res = await fetch(`/api/${adapter}/posts?${search}`, { signal: signal ?? null })
  const body = await res.json()
  if (!res.ok) throw new ApiError(body.error)
  return body
}

/** The same request as a curl command. The static build has no API, so it points at a local `make demo`. */
export function curl(adapter: Adapter, search: string, origin: string): string {
  const host = inBrowser ? 'http://localhost:8080' : origin
  return `curl -g '${host}/api/${adapter}/posts${search ? `?${search}` : ''}'`
}

export const curlNote = inBrowser
  ? 'this page runs the API in your browser; start it locally with make demo'
  : 'the same request this page just made'

export const adapterPackages: Record<Adapter, string> = {
  goqu: 'doug-martin/goqu',
  bob: 'stephenafamo/bob',
  jet: 'go-jet/jet',
}

export const repository = 'https://github.com/AdamShannag/urlq'
