import { defaultStore, type Schema } from '@adamshannag/urlq'
import { useUrlq, type Urlq } from '@adamshannag/urlq-react'
import { adapters, ApiError, fetchPosts, fetchSchema, type Adapter, type PostsResponse } from '@urlq-demo/shared'
import { useEffect, useState } from 'react'

export interface Playground {
  urlq: Urlq
  schema: Schema | undefined
  adapter: Adapter
  setAdapter: (a: Adapter) => void
  result: PostsResponse | undefined
  error: ApiError | Error | undefined
  loading: boolean
}

export function usePlayground(): Playground {
  const urlq = useUrlq(defaultStore())
  const [schema, setSchema] = useState<Schema>()
  const [adapter, setAdapter] = useState<Adapter>(stored)
  const [result, setResult] = useState<PostsResponse>()
  const [error, setError] = useState<ApiError | Error>()
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    const controller = new AbortController()
    fetchSchema(controller.signal).then(
      (s) => {
        urlq.store.setSchema(s)
        setSchema(s)
      },
      (err) => fail(err, setError),
    )
    return () => controller.abort()
  }, [urlq.store])

  useEffect(() => localStorage.setItem('urlq.adapter', adapter), [adapter])

  const { search, error: parseError } = urlq
  useEffect(() => {
    if (!schema) return
    if (parseError) {
      setError(parseError)
      return
    }
    const controller = new AbortController()
    const timer = setTimeout(() => {
      setLoading(true)
      fetchPosts(adapter, search, controller.signal)
        .then((r) => {
          setResult(r)
          setError(undefined)
        }, (err) => fail(err, setError))
        .finally(() => !controller.signal.aborted && setLoading(false))
    }, 150)
    return () => {
      clearTimeout(timer)
      controller.abort()
    }
  }, [schema, adapter, search, parseError])

  return { urlq, schema, adapter, setAdapter, result, error, loading }
}

function fail(err: unknown, set: (e: Error) => void) {
  if (err instanceof DOMException && err.name === 'AbortError') return
  set(err instanceof Error ? err : new Error(String(err)))
}

function stored(): Adapter {
  const saved = localStorage.getItem('urlq.adapter')
  return adapters.find((a) => a === saved) ?? 'goqu'
}
