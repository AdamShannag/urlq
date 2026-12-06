import type { Schema } from '@adamshannag/urlq'
import { PGlite, types } from '@electric-sql/pglite'
import seed from '../../../db/init.sql?raw'
import { ApiError, type Adapter, type PostsResponse } from './api.ts'

interface Engine {
  schema(): string
  prepare(adapter: string, rawQuery: string): string
  next(rawQuery: string, rowCount: number, lastRow: string): string
}

interface Prepared extends PostsResponse {
  columns: string[]
}

declare global {
  var urlq: Engine | undefined
  var Go: new () => { importObject: WebAssembly.Imports; run(instance: WebAssembly.Instance): Promise<void> }
}

let engine: Promise<Engine> | undefined
let database: Promise<PGlite> | undefined

function loadEngine(base: string): Promise<Engine> {
  return (engine ??= (async () => {
    const root = new URL(base.endsWith('/') ? base : `${base}/`, location.href)
    await new Promise<void>((resolve, reject) => {
      const script = document.createElement('script')
      script.src = new URL('wasm_exec.js', root).href
      script.onload = () => resolve()
      script.onerror = () => reject(new Error('could not load wasm_exec.js'))
      document.head.append(script)
    })
    const go = new Go()
    const { instance } = await WebAssembly.instantiateStreaming(fetch(new URL('urlq.wasm', root)), go.importObject)
    void go.run(instance)
    if (!globalThis.urlq) throw new Error('the urlq engine did not start')
    return globalThis.urlq
  })())
}

function startDatabase(): Promise<PGlite> {
  return (database ??= (async () => {
    const db = await PGlite.create()
    await db.exec(seed)
    return db
  })())
}

function aborted(signal?: AbortSignal) {
  if (signal?.aborted) throw new DOMException('aborted', 'AbortError')
}

export async function schema(base: string, signal?: AbortSignal): Promise<Schema> {
  void startDatabase()
  const e = await loadEngine(base)
  aborted(signal)
  return JSON.parse(e.schema())
}

// Timestamps stay strings with microseconds: a Date would round them to
// milliseconds, and a cursor made from one would point between rows.
const keepTimestamps = { [types.TIMESTAMPTZ]: (v: string) => v.replace(' ', 'T').replace(/\+00$/, 'Z') }

export async function posts(base: string, adapter: Adapter, search: string, signal?: AbortSignal): Promise<PostsResponse> {
  const e = await loadEngine(base)
  const out = JSON.parse(e.prepare(adapter, search))
  if (out.error) throw new ApiError(out.error)
  const { columns, ...resp } = out.ok as Prepared

  const db = await startDatabase()
  aborted(signal)
  const start = performance.now()
  try {
    const [page, count] = await Promise.all([
      db.query<unknown[]>(resp.page.sql, resp.page.args, { rowMode: 'array', parsers: keepTimestamps }),
      db.query<[number]>(resp.count.sql, resp.count.args, { rowMode: 'array' }),
    ])
    const rows = page.rows.map((row) => Object.fromEntries(columns.map((name, i) => [name, row[i]])))
    const last = rows.at(-1)
    if (last) resp.next = e.next(search, rows.length, JSON.stringify(last)) || undefined
    resp.rows = rows.map((row) => Object.fromEntries(Object.entries(row).filter(([k]) => !k.startsWith('_sort'))))
    resp.total = Number(count.rows[0]?.[0] ?? 0)
  } catch (err) {
    throw new ApiError({ kind: 'internal', message: err instanceof Error ? err.message : String(err), pos: 0 })
  }
  resp.ms = Math.round((performance.now() - start) * 1000) / 1000
  aborted(signal)
  return resp
}
